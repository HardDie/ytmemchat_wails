package obs

import (
	"net/http"
	"net/url"
	"strings"
	"testing"
	"time"

	"github.com/gorilla/websocket"
)

func savedTheme(name string) func() string {
	return func() string { return name }
}

func noFollowClient() *http.Client {
	return &http.Client{CheckRedirect: func(*http.Request, []*http.Request) error {
		return http.ErrUseLastResponse
	}}
}

func TestAutoUpdateOn(t *testing.T) {
	for raw, want := range map[string]bool{
		"":                 true,
		"autoupdate":       true,
		"autoupdate=1":     true,
		"autoupdate=true":  true,
		"autoupdate=yes":   true,
		"autoupdate=0":     false,
		"autoupdate=false": false,
	} {
		q, _ := url.ParseQuery(raw)
		if got := autoUpdateOn(q); got != want {
			t.Errorf("%q: got %v, want %v", raw, got, want)
		}
	}
}

func TestChatFollowRedirect(t *testing.T) {
	cases := []struct {
		name, saved, query, want string
	}{
		{"no theme to saved", "demo", "cap=3&v=v1", "/obs/chat?cap=3&theme=demo&v=v1"},
		{"other theme to saved", "demo", "theme=try-to-play-dark-1080&transparent=1&v=v1",
			"/obs/chat?theme=demo&transparent=1&v=v1"},
		{"saved default drops theme", "default", "fontSize=20px&theme=demo&v=v1",
			"/obs/chat?fontSize=20px&v=v1"},
		{"unknown saved is default", "nope", "theme=demo&v=v1", "/obs/chat?v=v1"},
		{"autoupdate true is kept", "demo", "autoupdate=true&v=v1",
			"/obs/chat?autoupdate=true&theme=demo&v=v1"},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			_, ts := startTest(t, Config{Version: "v1", Themes: testThemeStore(), ChatTheme: savedTheme(tc.saved)})
			res, _ := get(t, noFollowClient(), ts.URL+PathChat+"?"+tc.query)
			if res.StatusCode != http.StatusFound {
				t.Fatalf("status %d", res.StatusCode)
			}
			if loc := res.Header.Get("Location"); loc != tc.want {
				t.Fatalf("location %q, want %q", loc, tc.want)
			}
		})
	}
}

func TestChatFollowNoRedirect(t *testing.T) {
	cases := []struct {
		name, query, link string
		chatTheme         func() string
	}{
		{"autoupdate=0", "autoupdate=0&v=v1", defaultLinkV1, savedTheme("demo")},
		{"autoupdate=false", "autoupdate=false&theme=default&v=v1", defaultLinkV1, savedTheme("demo")},
		{"same theme", "theme=demo&v=v1", "/obs/themes/demo/theme.css?v=v1", savedTheme("demo")},
		{"invalid page theme is default", "theme=../x&v=v1", defaultLinkV1, savedTheme("default")},
		{"nil ChatTheme", "theme=demo&v=v1", "/obs/themes/demo/theme.css?v=v1", nil},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			_, ts := startTest(t, Config{Version: "v1", Themes: testThemeStore(), ChatTheme: tc.chatTheme})
			res, body := get(t, noFollowClient(), ts.URL+PathChat+"?"+tc.query)
			if res.StatusCode != http.StatusOK {
				t.Fatalf("status %d, location %q", res.StatusCode, res.Header.Get("Location"))
			}
			if !strings.Contains(body, tc.link) {
				t.Fatalf("want %s in %s", tc.link, body)
			}
		})
	}
}

// A stale v redirects first, with the theme unchanged. The theme moves on the next load.
func TestChatFollowVersionFirst(t *testing.T) {
	_, ts := startTest(t, Config{Version: "v9", Themes: testThemeStore(), ChatTheme: savedTheme("demo")})
	client := noFollowClient()
	res, _ := get(t, client, ts.URL+PathChat+"?cap=3&v=old")
	if loc := res.Header.Get("Location"); res.StatusCode != http.StatusFound || loc != "/obs/chat?cap=3&v=v9" {
		t.Fatalf("status %d, location %q", res.StatusCode, loc)
	}
	res, _ = get(t, client, ts.URL+"/obs/chat?cap=3&v=v9")
	if loc := res.Header.Get("Location"); res.StatusCode != http.StatusFound || loc != "/obs/chat?cap=3&theme=demo&v=v9" {
		t.Fatalf("status %d, location %q", res.StatusCode, loc)
	}
}

func dialChat(t *testing.T, base, query string) *websocket.Conn {
	t.Helper()
	u := "ws" + strings.TrimPrefix(base, "http") + PathChatWS + "?" + query
	c, _, err := websocket.DefaultDialer.Dial(u, nil)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { c.Close() })
	return c
}

func readChat(t *testing.T, c *websocket.Conn) ChatEvent {
	t.Helper()
	_ = c.SetReadDeadline(time.Now().Add(2 * time.Second))
	var got ChatEvent
	if err := c.ReadJSON(&got); err != nil {
		t.Fatal(err)
	}
	return got
}

func TestChatSocketHello(t *testing.T) {
	_, ts := startTest(t, Config{Version: "v1", Themes: testThemeStore(), ChatTheme: savedTheme("demo")})
	c := dialChat(t, ts.URL, "v=v1")
	got := readChat(t, c)
	if got.Type != string(PayloadTypeChatTheme) || got.Theme != "demo" {
		t.Fatalf("%+v", got)
	}
}

func TestChatSocketHelloResolvesUnknown(t *testing.T) {
	_, ts := startTest(t, Config{Version: "v1", Themes: testThemeStore(), ChatTheme: savedTheme("nope")})
	got := readChat(t, dialChat(t, ts.URL, "v=v1"))
	if got.Type != string(PayloadTypeChatTheme) || got.Theme != "default" {
		t.Fatalf("%+v", got)
	}
}

// No hello: the first event is the next chat line.
func TestChatSocketNoHello(t *testing.T) {
	for _, tc := range []struct {
		name      string
		query     string
		chatTheme func() string
	}{
		{"autoupdate=false", "autoupdate=false&v=v1", savedTheme("demo")},
		{"nil ChatTheme", "v=v1", nil},
	} {
		t.Run(tc.name, func(t *testing.T) {
			s, ts := startTest(t, Config{Version: "v1", Themes: testThemeStore(), ChatTheme: tc.chatTheme})
			c := dialChat(t, ts.URL, tc.query)
			time.Sleep(30 * time.Millisecond)
			s.PublishChat(NewChatEvent("Ada", "", "hello", time.Time{}))
			if got := readChat(t, c); got.Type != "" || got.MessageText != "hello" {
				t.Fatalf("%+v", got)
			}
		})
	}
}

func TestPublishChatTheme(t *testing.T) {
	s, ts := startTest(t, Config{Version: "v1", Themes: testThemeStore(), ChatTheme: savedTheme("default")})
	a := dialChat(t, ts.URL, "v=v1")
	b := dialChat(t, ts.URL, "autoupdate=false&v=v1")
	if got := readChat(t, a); got.Theme != "default" {
		t.Fatalf("hello %+v", got)
	}
	time.Sleep(30 * time.Millisecond)
	s.PublishChatTheme("demo")
	for _, c := range []*websocket.Conn{a, b} {
		got := readChat(t, c)
		if got.Type != string(PayloadTypeChatTheme) || got.Theme != "demo" {
			t.Fatalf("%+v", got)
		}
	}
}
