package main

import (
	"context"
	"fmt"
	"log/slog"
	"net"
	"os"
	"path/filepath"
	"strings"
	"sync"
	"time"

	"github.com/HardDie/ytmemchat_wails/internal/config"
	"github.com/HardDie/ytmemchat_wails/internal/obs"
	"github.com/HardDie/ytmemchat_wails/internal/theme"
	"github.com/HardDie/ytmemchat_wails/pkg/version"
)

const httpShutdownTimeout = 5 * time.Second
const appClosedFlush = 200 * time.Millisecond

func (a *App) shutdown(_ context.Context) {
	a.Stop()
	a.stopInterruptHotkey()
	a.mu.Lock()
	srv := a.httpSrv
	a.mu.Unlock()
	if srv != nil {
		srv.NotifyAppClosed()
		time.Sleep(appClosedFlush)
	}
	a.mu.Lock()
	defer a.mu.Unlock()
	a.stopHTTPLocked()
}

func (a *App) startHTTPLocked() error {
	a.stopHTTPLocked()
	addr := a.settings.Server.ListenAddr()
	if a.listenOverride != "" {
		addr = a.listenOverride
	}
	ln, err := net.Listen("tcp", addr)
	if err != nil {
		a.httpErr = err
		a.httpAddr = ""
		return fmt.Errorf("obs listen %s: %w", addr, err)
	}
	srv := obs.New(obs.Config{
		Addr:      addr,
		MediaPath: mediaPathFor(a.settings),
		Webhooks:  a.settings.Webhook.Enabled,
		Version:   version.String(),
		Themes:    newThemeStore(a.userThemeRootLocked()),
		ChatTheme: a.savedChatTheme,
	})
	a.httpSrv = srv
	a.httpAddr = ln.Addr().String()
	a.httpErr = nil
	_ = a.installOverlayLocked(false)
	a.startInjectLocked()
	go func() {
		if err := srv.Serve(ln); err != nil {
			slog.Error("obs serve ended", "err", err)
		}
	}()
	return nil
}

// userThemeRootLocked is the folder that holds the user themes/ and fonts/:
// the config.json folder, else [config.AppDir]. "" when neither resolves.
func (a *App) userThemeRootLocked() string {
	if a.store != nil {
		return filepath.Dir(a.store.Path())
	}
	dir, err := config.AppDir()
	if err != nil {
		slog.Error("user theme folder unavailable; built-in themes only", "err", err)
		return ""
	}
	return dir
}

// newThemeStore reads root/themes and root/fonts first, then the built-in
// set. It creates both folders when missing, so users can find them, and
// logs a warning for each user name the store would skip. root "" means
// built-in only.
func newThemeStore(root string) *theme.Store {
	if root == "" {
		return theme.NewStore(theme.Builtin())
	}
	for _, d := range []string{config.ThemesDirName, config.FontsDirName} {
		if err := os.MkdirAll(filepath.Join(root, d), 0o755); err != nil {
			slog.Debug("user theme folder not created", "dir", d, "err", err)
		}
	}
	user := os.DirFS(root)
	for _, p := range theme.CheckNames(user) {
		slog.Warn("theme: name not allowed, not served",
			"path", filepath.Join(root, filepath.FromSlash(p.Path)), "fix", p.Fix)
	}
	return theme.NewStore(user, theme.Builtin())
}

func (a *App) startInjectLocked() {
	if a.httpSrv == nil {
		return
	}
	ctx, cancel := context.WithCancel(context.Background())
	a.injectCancel = cancel
	wg := &sync.WaitGroup{}
	wg.Add(1)
	a.injectWG = wg
	go a.drainInjected(ctx, wg, a.httpSrv)
}

func (a *App) stopHTTPLocked() {
	if a.injectCancel != nil {
		a.injectCancel()
		a.injectCancel = nil
	}
	wg := a.injectWG
	a.injectWG = nil
	if wg != nil {
		wg.Wait()
	}
	a.overlay.Store(nil)
	if a.httpSrv == nil {
		return
	}
	ctx, cancel := context.WithTimeout(context.Background(), httpShutdownTimeout)
	defer cancel()
	if err := a.httpSrv.Shutdown(ctx); err != nil {
		slog.Error("obs shutdown", "err", err)
	}
	a.httpSrv = nil
	a.httpAddr = ""
}

func (a *App) obsStatusLocked() OBSStatus {
	display := a.settings.Server.ListenAddr()
	if a.httpAddr != "" {
		display = a.httpAddr
	}
	st := OBSStatus{
		Listening:  a.httpSrv != nil && a.httpErr == nil,
		ChatURL:    obs.ChatSourceURL(display),
		OverlayURL: obs.OverlaySourceURL(display),
		IndexURL:   obsIndexURL(display),
	}
	if a.httpErr != nil {
		st.Error = a.httpErr.Error()
		st.Listening = false
	}
	return st
}

func obsIndexURL(addr string) string {
	chat := obs.ChatSourceURL(addr)
	return strings.TrimSuffix(chat, obs.PathChat) + "/"
}

// GetOBSStatus returns whether OBS HTTP is listening and the Browser Source URLs.
func (a *App) GetOBSStatus() OBSStatus {
	a.mu.Lock()
	defer a.mu.Unlock()
	return a.obsStatusLocked()
}

func mediaPathFor(s config.Settings) string {
	if !s.Alerts.Enabled {
		return ""
	}
	return strings.TrimSpace(s.Alerts.MediaPath)
}

func sameListenAddr(old, next config.Settings) bool {
	return old.Server.ListenAddr() == next.Server.ListenAddr()
}

func sameOBSListen(old, next config.Settings) bool {
	return sameListenAddr(old, next) &&
		mediaPathFor(old) == mediaPathFor(next) &&
		old.Webhook.Enabled == next.Webhook.Enabled
}
