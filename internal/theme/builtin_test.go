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

func TestBuiltinTryToPlayDark(t *testing.T) {
	s := NewStore(Builtin())
	want := []string{DefaultName, "try-to-play-dark-1080", "try-to-play-dark-1440"}
	if got := s.Names(); !reflect.DeepEqual(got, want) {
		t.Fatalf("Names() = %v, want %v", got, want)
	}
	for _, name := range want[1:] {
		th, err := s.Theme(name)
		if err != nil {
			t.Fatalf("%s: %v", name, err)
		}
		css := string(th.CSS(s.FontURL("/obs/fonts")))
		imp := `@import url("/obs/fonts/manrope/font.css");` + "\n"
		if !strings.HasPrefix(css, imp) || strings.Count(css, "@import") != 1 {
			t.Fatalf("%s CSS wants one Manrope @import first:\n%s", name, css)
		}
	}
}

var fontURLRe = regexp.MustCompile(`url\(\s*['"]?([^'")]+)['"]?\s*\)`)

func TestBuiltinManrope(t *testing.T) {
	s := NewStore(Builtin())
	if !s.HasFont("Manrope") {
		t.Fatal("HasFont(Manrope) = false")
	}
	css, err := s.FontFile("manrope", FontCSS)
	if err != nil {
		t.Fatal(err)
	}
	refs := fontURLRe.FindAllStringSubmatch(string(css), -1)
	if len(refs) == 0 {
		t.Fatalf("font.css has no url(...):\n%s", css)
	}
	for _, m := range refs {
		b, err := s.FontFile("manrope", m[1])
		if err != nil {
			t.Fatalf("font.css url(%s): %v", m[1], err)
		}
		if !bytes.HasPrefix(b, []byte("wOF2")) {
			t.Fatalf("%s is not woff2", m[1])
		}
	}
	if _, err := s.FontFile("manrope", "OFL.txt"); err == nil {
		t.Fatal("FontFile served OFL.txt")
	}
}
