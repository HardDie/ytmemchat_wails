package update

import (
	"context"
	"errors"
	"net/http"
	"testing"
	"time"

	ghupdate "github.com/HardDie/ytmemchat_wails/pkg/update"
)

type stub struct{}

func (stub) DialogContext() context.Context { return context.Background() }

func (stub) Emit(string, any) {}

type recorder struct {
	stub
	got []Progress
}

func (r *recorder) Emit(name string, data any) {
	if name == ProgressEvent {
		r.got = append(r.got, data.(Progress))
	}
}

func TestProgress_throttles(t *testing.T) {
	r := &recorder{}
	u := New(r)
	now := time.Unix(0, 0)
	u.now = func() time.Time { return now }
	u.progress(0, 300)
	u.progress(100, 300)
	now = now.Add(progressEvery)
	u.progress(200, 300)
	u.progress(300, 300)
	want := []Progress{{0, 300}, {200, 300}, {300, 300}}
	if len(r.got) != len(want) {
		t.Fatalf("got %v", r.got)
	}
	for i := range want {
		if r.got[i] != want[i] {
			t.Fatalf("got %v", r.got)
		}
	}
}

func TestCheck_needsHTTP(t *testing.T) {
	u := New(stub{})
	u.c.API = "http://127.0.0.1:1"
	u.c.HTTP = &http.Client{Timeout: 200 * time.Millisecond}
	_, err := u.Check()
	if err == nil {
		t.Fatal("want error")
	}
}

func TestDownload_beforeCheck(t *testing.T) {
	u := New(stub{})
	if err := u.Download(); !errors.Is(err, ghupdate.ErrNotReady) {
		t.Fatalf("err = %v", err)
	}
}

func TestApply_beforeDownload(t *testing.T) {
	u := New(stub{})
	if err := u.ApplyAndQuit(); !errors.Is(err, ghupdate.ErrNoDownload) {
		t.Fatalf("err = %v", err)
	}
}
