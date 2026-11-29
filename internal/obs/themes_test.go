package obs

import (
	"io"
	"net/http"
	"net/url"
	"strings"
	"testing"
	"testing/fstest"

	"github.com/HardDie/ytmemchat_wails/internal/theme"
)

const defaultLinkV1 = `<link rel="stylesheet" href="/obs/themes/default/theme.css?v=v1">`

func testThemeStore() *theme.Store {
	user := fstest.MapFS{
		"themes/demo.json": {Data: []byte(`{
			"fonts": {"message": {"family": "Manrope", "weight": 500}},
			"colors": {"message": "#123456"}
		}`)},
		"themes/broken.json":          {Data: []byte(`{`)},
		"fonts/manrope/font.css":      {Data: []byte(`@font-face { font-family: 'Manrope'; src: url(manrope-500.woff2) format('woff2'); }`)},
		"fonts/manrope/manrope.woff2": {Data: []byte("wOF2data")},
		"fonts/manrope/notes.txt":     {Data: []byte("text")},
		"fonts/manrope/page.html":     {Data: []byte("<b>x</b>")},
	}
	return theme.NewStore(user, theme.Builtin())
}

func get(t *testing.T, client *http.Client, u string) (*http.Response, string) {
	t.Helper()
	if client == nil {
		client = http.DefaultClient
	}
	res, err := client.Get(u)
	if err != nil {
		t.Fatal(err)
	}
	b, _ := io.ReadAll(res.Body)
	res.Body.Close()
	return res, string(b)
}

func chatURL(base, themeName string) string {
	q := url.Values{QueryVersion: {"v1"}}
	if themeName != "-" {
		q.Set(QueryTheme, themeName)
	}
	return base + PathChat + "?" + q.Encode()
}

func TestChatThemeLinkDefault(t *testing.T) {
	_, ts := startTest(t, Config{Version: "v1"})
	res, body := get(t, nil, chatURL(ts.URL, "default"))
	if res.StatusCode != http.StatusOK {
		t.Fatalf("status %d", res.StatusCode)
	}
	if strings.Count(body, defaultLinkV1) != 1 {
		t.Fatalf("want one default link in %s", body)
	}
	if strings.Contains(body, themeCSSToken) {
		t.Fatal("raw theme token in chat html")
	}
	link := strings.Index(body, defaultLinkV1)
	style := strings.Index(body, "</style>")
	fontSize := strings.Index(body, "fontSize")
	if !(style < link && link < fontSize && link < strings.Index(body, "</head>")) {
		t.Fatalf("link at %d, want after </style> (%d) in head and before fontSize (%d)", link, style, fontSize)
	}
}

func TestChatThemeFallback(t *testing.T) {
	_, ts := startTest(t, Config{Version: "v1", Themes: testThemeStore()})
	for _, name := range []string{"-", "", "../x", "Nope", "missing", "broken", `"><script>`} {
		res, body := get(t, nil, chatURL(ts.URL, name))
		if res.StatusCode != http.StatusOK {
			t.Fatalf("%q: status %d", name, res.StatusCode)
		}
		if !strings.Contains(body, defaultLinkV1) {
			t.Errorf("%q: no default link", name)
		}
		if strings.Contains(body, `"><script>`) {
			t.Errorf("%q: name leaked into html", name)
		}
		if strings.Contains(body, themeCSSToken) {
			t.Errorf("%q: raw theme token", name)
		}
	}
}

func TestChatCustomTheme(t *testing.T) {
	_, ts := startTest(t, Config{Version: "v1", Themes: testThemeStore()})
	_, body := get(t, nil, chatURL(ts.URL, "demo"))
	want := `<link rel="stylesheet" href="/obs/themes/demo/theme.css?v=v1">`
	if !strings.Contains(body, want) {
		t.Fatalf("no demo link in %s", body)
	}

	res, css := get(t, nil, ts.URL+PathThemes+"demo/theme.css?v=v1")
	if res.StatusCode != http.StatusOK {
		t.Fatalf("status %d", res.StatusCode)
	}
	if ct := res.Header.Get("Content-Type"); ct != "text/css; charset=utf-8" {
		t.Fatalf("content type %q", ct)
	}
	if cc := res.Header.Get("Cache-Control"); cc != "no-store" {
		t.Fatalf("cache control %q", cc)
	}
	if !strings.HasPrefix(css, `@import url("/obs/fonts/manrope/font.css?v=v1");`) {
		t.Fatalf("missing font import:\n%s", css)
	}
	for _, s := range []string{":root {", "--chat-colors-message: #123456;", "--chat-fonts-message-family: 'Manrope'"} {
		if !strings.Contains(css, s) {
			t.Errorf("css missing %q:\n%s", s, css)
		}
	}
}

