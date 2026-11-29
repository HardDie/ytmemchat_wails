package home

import (
	"errors"
	"reflect"
	"testing"
)

func TestGetChatThemes(t *testing.T) {
	want := []ChatTheme{{Name: "default", Builtin: true}, {Name: "mine", User: true}}
	h := New(&homeStub{themes: want})
	if got := h.GetChatThemes(); !reflect.DeepEqual(got, want) {
		t.Fatalf("got %+v", got)
	}
}

func TestChatURLWithTheme(t *testing.T) {
	h := New(&homeStub{obs: OBSStatus{ChatURL: "http://127.0.0.1:8080/obs/chat"}})
	if got := h.ChatURLWithTheme("mine"); got != "http://127.0.0.1:8080/obs/chat?theme=mine" {
		t.Fatalf("got %q", got)
	}
}

func TestOpenThemesFolder(t *testing.T) {
	h := New(&homeStub{themesDir: t.TempDir()})
	if err := h.OpenThemesFolder(); err != nil {
		t.Fatal(err)
	}
	boom := errors.New("boom")
	h = New(&homeStub{themesErr: boom})
	if err := h.OpenThemesFolder(); !errors.Is(err, boom) {
		t.Fatalf("err %v", err)
	}
}

func TestGetSetChatTheme(t *testing.T) {
	st := &homeStub{chatTheme: "default"}
	h := New(st)
	if got := h.GetChatTheme(); got != "default" {
		t.Fatalf("got %q", got)
	}
	if err := h.SetChatTheme("mine"); err != nil {
		t.Fatal(err)
	}
	if got := h.GetChatTheme(); got != "mine" {
		t.Fatalf("got %q", got)
	}
	boom := errors.New("boom")
	st.setThemeErr = boom
	if err := h.SetChatTheme("x"); !errors.Is(err, boom) {
		t.Fatalf("err %v", err)
	}
}
