// Package update is the Wails binding for the Update pane.
package update

import (
	"context"
	"sync"
	"time"

	ghupdate "github.com/HardDie/ytmemchat_wails/pkg/update"
	"github.com/HardDie/ytmemchat_wails/pkg/version"
)

const (
	githubOwner = "HardDie"
	githubRepo  = "ytmemchat_wails"
	binaryName  = "ytmemchat"

	// ProgressEvent is the Wails event name for download progress.
	ProgressEvent = "update:progress"

	progressEvery = 100 * time.Millisecond
)

// Progress is the payload of ProgressEvent.
type Progress struct {
	// Done is the archive bytes received so far.
	Done int64 `json:"done"`
	// Total is the archive size, or -1 when unknown.
	Total int64 `json:"total"`
}

// Update exposes GitHub release check, download, and quit-and-install.
type Update struct {
	app api
	c   *ghupdate.Client

	mu   sync.Mutex
	last time.Time
	now  func() time.Time
}

type api interface {
	DialogContext() context.Context
	Emit(name string, data any)
}

// New wraps the application core for the Update pane.
func New(app api) *Update {
	u := &Update{app: app, now: time.Now, c: ghupdate.New(ghupdate.Config{
		Owner:   githubOwner,
		Repo:    githubRepo,
		Name:    binaryName,
		Current: version.String(),
	})}
	u.c.Progress = u.progress
	return u
}

// progress emits ProgressEvent at most every progressEvery.
// The first and the last report always go out.
func (u *Update) progress(done, total int64) {
	u.mu.Lock()
	t := u.now()
	final := total >= 0 && done >= total
	if done != 0 && !final && t.Sub(u.last) < progressEvery {
		u.mu.Unlock()
		return
	}
	u.last = t
	u.mu.Unlock()
	u.app.Emit(ProgressEvent, Progress{Done: done, Total: total})
}

// Check returns the latest GitHub release compared to this binary.
func (u *Update) Check() (ghupdate.Status, error) {
	return u.c.Check()
}

// Download fetches and checksums the archive for this OS.
// It emits ProgressEvent while the archive streams in.
func (u *Update) Download() error {
	return u.c.Download()
}

// ApplyAndQuit starts a helper to replace this install, then quits the window.
func (u *Update) ApplyAndQuit() error {
	if err := u.c.Apply(); err != nil {
		return err
	}
	quit(u.app.DialogContext())
	return nil
}
