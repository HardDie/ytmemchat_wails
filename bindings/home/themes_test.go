package home

import "testing"

func TestChatURLWithTheme(t *testing.T) {
	h := New(&homeStub{obs: OBSStatus{ChatURL: "http://127.0.0.1:8080/obs/chat"}})
	if got := h.ChatURLWithTheme("mine"); got != "http://127.0.0.1:8080/obs/chat?theme=mine" {
		t.Fatalf("got %q", got)
	}
}

func TestGetChatTheme(t *testing.T) {
	h := New(&homeStub{chatTheme: "mine"})
	if got := h.GetChatTheme(); got != "mine" {
		t.Fatalf("got %q", got)
	}
}
