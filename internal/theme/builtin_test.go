package theme

import (
	"bytes"
	"io/fs"
	"reflect"
	"regexp"
	"strings"
	"testing"
)

func TestBuiltinDefaultMatchesDefault(t *testing.T) {
	b, err := fs.ReadFile(Builtin(), "themes/"+DefaultName+".json")
	if err != nil {
		t.Fatal(err)
	}
	got, err := Parse(DefaultName, b)
	if err != nil {
		t.Fatal(err)
	}
	want := Default()
	if !reflect.DeepEqual(got, want) {
		t.Fatalf("builtin default.json = %+v, want %+v", got, want)
	}
	if !bytes.Equal(got.CSS(nil), want.CSS(nil)) {
		t.Fatalf("CSS differs:\n%s\nwant:\n%s", got.CSS(nil), want.CSS(nil))
	}
}

func TestBuiltinStore(t *testing.T) {
	s := NewStore(Builtin())
	names := s.Names()
	found := false
	for _, n := range names {
		found = found || n == DefaultName
	}
	if !found {
		t.Fatalf("Names() = %v, want %q", names, DefaultName)
	}
	if _, err := s.Theme(DefaultName); err != nil {
		t.Fatal(err)
	}
}

// emojiImport is the last @import of every theme.
const emojiImport = `@import url("/obs/fonts/noto-color-emoji/font.css");` + "\n"

func TestBuiltinThemesImportEmojiFont(t *testing.T) {
	s := NewStore(Builtin())
	for _, name := range s.Names() {
		th, err := s.Theme(name)
		if err != nil {
			t.Fatalf("%s: %v", name, err)
		}
		css := string(th.CSS(s.FontURL("/obs/fonts")))
		if !strings.Contains(css, emojiImport+":root {") {
			t.Errorf("%s CSS wants the emoji @import last:\n%s", name, css)
		}
	}
}

func TestBuiltinTryToPlayDark(t *testing.T) {
	s := NewStore(Builtin())
	want := []string{
		DefaultName,
		"try-to-play-dark-1080", "try-to-play-dark-1440",
		"try-to-play-winter-1080", "try-to-play-winter-1440",
	}
	if got := s.Names(); !reflect.DeepEqual(got, want) {
		t.Fatalf("Names() = %v, want %v", got, want)
	}
	for _, name := range want[1:3] {
		th, err := s.Theme(name)
		if err != nil {
			t.Fatalf("%s: %v", name, err)
		}
		css := string(th.CSS(s.FontURL("/obs/fonts")))
		imp := `@import url("/obs/fonts/manrope/font.css");` + "\n" + emojiImport
		if !strings.HasPrefix(css, imp) || strings.Count(css, "@import") != 2 {
			t.Fatalf("%s CSS wants Manrope and emoji @imports first:\n%s", name, css)
		}
	}
}

func TestBuiltinTryToPlayWinter(t *testing.T) {
	s := NewStore(Builtin())
	for _, name := range []string{"try-to-play-winter-1080", "try-to-play-winter-1440"} {
		th, err := s.Theme(name)
		if err != nil {
			t.Fatalf("%s: %v", name, err)
		}
		css := string(th.CSS(s.FontURL("/obs/fonts")))
		imp := `@import url("/obs/fonts/lobster/font.css");` + "\n" +
			`@import url("/obs/fonts/manrope/font.css");` + "\n" + emojiImport
		if !strings.HasPrefix(css, imp) || strings.Count(css, "@import") != 3 {
			t.Fatalf("%s CSS wants Lobster, Manrope, and emoji @imports first:\n%s", name, css)
		}
	}
}

var fontURLRe = regexp.MustCompile(`url\(\s*['"]?([^'")]+)['"]?\s*\)`)

func TestBuiltinManrope(t *testing.T) {
	checkBuiltinFont(t, "Manrope", "manrope")
	s := NewStore(Builtin())
	if _, err := s.FontFile("manrope", "OFL.txt"); err == nil {
		t.Fatal("FontFile served OFL.txt")
	}
}

func TestBuiltinLobster(t *testing.T) {
	checkBuiltinFont(t, "Lobster", "lobster")
}

func TestBuiltinEmoji(t *testing.T) {
	checkBuiltinFont(t, EmojiFamily, "noto-color-emoji")
}

func checkBuiltinFont(t *testing.T, family, dir string) {
	t.Helper()
	s := NewStore(Builtin())
	if !s.HasFont(family) {
		t.Fatalf("HasFont(%s) = false", family)
	}
	css, err := s.FontFile(dir, FontCSS)
	if err != nil {
		t.Fatal(err)
	}
	refs := fontURLRe.FindAllStringSubmatch(string(css), -1)
	if len(refs) == 0 {
		t.Fatalf("%s/font.css has no url(...):\n%s", dir, css)
	}
	for _, m := range refs {
		b, err := s.FontFile(dir, m[1])
		if err != nil {
			t.Fatalf("%s/font.css url(%s): %v", dir, m[1], err)
		}
		if !bytes.HasPrefix(b, []byte("wOF2")) {
			t.Fatalf("%s is not woff2", m[1])
		}
	}
}
