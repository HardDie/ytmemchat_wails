package main

import (
	"fmt"
	"io/fs"
	"net/url"
	"os"
	"path/filepath"
	"strings"

	"github.com/HardDie/ytmemchat_wails/bindings/home"
	"github.com/HardDie/ytmemchat_wails/internal/config"
	"github.com/HardDie/ytmemchat_wails/internal/obs"
	"github.com/HardDie/ytmemchat_wails/internal/theme"
)

// ChatTheme is one entry of the Home theme list.
type ChatTheme = home.ChatTheme

// themeEntries lists built-in and user themes, default first.
// Files are read on each call, so new user files show up.
func (a *App) themeEntries() []theme.Entry {
	a.mu.Lock()
	root := a.userThemeRootLocked()
	a.mu.Unlock()
	var user fs.FS
	if root != "" {
		user = os.DirFS(root)
	}
	return theme.List(user, theme.Builtin())
}

// ChatThemes returns the themes the chat page can load, default first.
func (a *App) ChatThemes() []ChatTheme {
	entries := a.themeEntries()
	out := make([]ChatTheme, len(entries))
	for i, e := range entries {
		out[i] = ChatTheme{Name: e.Name, Builtin: e.Builtin, User: e.User}
	}
	return out
}

// ChatURLWithTheme is the Chat URL with ?theme=<name>.
// Empty, default, invalid, or unknown names return the plain Chat URL.
func (a *App) ChatURLWithTheme(name string) string {
	base := a.GetOBSStatus().ChatURL
	if name == "" || name == theme.DefaultName || !theme.ValidName(name) {
		return base
	}
	if a.hasTheme(name) {
		return base + "?" + url.Values{obs.QueryTheme: {name}}.Encode()
	}
	return base
}

// ChatTheme is the effective saved chat theme name.
// Empty, invalid, or missing names give [theme.DefaultName].
// The saved name is not rewritten, so a restored file is used again.
func (a *App) ChatTheme() string {
	a.mu.Lock()
	name := a.settings.Chat.Theme
	a.mu.Unlock()
	if name == "" || name == theme.DefaultName || !theme.ValidName(name) {
		return theme.DefaultName
	}
	if a.hasTheme(name) {
		return name
	}
	return theme.DefaultName
}

// savedChatTheme is the raw saved chat theme name for OBS HTTP.
// The OBS server resolves it against its own store.
// It does not take a.mu: the server calls it under its hub lock,
// and stopHTTPLocked holds a.mu while it shuts that hub down.
func (a *App) savedChatTheme() string {
	if p := a.savedTheme.Load(); p != nil {
		return *p
	}
	return ""
}

// SetChatTheme saves name as the chat theme. Other settings stay as they are.
// The name must be valid and in the current theme list.
// After a successful save, open OBS chat pages that follow it move to it.
func (a *App) SetChatTheme(name string) error {
	name = strings.TrimSpace(name)
	if name == "" {
		name = theme.DefaultName
	}
	if !theme.ValidName(name) {
		return fmt.Errorf("chat theme %q: %w", name, theme.ErrInvalidName)
	}
	if !a.hasTheme(name) {
		return fmt.Errorf("chat theme %q: %w", name, theme.ErrNotFound)
	}
	a.mu.Lock()
	next := a.settings
	next.Chat.Theme = name
	err := a.saveSettingsLocked(next)
	srv := a.httpSrv
	a.mu.Unlock()
	if err != nil {
		return err
	}
	if srv != nil {
		// name passed hasTheme, so it is already the effective name.
		srv.PublishChatTheme(name)
	}
	return nil
}

// hasTheme reports whether name is in the current theme list.
func (a *App) hasTheme(name string) bool {
	for _, e := range a.themeEntries() {
		if e.Name == name {
			return true
		}
	}
	return false
}

// ThemesFolder returns <root>/themes and creates it when missing.
func (a *App) ThemesFolder() (string, error) {
	a.mu.Lock()
	root := a.userThemeRootLocked()
	a.mu.Unlock()
	if root == "" {
		return "", fmt.Errorf("themes folder: no config folder")
	}
	dir := filepath.Join(root, config.ThemesDirName)
	if err := os.MkdirAll(dir, 0o755); err != nil {
		return "", fmt.Errorf("themes folder: %w", err)
	}
	return dir, nil
}
