package theme

import (
	"errors"
	"io/fs"
	"reflect"
	"strings"
	"testing"
	"testing/fstest"
)

const fixture = `{
  "theme": "ignored",
  "about": "unknown keys are ignored",
  "fonts": {
    "username": {"family": "Manrope", "weight": 700},
    "message":  {"family": "Manrope", "weight": 500},
    "badge":    {"family": "Open Sans", "weight": 700, "letter_spacing": "0.08em", "transform": "uppercase"}
  },
  "sizes": {"message": 22, "username": 22, "badge": 15, "line_height": 1.4,
            "message_gap": 10, "badge_padding": "2px 8px", "badge_radius": 6},
  "colors": {
    "message": "#f5ece0",
    "usernames": ["#f2a541", "#ffcf8a"],
    "roles": {
      "owner": {"name": "#f2a541", "badge_bg": "#f2a541", "badge_text": "#1a0f06"},
      "moderator": {"name": "#ffcf8a", "badge_bg": "#3a2a1e", "badge_text": "#ffcf8a"},
      "member": {"name": "#f5b968"}
    }
  },
  "row": {"background": "transparent", "padding": 0, "radius": 0},
  "avatar": false,
  "effects": {"text_shadow": "0 2px 6px rgba(0, 0, 0, 0.6)", "enter": "slideDown 0.2s ease-out", "expire_seconds": 90},
  "page": {"background": "#1a0f06", "transparent": true}
}`

func TestStoreThemeFixture(t *testing.T) {
	s := NewStore(fstest.MapFS{"themes/dark-1080.json": {Data: []byte(fixture)}})
	th, err := s.Theme("dark-1080")
	if err != nil {
		t.Fatal(err)
	}
	checks := []struct{ got, want string }{
		{th.Name, "dark-1080"},
		{th.Fonts.Username.Family, "Manrope"},
		{string(th.Fonts.Message.Weight), "500"},
		{th.Fonts.Badge.Family, "Open Sans"},
		{string(th.Fonts.Badge.LetterSpacing), "0.08em"},
		{string(th.Sizes.Message), "22px"},
		{string(th.Sizes.Badge), "15px"},
		{string(th.Sizes.LineHeight), "1.4"},
		{string(th.Sizes.BadgePadding), "2px 8px"},
		{string(th.Sizes.BadgeRadius), "6px"},
		{string(th.Colors.Message), "#f5ece0"},
		{string(th.Colors.Roles.Moderator.BadgeBg), "#3a2a1e"},
		{string(th.Row.Background), "transparent"},
		{string(th.Row.Padding), "0px"},
		{string(th.Effects.Enter), "slideDown 0.2s ease-out"},
		{string(th.Page.Background), "#1a0f06"},
	}
	for i, c := range checks {
		if c.got != c.want {
			t.Errorf("check %d: got %q, want %q", i, c.got, c.want)
		}
	}
	if th.Avatar {
		t.Error("avatar: want false")
	}
	if !th.Page.Transparent {
		t.Error("page.transparent: want true")
	}
	if th.Effects.ExpireSeconds != 90 {
		t.Errorf("expire: got %v", th.Effects.ExpireSeconds)
	}
	if want := []Value{"#f2a541", "#ffcf8a"}; !reflect.DeepEqual(th.Colors.Usernames, want) {
		t.Errorf("usernames: got %v", th.Colors.Usernames)
	}
}

func TestStoreFirstSourceWins(t *testing.T) {
	user := fstest.MapFS{"themes/x.json": {Data: []byte(`{"colors":{"message":"#111111"}}`)}}
	builtin := fstest.MapFS{
		"themes/x.json": {Data: []byte(`{"colors":{"message":"#222222"}}`)},
		"themes/y.json": {Data: []byte(`{"colors":{"message":"#333333"}}`)},
	}
	s := NewStore(user, nil, builtin)
	for name, want := range map[string]Value{"x": "#111111", "y": "#333333"} {
		th, err := s.Theme(name)
		if err != nil {
			t.Fatal(err)
		}
		if th.Colors.Message != want {
			t.Errorf("%s: got %q, want %q", name, th.Colors.Message, want)
		}
	}
}

