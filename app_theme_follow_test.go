package main

import (
	"net/http"
	"strings"
	"testing"
	"time"

	"github.com/gorilla/websocket"

	"github.com/HardDie/ytmemchat_wails/bindings/configuration"
	"github.com/HardDie/ytmemchat_wails/internal/obs"
	"github.com/HardDie/ytmemchat_wails/pkg/version"
)

// saveChatTheme saves name the way the window does: Configuration form and Save.
func saveChatTheme(a *App, name string) error {
	c := configuration.New(a)
	form := c.GetSettings()
	form.ChatTheme = name
	return c.SaveSettings(form)
}

func dialFollowChat(t *testing.T, base, query string) *websocket.Conn {
	t.Helper()
	u := "ws" + strings.TrimPrefix(base, "http") + obs.PathChatWS + obs.SocketQuery(version.String()) + query
	c, _, err := websocket.DefaultDialer.Dial(u, nil)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { c.Close() })
	return c
}

func readFollowChat(t *testing.T, c *websocket.Conn) obs.ChatEvent {
	t.Helper()
	_ = c.SetReadDeadline(time.Now().Add(2 * time.Second))
	var got obs.ChatEvent
	if err := c.ReadJSON(&got); err != nil {
		t.Fatal(err)
	}
	return got
}

func TestSaveChatTheme_publishes(t *testing.T) {
	a, base := startThemeAppWith(t, t.TempDir())
	c := dialFollowChat(t, base, "")
	if got := readFollowChat(t, c); got.Type != string(obs.PayloadTypeChatTheme) || got.Theme != "default" {
		t.Fatalf("hello %+v", got)
	}
	if err := saveChatTheme(a, "try-to-play-dark-1080"); err != nil {
		t.Fatal(err)
	}
	if got := readFollowChat(t, c); got.Type != string(obs.PayloadTypeChatTheme) || got.Theme != "try-to-play-dark-1080" {
		t.Fatalf("%+v", got)
	}
}

// A failed save sends nothing: the next event is the later good pick.
func TestSaveChatTheme_failurePublishesNothing(t *testing.T) {
	a, base := startThemeAppWith(t, t.TempDir())
	c := dialFollowChat(t, base, "")
	readFollowChat(t, c)
	for _, bad := range []string{"nope", "../x"} {
		if err := saveChatTheme(a, bad); err == nil {
			t.Fatalf("%q: want error", bad)
		}
	}
	if err := saveChatTheme(a, "try-to-play-dark-1440"); err != nil {
		t.Fatal(err)
	}
	if got := readFollowChat(t, c); got.Theme != "try-to-play-dark-1440" {
		t.Fatalf("%+v", got)
	}
}

// A save that keeps the theme sends nothing: the next event is the later pick.
func TestSaveSettings_sameThemePublishesNothing(t *testing.T) {
	a, base := startThemeAppWith(t, t.TempDir())
	c := dialFollowChat(t, base, "")
	readFollowChat(t, c)
	conf := configuration.New(a)
	form := conf.GetSettings()
	form.StreamID = "liveid"
	if err := conf.SaveSettings(form); err != nil {
		t.Fatal(err)
	}
	if err := saveChatTheme(a, "try-to-play-dark-1080"); err != nil {
		t.Fatal(err)
	}
	if got := readFollowChat(t, c); got.Theme != "try-to-play-dark-1080" {
		t.Fatalf("%+v", got)
	}
}

func TestSaveChatTheme_noServer(t *testing.T) {
	a, _ := themeTestApp(t)
	if err := saveChatTheme(a, "try-to-play-dark-1080"); err != nil {
		t.Fatal(err)
	}
}

func TestChatPageFollowsSavedTheme(t *testing.T) {
	a, base := startThemeAppWith(t, t.TempDir())
	if err := saveChatTheme(a, "try-to-play-dark-1440"); err != nil {
		t.Fatal(err)
	}
	client := &http.Client{CheckRedirect: func(*http.Request, []*http.Request) error {
		return http.ErrUseLastResponse
	}}
	page := base + obs.PathChat + obs.SocketQuery(version.String())
	res, err := client.Get(page + "&cap=3")
	if err != nil {
		t.Fatal(err)
	}
	res.Body.Close()
	if loc := res.Header.Get("Location"); res.StatusCode != http.StatusFound ||
		!strings.Contains(loc, "theme=try-to-play-dark-1440") || !strings.Contains(loc, "cap=3") {
		t.Fatalf("status %d, location %q", res.StatusCode, loc)
	}
	res, err = client.Get(page + "&autoupdate=false")
	if err != nil {
		t.Fatal(err)
	}
	res.Body.Close()
	if res.StatusCode != http.StatusOK {
		t.Fatalf("autoupdate=false: status %d", res.StatusCode)
	}
}

// The saved name is read at startup, before any pick in this session.
func TestChatPageFollowsThemeFromConfig(t *testing.T) {
	root := t.TempDir()
	first, _ := startThemeAppWith(t, root)
	if err := saveChatTheme(first, "try-to-play-dark-1080"); err != nil {
		t.Fatal(err)
	}
	a, base := startThemeAppWith(t, root)
	a.mu.Lock()
	a.loadLocked()
	a.mu.Unlock()
	c := dialFollowChat(t, base, "")
	if got := readFollowChat(t, c); got.Theme != "try-to-play-dark-1080" {
		t.Fatalf("hello %+v", got)
	}
}
