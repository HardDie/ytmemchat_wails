package main

import (
	"fmt"
	"io/fs"
	"net/url"
	"os"
	"path/filepath"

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
	for _, e := range a.themeEntries() {
		if e.Name == name {
			return base + "?" + url.Values{obs.QueryTheme: {name}}.Encode()
		}
	}
	return base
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
