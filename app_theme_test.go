package main

import (
	"errors"
	"os"
	"path/filepath"
	"reflect"
	"testing"

	"github.com/HardDie/ytmemchat_wails/bindings/configuration"
	"github.com/HardDie/ytmemchat_wails/internal/config"
	"github.com/HardDie/ytmemchat_wails/internal/theme"
)

func themeTestApp(t *testing.T) (*App, string) {
	t.Helper()
	root := t.TempDir()
	return newAppWithStore(config.NewStore(filepath.Join(root, config.FileName))), root
}

var builtinThemes = []ChatTheme{
	{Name: "default", Builtin: true},
	{Name: "try-to-play-dark-1080", Builtin: true},
	{Name: "try-to-play-dark-1440", Builtin: true},
	{Name: "try-to-play-winter-1080", Builtin: true},
	{Name: "try-to-play-winter-1440", Builtin: true},
}

func TestChatThemes_builtinOnly(t *testing.T) {
	a, _ := themeTestApp(t)
	if got := a.ChatThemes(); !reflect.DeepEqual(got, builtinThemes) {
		t.Fatalf("got %+v", got)
	}
}

func TestChatThemes_userTheme(t *testing.T) {
	a, root := themeTestApp(t)
	writeFile(t, filepath.Join(root, "themes", "mine.json"), `{}`)
	got := a.ChatThemes()
	want := append([]ChatTheme{builtinThemes[0], {Name: "mine", User: true}}, builtinThemes[1:]...)
	if !reflect.DeepEqual(got, want) {
		t.Fatalf("got %+v", got)
	}
}

func TestChatThemes_userOverride(t *testing.T) {
	a, root := themeTestApp(t)
	writeFile(t, filepath.Join(root, "themes", "try-to-play-dark-1080.json"), `{}`)
	got := a.ChatThemes()
	if !got[1].Builtin || !got[1].User || got[1].Name != "try-to-play-dark-1080" {
		t.Fatalf("got %+v", got)
	}
	if got[0].User || got[2].User {
		t.Fatalf("got %+v", got)
	}
}

func TestChatURLWithTheme(t *testing.T) {
	a, root := themeTestApp(t)
	writeFile(t, filepath.Join(root, "themes", "mine.json"), `{}`)
	base := a.GetOBSStatus().ChatURL
	for name, want := range map[string]string{
		"":                      base,
		"default":               base,
		"missing":               base,
		"../x":                  base,
		"Bad Name":              base,
		"mine":                  base + "?theme=mine",
		"try-to-play-dark-1440": base + "?theme=try-to-play-dark-1440",
	} {
		if got := a.ChatURLWithTheme(name); got != want {
			t.Errorf("%q: got %q want %q", name, got, want)
		}
	}
	if base != "http://127.0.0.1:8080/obs/chat" {
		t.Fatalf("plain chat URL changed: %q", base)
	}
}

func TestThemesFolder_creates(t *testing.T) {
	a, root := themeTestApp(t)
	dir, err := a.ThemesFolder()
	if err != nil {
		t.Fatal(err)
	}
	if dir != filepath.Join(root, "themes") {
		t.Fatalf("dir %q", dir)
	}
	if fi, err := os.Stat(dir); err != nil || !fi.IsDir() {
		t.Fatalf("stat: %v", err)
	}
}

func TestChatTheme_defaultWhenUnset(t *testing.T) {
	a, _ := themeTestApp(t)
	if got := a.ChatTheme(); got != "default" {
		t.Fatalf("got %q", got)
	}
}

func TestSaveChatTheme_savesAndPersists(t *testing.T) {
	a, root := themeTestApp(t)
	if err := saveChatTheme(a, "try-to-play-dark-1440"); err != nil {
		t.Fatal(err)
	}
	if got := a.ChatTheme(); got != "try-to-play-dark-1440" {
		t.Fatalf("got %q", got)
	}
	b := newAppWithStore(config.NewStore(filepath.Join(root, config.FileName)))
	b.loadLocked()
	if got := b.ChatTheme(); got != "try-to-play-dark-1440" {
		t.Fatalf("after reload got %q", got)
	}
	if got := b.settings.Chat.Theme; got != "try-to-play-dark-1440" {
		t.Fatalf("stored %q", got)
	}
}