func TestStoreNames(t *testing.T) {
	user := fstest.MapFS{
		"themes/b.json":     {Data: []byte(`{}`)},
		"themes/a.json":     {Data: []byte(`{}`)},
		"themes/notes.txt":  {Data: []byte(`x`)},
		"themes/Bad.json":   {Data: []byte(`{}`)},
		"themes/dir.json/f": {Data: []byte(`{}`)},
	}
	builtin := fstest.MapFS{
		"themes/default.json": {Data: []byte(`{}`)},
		"themes/b.json":       {Data: []byte(`{}`)},
	}
	got := NewStore(user, fstest.MapFS{}, builtin).Names()
	want := []string{"a", "b", "default"}
	if !reflect.DeepEqual(got, want) {
		t.Errorf("got %v, want %v", got, want)
	}
	if got := NewStore().Names(); len(got) != 0 {
		t.Errorf("empty store: got %v", got)
	}
}

func TestStoreThemeErrors(t *testing.T) {
	s := NewStore(fstest.MapFS{
		"themes/broken.json":  {Data: []byte(`{"colors":`)},
		"themes/badtype.json": {Data: []byte(`{"sizes":{"message":true}}`)},
		"themes/inject.json":  {Data: []byte(`{"colors":{"message":"red; background: red"}}`)},
	})
	tests := []struct {
		name string
		want error
	}{
		{"../etc/passwd", ErrInvalidName},
		{"a..b", ErrInvalidName},
		{"Upper", ErrInvalidName},
		{"", ErrInvalidName},
		{"missing", ErrNotFound},
		{"inject", ErrInvalidValue},
	}
	for _, tt := range tests {
		if _, err := s.Theme(tt.name); !errors.Is(err, tt.want) {
			t.Errorf("%q: got %v, want %v", tt.name, err, tt.want)
		}
	}
	for _, name := range []string{"broken", "badtype"} {
		_, err := s.Theme(name)
		if err == nil || errors.Is(err, ErrNotFound) {
			t.Errorf("%q: got %v, want a parse error", name, err)
		}
	}
}

func TestParseRejectsInjectedValues(t *testing.T) {
	bad := []string{
		`{"colors":{"message":"red;"}}`,
		`{"colors":{"message":"red}"}}`,
		`{"colors":{"message":"{red"}}`,
		`{"colors":{"message":"</style>"}}`,
		`{"row":{"background":"URL(http://x)"}}`,
		`{"row":{"background":"u\\72l(x)"}}`,
		`{"effects":{"text_shadow":"0 0\n1px red"}}`,
		`{"colors":{"usernames":["#fff","red;"]}}`,
		`{"colors":{"usernames":["#fff, #000"]}}`,
		`{"fonts":{"message":{"family":"Inter', serif; x"}}}`,
		`{"fonts":{"badge":{"family":"a\"b"}}}`,
		`{"effects":{"expire_seconds":-1}}`,
	}
	for _, in := range bad {
		if _, err := Parse("x", []byte(in)); !errors.Is(err, ErrInvalidValue) {
			t.Errorf("%s: got %v, want ErrInvalidValue", in, err)
		}
	}
}

func TestParseDefaults(t *testing.T) {
	for _, in := range []string{`{}`, `{"fonts":null,"colors":{"message":"","usernames":[]}}`} {
		th, err := Parse("x", []byte(in))
		if err != nil {
			t.Fatal(err)
		}
		want := Default()
		want.Name = "x"
		if !reflect.DeepEqual(th, want) {
			t.Errorf("%s: got %+v, want %+v", in, th, want)
		}
	}
	th, err := Parse("x", []byte(`{"sizes":{"message":20},"avatar":false}`))
	if err != nil {
		t.Fatal(err)
	}
	if th.Sizes.Message != "20px" || th.Sizes.Username != "16px" || th.Avatar {
		t.Errorf("partial: got %+v", th.Sizes)
	}
	if th.Colors.Roles.Owner.BadgeBg != "#ffd700" {
		t.Errorf("owner badge: got %q", th.Colors.Roles.Owner.BadgeBg)
	}
}

