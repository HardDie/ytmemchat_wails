package theme

import (
	"bytes"
	"io/fs"
	"reflect"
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