func TestSaveChatTheme_keepsOtherSettings(t *testing.T) {
	a, _ := themeTestApp(t)
	cur, _ := a.SettingsSnapshot()
	cur.Youtube.StreamID = "liveid"
	if err := a.PersistSettings(cur); err != nil {
		t.Fatal(err)
	}
	if err := saveChatTheme(a, "try-to-play-dark-1080"); err != nil {
		t.Fatal(err)
	}
	got, _ := a.SettingsSnapshot()
	if got.Youtube.StreamID != "liveid" || got.Chat.Theme != "try-to-play-dark-1080" {
		t.Fatalf("got %+v", got)
	}
}

func TestSaveChatTheme_rejectsBadNames(t *testing.T) {
	a, _ := themeTestApp(t)
	if err := saveChatTheme(a, "../x"); !errors.Is(err, theme.ErrInvalidName) {
		t.Fatalf("invalid: %v", err)
	}
	if err := saveChatTheme(a, "Bad Name"); !errors.Is(err, theme.ErrInvalidName) {
		t.Fatalf("invalid: %v", err)
	}
	if err := saveChatTheme(a, "missing"); !errors.Is(err, theme.ErrNotFound) {
		t.Fatalf("missing: %v", err)
	}
	got, _ := a.SettingsSnapshot()
	if got.Chat.Theme != "" {
		t.Fatalf("stored %q", got.Chat.Theme)
	}
}

// The form owns the theme now: an unchanged effective name keeps the stored one,
// and PersistSettings checks any changed name.
func TestSaveSettings_chatThemeFromForm(t *testing.T) {
	a, root := themeTestApp(t)
	if err := saveChatTheme(a, "try-to-play-dark-1440"); err != nil {
		t.Fatal(err)
	}
	c := configuration.New(a)
	form := c.GetSettings()
	if form.ChatTheme != "try-to-play-dark-1440" {
		t.Fatalf("form %q", form.ChatTheme)
	}
	form.StreamID = "liveid"
	if err := c.SaveSettings(form); err != nil {
		t.Fatal(err)
	}
	disk, err := config.NewStore(filepath.Join(root, config.FileName)).Load()
	if err != nil {
		t.Fatal(err)
	}
	if disk.Chat.Theme != "try-to-play-dark-1440" || disk.Youtube.StreamID != "liveid" {
		t.Fatalf("disk %+v", disk)
	}
	cur, _ := a.SettingsSnapshot()
	cur.Chat.Theme = "missing"
	if err := a.PersistSettings(cur); !errors.Is(err, theme.ErrNotFound) {
		t.Fatalf("missing: %v", err)
	}
}

func TestChatTheme_missingFallsBackAndReturns(t *testing.T) {
	a, root := themeTestApp(t)
	file := filepath.Join(root, "themes", "mine.json")
	writeFile(t, file, `{}`)
	if err := saveChatTheme(a, "mine"); err != nil {
		t.Fatal(err)
	}
	base := a.GetOBSStatus().ChatURL
	if got := a.ChatURLWithTheme(a.ChatTheme()); got != base+"?theme=mine" {
		t.Fatalf("url %q", got)
	}
	if err := os.Remove(file); err != nil {
		t.Fatal(err)
	}
	if got := a.ChatTheme(); got != "default" {
		t.Fatalf("missing: got %q", got)
	}
	if got := a.ChatURLWithTheme(a.ChatTheme()); got != base {
		t.Fatalf("missing url %q", got)
	}
	disk, err := config.NewStore(filepath.Join(root, config.FileName)).Load()
	if err != nil {
		t.Fatal(err)
	}
	if disk.Chat.Theme != "mine" {
		t.Fatalf("saved name rewritten: %q", disk.Chat.Theme)
	}
	writeFile(t, file, `{}`)
	if got := a.ChatTheme(); got != "mine" {
		t.Fatalf("restored: got %q", got)
	}
	if got := a.ChatURLWithTheme(a.ChatTheme()); got != base+"?theme=mine" {
		t.Fatalf("restored url %q", got)
	}
}