func TestDefaultMatchesClassicLook(t *testing.T) {
	css := string(Default().CSS(nil))
	for _, want := range []string{
		"--chat-fonts-message-family: 'Inter', -apple-system, sans-serif, 'Apple Color Emoji', 'Segoe UI Emoji', 'Noto Color Emoji';",
		"--chat-colors-message: #efeff1;",
		"--chat-colors-usernames-first: #9147ff;",
		"--chat-sizes-message: 16px;",
		"--chat-row-background: rgba(255, 255, 255, 0.2);",
		"--chat-row-padding: 8px;",
		"--chat-row-radius: 6px;",
		"--chat-sizes-message-gap: 12px;",
		"--chat-sizes-badge: 0.7em;",
		"--chat-sizes-badge-padding: 2px 5px;",
		"--chat-sizes-badge-radius: 4px;",
		"--chat-fonts-badge-transform: uppercase;",
		"--chat-colors-roles-moderator-badge-bg: #e91916;",
		"--chat-colors-roles-owner-badge-bg: #ffd700;",
		"--chat-colors-roles-owner-badge-text: #000000;",
		"--chat-avatar-display: block;",
		"--chat-effects-text-shadow: none;",
		"--chat-effects-enter: slideDown 0.3s ease;",
		"--chat-effects-expire-seconds: 0;",
		"--chat-page-background: #18181b;",
		"--chat-page-fill: #18181b;",
	} {
		if !strings.Contains(css, want) {
			t.Errorf("missing %q in\n%s", want, css)
		}
	}
	if strings.Contains(css, "@import") {
		t.Error("nil resolver must not import")
	}
}

func TestCSSImportsAndVariables(t *testing.T) {
	src := fstest.MapFS{
		"themes/dark.json":          {Data: []byte(fixture)},
		"fonts/manrope/font.css":    {Data: []byte("@font-face{}")},
		"fonts/manrope/m-500.woff2": {Data: []byte("w")},
	}
	s := NewStore(src)
	th, err := s.Theme("dark")
	if err != nil {
		t.Fatal(err)
	}
	css := string(th.CSS(s.FontURL("/obs/fonts/")))
	imp := `@import url("/obs/fonts/manrope/font.css");`
	if strings.Count(css, imp) != 1 {
		t.Errorf("want one Manrope import:\n%s", css)
	}
	if strings.Contains(css, "open-sans") {
		t.Errorf("missing family must not import:\n%s", css)
	}
	if strings.Index(css, imp) > strings.Index(css, ":root {") {
		t.Error("imports must come before :root")
	}
	for _, want := range []string{
		"--chat-fonts-username-family: 'Manrope', -apple-system, sans-serif, 'Apple Color Emoji', 'Segoe UI Emoji', 'Noto Color Emoji';",
		"--chat-fonts-badge-family: 'Open Sans', -apple-system, sans-serif, 'Apple Color Emoji', 'Segoe UI Emoji', 'Noto Color Emoji';",
		"--chat-fonts-message-weight: 500;",
		"--chat-sizes-line-height: 1.4;",
		"--chat-sizes-message: 22px;",
		"--chat-colors-usernames: #f2a541, #ffcf8a;",
		"--chat-colors-usernames-first: #f2a541;",
		"--chat-colors-roles-moderator-badge-text: #ffcf8a;",
		"--chat-avatar-display: none;",
		"--chat-effects-text-shadow: 0 2px 6px rgba(0, 0, 0, 0.6);",
		"--chat-effects-expire-seconds: 90;",
		"--chat-page-background: #1a0f06;",
		"--chat-page-fill: transparent;",
	} {
		if !strings.Contains(css, want) {
			t.Errorf("missing %q in\n%s", want, css)
		}
	}
	bad := th.CSS(func(string) string { return `x");}body{color:red` })
	if strings.Contains(string(bad), "@import") {
		t.Errorf("unsafe URL must be skipped:\n%s", bad)
	}
}

func TestValidNameAndSlug(t *testing.T) {
	names := map[string]bool{
		"default": true, "try-to-play-dark-1080": true, "a.b_c": true, "font.css": true,
		"": false, ".hidden": false, "..": false, "a..b": false, "A": false,
		"a/b": false, "a b": false, strings.Repeat("a", 65): false, strings.Repeat("a", 64): true,
	}
	for in, want := range names {
		if got := ValidName(in); got != want {
			t.Errorf("ValidName(%q) = %v, want %v", in, got, want)
		}
	}
	slugs := map[string]string{"Manrope": "manrope", "Open Sans": "open-sans", " JetBrains Mono ": "jetbrains-mono"}
	for in, want := range slugs {
		if got := Slug(in); got != want {
			t.Errorf("Slug(%q) = %q, want %q", in, got, want)
		}
	}
}