func TestThemeCSSNilStoreUsesBuiltin(t *testing.T) {
	_, ts := startTest(t, Config{})
	res, css := get(t, nil, ts.URL+PathThemes+"default/theme.css")
	if res.StatusCode != http.StatusOK || !strings.Contains(css, "--chat-colors-message:") {
		t.Fatalf("status %d body %s", res.StatusCode, css)
	}
}

func TestThemeCSSErrors(t *testing.T) {
	_, ts := startTest(t, Config{Themes: testThemeStore()})
	cases := map[string]int{
		"Nope/theme.css":       http.StatusNotFound,
		"missing/theme.css":    http.StatusNotFound,
		"%2e%2e/theme.css":     http.StatusNotFound,
		"demo/other.css":       http.StatusNotFound,
		"demo":                 http.StatusNotFound,
		"broken/theme.css":     http.StatusInternalServerError,
		"..%2fdemo/theme.css":  http.StatusNotFound,
		"demo%2ftheme.css":     http.StatusNotFound,
		"demo/theme.css/extra": http.StatusNotFound,
	}
	for p, want := range cases {
		res, _ := get(t, nil, ts.URL+PathThemes+p)
		if res.StatusCode != want {
			t.Errorf("%s: status %d, want %d", p, res.StatusCode, want)
		}
	}
}

func TestFontRoute(t *testing.T) {
	_, ts := startTest(t, Config{Themes: testThemeStore()})
	ok := map[string]string{
		"manrope/font.css":      "text/css; charset=utf-8",
		"manrope/manrope.woff2": "font/woff2",
	}
	for p, ct := range ok {
		res, body := get(t, nil, ts.URL+PathFonts+p)
		if res.StatusCode != http.StatusOK {
			t.Fatalf("%s: status %d", p, res.StatusCode)
		}
		if got := res.Header.Get("Content-Type"); got != ct {
			t.Errorf("%s: content type %q, want %q", p, got, ct)
		}
		if res.Header.Get("Cache-Control") != "no-store" {
			t.Errorf("%s: no no-store", p)
		}
		if body == "" {
			t.Errorf("%s: empty body", p)
		}
	}
	if _, body := get(t, nil, ts.URL+PathFonts+"manrope/manrope.woff2"); body != "wOF2data" {
		t.Fatalf("woff2 body %q", body)
	}
}

func TestFontRouteRejects(t *testing.T) {
	_, ts := startTest(t, Config{Themes: testThemeStore()})
	for _, p := range []string{
		"../manrope/font.css",
		"%2e%2e/manrope/font.css",
		"manrope/%2e%2e",
		"manrope/%2e%2e%2fmanrope%2ffont.css",
		"manrope%2ffont.css",
		"manrope/notes.txt",
		"manrope/page.html",
		"manrope/missing.woff2",
		"Manrope/font.css",
		"nofont/font.css",
		"manrope/",
	} {
		// The default client follows a clean-path redirect from the mux.
		res, body := get(t, nil, ts.URL+PathFonts+p)
		if res.StatusCode != http.StatusNotFound {
			t.Errorf("%s: status %d, want 404 (%q)", p, res.StatusCode, body)
		}
	}
}

func TestThemeVersionRedirectKeepsTheme(t *testing.T) {
	_, ts := startTest(t, Config{Version: "v9", Themes: testThemeStore()})
	client := &http.Client{CheckRedirect: func(*http.Request, []*http.Request) error {
		return http.ErrUseLastResponse
	}}
	res, _ := get(t, client, ts.URL+PathChat+"?"+QueryTheme+"=demo&"+QueryVersion+"=old")
	if res.StatusCode != http.StatusFound {
		t.Fatalf("status %d", res.StatusCode)
	}
	if loc := res.Header.Get("Location"); loc != "/obs/chat?theme=demo&v=v9" {
		t.Fatalf("location %q", loc)
	}
}

func TestOverlayHasNoThemeLink(t *testing.T) {
	_, ts := startTest(t, Config{Version: "v1", Themes: testThemeStore()})
	_, body := get(t, nil, ts.URL+PathOverlay+"?"+QueryTheme+"=demo&"+QueryVersion+"=v1")
	if strings.Contains(body, PathThemes) || strings.Contains(body, themeCSSToken) {
		t.Fatal("overlay html must not link a theme")
	}
	if strings.Contains(string(overlayHTML), themeCSSToken) {
		t.Fatal("overlay.html has a theme token")
	}
}

func TestGuard_themeRoutes(t *testing.T) {
	_, ts := startTest(t, Config{Themes: testThemeStore()})
	for _, p := range []string{PathThemes + "demo/theme.css", PathFonts + "manrope/font.css"} {
		if got := doRequest(t, http.MethodGet, ts.URL+p, "", ""); got != http.StatusOK {
			t.Errorf("%s 127.0.0.1: status %d", p, got)
		}
		if got := doRequest(t, http.MethodGet, ts.URL+p, "evil.example:8080", ""); got != http.StatusForbidden {
			t.Errorf("%s DNS rebinding host: status %d", p, got)
		}
	}
}
