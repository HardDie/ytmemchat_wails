package main

import (
	"context"
	"fmt"
	"path/filepath"
	"strings"
	"time"

	"github.com/HardDie/ytmemchat_wails/internal/config"
	"github.com/HardDie/ytmemchat_wails/internal/obs"
	"github.com/HardDie/ytmemchat_wails/internal/youtube"
)

// SettingsSnapshot is the saved settings plus the current hotkey error.
func (a *App) SettingsSnapshot() (config.Settings, string) {
	a.mu.Lock()
	defer a.mu.Unlock()
	return a.settings, a.hotkeyErr
}

// ConfigFilePath is the JSON file path, or empty if the store could not be created.
func (a *App) ConfigFilePath() string {
	a.mu.Lock()
	defer a.mu.Unlock()
	if a.store == nil {
		return ""
	}
	return a.store.Path()
}

// PersistSettings writes next to disk, reloads memory, and may restart OBS HTTP.
// A changed chat theme must be valid and in the theme list; empty means default.
// When the chat theme changes, open OBS chat pages that follow it move to it.
func (a *App) PersistSettings(next config.Settings) error {
	if cur, _ := a.SettingsSnapshot(); next.Chat.Theme != cur.Chat.Theme {
		name, err := a.checkChatTheme(next.Chat.Theme)
		if err != nil {
			return err
		}
		next.Chat.Theme = name
	}
	a.mu.Lock()
	old := a.settings
	if err := a.saveSettingsLocked(next); err != nil {
		a.mu.Unlock()
		return err
	}
	skip := a.skipHTTP
	var httpErr error
	if !skip {
		if a.httpSrv == nil || !sameOBSListen(old, a.settings) {
			httpErr = a.startHTTPLocked()
		} else {
			a.installOverlayLocked(false)
		}
	}
	srv := a.httpSrv
	newTheme := a.settings.Chat.Theme
	themeChanged := newTheme != old.Chat.Theme
	a.mu.Unlock()
	a.syncInterruptHotkey()
	if themeChanged && srv != nil {
		// checkChatTheme passed, so newTheme is the effective name.
		srv.PublishChatTheme(newTheme)
	}
	return httpErr
}

// saveSettingsLocked writes next to disk and reloads a.settings.
// The caller holds a.mu.
func (a *App) saveSettingsLocked(next config.Settings) error {
	if a.store == nil {
		if a.storeErr != nil {
			return fmt.Errorf("config: %w", a.storeErr)
		}
		return fmt.Errorf("config: no store")
	}
	if err := a.store.Save(next); err != nil {
		return err
	}
	a.loadLocked()
	return nil
}

// DialogContext is the Wails window context, or nil before startup.
func (a *App) DialogContext() context.Context {
	return a.ctx
}

// CommandsPath is the commands.yaml path the editor uses.
// An empty saved path uses commands.yaml inside the media folder.
func (a *App) CommandsPath() string {
	a.mu.Lock()
	defer a.mu.Unlock()
	return a.settings.Alerts.EffectiveCommandsPath()
}

// MediaPath is the saved alerts media folder.
func (a *App) MediaPath() string {
	a.mu.Lock()
	defer a.mu.Unlock()
	return a.settings.Alerts.MediaPath
}

// SetAlertsMediaPath saves dir as the alerts media folder.
// The commands file path is cleared so commands.yaml in that folder is used.
func (a *App) SetAlertsMediaPath(dir string) error {
	dir = strings.TrimSpace(dir)
	if dir == "" {
		return fmt.Errorf("empty media folder")
	}
	abs, err := filepath.Abs(dir)
	if err != nil {
		return fmt.Errorf("media folder: %w", err)
	}
	cur, _ := a.SettingsSnapshot()
	cur.Alerts.MediaPath = abs
	cur.Alerts.CommandsFilePath = ""
	return a.PersistSettings(cur)
}

// SkipHTTP is true in tests that do not start the OBS listener.
func (a *App) SkipHTTP() bool {
	a.mu.Lock()
	defer a.mu.Unlock()
	return a.skipHTTP
}

// ReloadOverlay rebuilds the alerts/TTS overlay path from current settings.
func (a *App) ReloadOverlay() {
	a.mu.Lock()
	defer a.mu.Unlock()
	a.installOverlayLocked(false)
}

// OverlayServer is the OBS HTTP server, or nil if it is not listening.
func (a *App) OverlayServer() *obs.Server {
	a.mu.Lock()
	defer a.mu.Unlock()
	return a.httpSrv
}

// DispatchChat fans one line through the same overlay path as live chat.
func (a *App) DispatchChat(fallback *obs.Server, author, text string) {
	a.dispatchLine(fallback, msgFromTest, &youtube.ChatMessage{
		Author:    author,
		Message:   text,
		Timestamp: time.Now(),
	})
}

// SavedYouTube returns the persisted stream ID and API key.
func (a *App) SavedYouTube() (streamID, apiKey string) {
	a.mu.Lock()
	defer a.mu.Unlock()
	return a.settings.Youtube.StreamID, a.settings.Youtube.APIKey
}

// LookupBroadcast resolves a live or upcoming video. Tests may stub lookupLatest.
func (a *App) LookupBroadcast(ctx context.Context, apiKey, videoID string) (youtube.LatestBroadcast, error) {
	a.mu.Lock()
	fn := a.lookupLatest
	a.mu.Unlock()
	if fn == nil {
		fn = youtube.LookupLatestBroadcast
	}
	return fn(ctx, apiKey, videoID)
}

// NotifyRun emits the current pipeline status to the window.
func (a *App) NotifyRun() {
	a.mu.Lock()
	defer a.mu.Unlock()
	a.emitRunLocked()
}

// Emit sends a Wails event to the window. It is a no-op before startup.
func (a *App) Emit(name string, data any) {
	a.mu.Lock()
	fn := a.emit
	a.mu.Unlock()
	if fn != nil {
		fn(name, data)
	}
}
