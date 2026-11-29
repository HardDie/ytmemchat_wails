package main

import (
	"os"
	"path/filepath"
	"reflect"
	"testing"

	"github.com/HardDie/ytmemchat_wails/internal/config"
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
	want := []ChatTheme{builtinThemes[0], {Name: "mine", User: true}, builtinThemes[1], builtinThemes[2]}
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