func TestFontFile(t *testing.T) {
	user := fstest.MapFS{"fonts/manrope/font.css": {Data: []byte("user")}}
	builtin := fstest.MapFS{
		"fonts/manrope/font.css":   {Data: []byte("builtin")},
		"fonts/manrope/m.woff2":    {Data: []byte("w2")},
		"fonts/manrope/m.ttf":      {Data: []byte("ttf")},
		"fonts/manrope/readme.txt": {Data: []byte("txt")},
		"fonts/manrope/other.css":  {Data: []byte("css")},
	}
	s := NewStore(user, builtin)
	ok := map[string]string{"font.css": "user", "m.woff2": "w2", "m.ttf": "ttf"}
	for file, want := range ok {
		b, err := s.FontFile("manrope", file)
		if err != nil || string(b) != want {
			t.Errorf("%s: got %q, %v", file, b, err)
		}
	}
	tests := []struct {
		family, file string
		want         error
	}{
		{"manrope", "readme.txt", ErrInvalidName},
		{"manrope", "other.css", ErrInvalidName},
		{"manrope", "../font.css", ErrInvalidName},
		{"..", "font.css", ErrInvalidName},
		{"man..rope", "font.css", ErrInvalidName},
		{"Manrope", "font.css", ErrInvalidName},
		{"manrope", "x.woff", ErrNotFound},
		{"inter", "font.css", ErrNotFound},
	}
	for _, tt := range tests {
		if _, err := s.FontFile(tt.family, tt.file); !errors.Is(err, tt.want) {
			t.Errorf("%s/%s: got %v, want %v", tt.family, tt.file, err, tt.want)
		}
	}
	if !s.HasFont("Manrope") || s.HasFont("Inter") || s.HasFont("../x") {
		t.Error("HasFont mismatch")
	}
}

// errFS fails every open with a non-ErrNotExist error.
type errFS struct{}

func (errFS) Open(string) (fs.File, error) { return nil, fs.ErrPermission }

func TestStoreReadErrorStops(t *testing.T) {
	s := NewStore(errFS{}, fstest.MapFS{"themes/x.json": {Data: []byte(`{}`)}})
	if _, err := s.Theme("x"); !errors.Is(err, fs.ErrPermission) {
		t.Errorf("got %v, want ErrPermission", err)
	}
}

// TestCSSFamiliesEndWithEmojiFonts checks that every font-family variable
// keeps the theme family first and ends with the color emoji fonts.
func TestCSSFamiliesEndWithEmojiFonts(t *testing.T) {
	th, err := Parse("dark", []byte(fixture))
	if err != nil {
		t.Fatal(err)
	}
	const tail = ", -apple-system, sans-serif, 'Apple Color Emoji', 'Segoe UI Emoji', 'Noto Color Emoji';"
	for _, css := range []string{string(Default().CSS(nil)), string(th.CSS(nil))} {
		n := 0
		for _, line := range strings.Split(css, "\n") {
			line = strings.TrimSpace(line)
			name, val, ok := strings.Cut(line, ": ")
			if !ok || !strings.HasSuffix(name, "-family") {
				continue
			}
			n++
			if !strings.HasPrefix(val, "'") || !strings.HasSuffix(val, tail) {
				t.Errorf("%s = %q, want '<Family>'%s", name, val, tail)
			}
		}
		if n != 3 {
			t.Errorf("want 3 family variables, got %d in\n%s", n, css)
		}
	}
}

func TestPageBackground(t *testing.T) {
	th, err := Parse("x", []byte(`{"page":{"background":"#102030"}}`))
	if err != nil {
		t.Fatal(err)
	}
	css := string(th.CSS(nil))
	for _, want := range []string{"--chat-page-background: #102030;", "--chat-page-fill: #102030;"} {
		if !strings.Contains(css, want) {
			t.Errorf("missing %q in\n%s", want, css)
		}
	}
	th, err = Parse("x", []byte(`{"page":{"transparent":true}}`))
	if err != nil {
		t.Fatal(err)
	}
	if th.Page.Background != "#18181b" {
		t.Errorf("background: got %q, want default", th.Page.Background)
	}
	if css := string(th.CSS(nil)); !strings.Contains(css, "--chat-page-fill: transparent;") {
		t.Errorf("want transparent fill in\n%s", css)
	}
	if _, err := Parse("x", []byte(`{"page":{"background":"red;}body{x"}}`)); !errors.Is(err, ErrInvalidValue) {
		t.Errorf("unsafe background: got %v", err)
	}
}
