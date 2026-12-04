package main

import (
	"bytes"
	"io"
	"log/slog"
	"net/http"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/HardDie/ytmemchat_wails/internal/config"
	"github.com/HardDie/ytmemchat_wails/internal/obs"
)

func writeFile(t *testing.T, p, data string) {
	t.Helper()
	if err := os.MkdirAll(filepath.Dir(p), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(p, []byte(data), 0o644); err != nil {
		t.Fatal(err)
	}
}

func captureLog(t *testing.T) *bytes.Buffer {
	t.Helper()
	buf := &bytes.Buffer{}
	prev := slog.Default()
	slog.SetDefault(slog.New(slog.NewTextHandler(buf, &slog.HandlerOptions{Level: slog.LevelDebug})))
	t.Cleanup(func() { slog.SetDefault(prev) })
	return buf
}

func httpGet(t *testing.T, u string) (int, string) {
	t.Helper()
	res, err := http.Get(u)
	if err != nil {
		t.Fatal(err)
	}
	defer res.Body.Close()
	b, _ := io.ReadAll(res.Body)
	return res.StatusCode, string(b)
}

func startThemeApp(t *testing.T, root string) string {
	t.Helper()
	_, base := startThemeAppWith(t, root)
	return base
}

// startThemeAppWith starts OBS HTTP for an app on root and returns both.
func startThemeAppWith(t *testing.T, root string) (*App, string) {
	t.Helper()
	a := newAppWithStore(config.NewStore(filepath.Join(root, config.FileName)))
	a.listenOverride = "127.0.0.1:0"
	a.skipHTTP = false
	a.mu.Lock()
	err := a.startHTTPLocked()
	a.mu.Unlock()
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() {
		a.mu.Lock()
		a.stopHTTPLocked()
		a.mu.Unlock()
	})
	return a, strings.TrimSuffix(a.GetOBSStatus().ChatURL, obs.PathChat)
}

func TestUserThemesAndFonts(t *testing.T) {
	root := t.TempDir()
	writeFile(t, filepath.Join(root, "themes", "default.json"), `{"colors": {"message": "#abcdef"}}`)
	writeFile(t, filepath.Join(root, "themes", "mine.json"),
		`{"fonts": {"message": {"family": "My Font", "weight": 400}}}`)
	writeFile(t, filepath.Join(root, "fonts", "my-font", "font.css"),
		`@font-face { font-family: 'My Font'; src: url(my-font.woff2) format('woff2'); }`)
	writeFile(t, filepath.Join(root, "fonts", "my-font", "my-font.woff2"), "wOF2user")
	base := startThemeApp(t, root)

	code, body := httpGet(t, base+obs.PathThemes+"default/theme.css")
	if code != http.StatusOK || !strings.Contains(body, "#abcdef") {
		t.Fatalf("user default: %d %s", code, body)
	}
	code, body = httpGet(t, base+obs.PathThemes+"mine/theme.css")
	if code != http.StatusOK || !strings.Contains(body, obs.PathFonts+"my-font/font.css") {
		t.Fatalf("user theme: %d %s", code, body)
	}
	code, body = httpGet(t, base+obs.PathFonts+"my-font/my-font.woff2")
	if code != http.StatusOK || body != "wOF2user" {
		t.Fatalf("user font: %d %q", code, body)
	}
	code, _ = httpGet(t, base+obs.PathThemes+"try-to-play-dark-1440/theme.css")
	if code != http.StatusOK {
		t.Fatalf("built-in theme: %d", code)
	}

	writeFile(t, filepath.Join(root, "themes", "default.json"), `{"colors": {"message": "#fedcba"}}`)
	if _, body = httpGet(t, base+obs.PathThemes+"default/theme.css"); !strings.Contains(body, "#fedcba") {
		t.Fatalf("edit not picked up: %s", body)
	}
}

func TestUserThemeFoldersCreated(t *testing.T) {
	root := t.TempDir()
	startThemeApp(t, root)
	for _, d := range []string{config.ThemesDirName, config.FontsDirName} {
		if fi, err := os.Stat(filepath.Join(root, d)); err != nil || !fi.IsDir() {
			t.Fatalf("%s: %v", d, err)
		}
	}
}

func TestUserFontUpperCaseWarns(t *testing.T) {
	root := t.TempDir()
	writeFile(t, filepath.Join(root, "fonts", "manrope", "font.css"), "")
	writeFile(t, filepath.Join(root, "fonts", "manrope", "Manrope-500-latin.woff2"), "x")
	buf := captureLog(t)
	newThemeStore(root)
	out := buf.String()
	for _, want := range []string{
		"level=WARN",
		"Manrope-500-latin.woff2",
		"rename the file in lower case to manrope-500-latin.woff2 and update font.css",
	} {
		if !strings.Contains(out, want) {
			t.Fatalf("log missing %q:\n%s", want, out)
		}
	}
}

func TestNewThemeStore_noRoot(t *testing.T) {
	st := newThemeStore("")
	if _, err := st.Theme("default"); err != nil {
		t.Fatal(err)
	}
}
