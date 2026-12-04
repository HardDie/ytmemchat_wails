package theme

import (
	"reflect"
	"testing"
	"testing/fstest"
)

func TestList_builtinOnly(t *testing.T) {
	got := List(nil, Builtin())
	want := []Entry{
		{Name: "default", Builtin: true},
		{Name: "try-to-play-dark-1080", Builtin: true},
		{Name: "try-to-play-dark-1440", Builtin: true},
		{Name: "try-to-play-winter-1080", Builtin: true},
		{Name: "try-to-play-winter-1440", Builtin: true},
	}
	if !reflect.DeepEqual(got, want) {
		t.Fatalf("got %+v", got)
	}
}

func TestList_userAndOverride(t *testing.T) {
	user := fstest.MapFS{
		"themes/aaa.json":     {Data: []byte(`{}`)},
		"themes/default.json": {Data: []byte(`{}`)},
		"themes/Bad.json":     {Data: []byte(`{}`)},
		"themes/notes.txt":    {Data: []byte(`x`)},
	}
	builtin := fstest.MapFS{
		"themes/default.json": {Data: []byte(`{}`)},
		"themes/zzz.json":     {Data: []byte(`{}`)},
	}
	got := List(user, builtin)
	want := []Entry{
		{Name: "default", Builtin: true, User: true},
		{Name: "aaa", User: true},
		{Name: "zzz", Builtin: true},
	}
	if !reflect.DeepEqual(got, want) {
		t.Fatalf("got %+v", got)
	}
}
