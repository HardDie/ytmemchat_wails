package home

import (
	"context"

	"github.com/HardDie/ytmemchat_wails/internal/obs"
	"github.com/HardDie/ytmemchat_wails/internal/youtube"
)

type homeStub struct {
	obs         OBSStatus
	run         RunStatus
	overlay     *obs.Server
	streamID    string
	apiKey      string
	ctx         context.Context
	lookup      func(context.Context, string, string) (youtube.LatestBroadcast, error)
	notified    bool
	startErr    error
	startCalled bool
	stopCalled  bool
	themes      []ChatTheme
	themesDir   string
	themesErr   error
	chatTheme   string
	setThemeErr error
}

func (s *homeStub) Start() error {
	s.startCalled = true
	return s.startErr
}

func (s *homeStub) Stop() { s.stopCalled = true }

func (s *homeStub) GetRunStatus() RunStatus { return s.run }

func (s *homeStub) GetOBSStatus() OBSStatus { return s.obs }

func (s *homeStub) OverlayServer() *obs.Server { return s.overlay }

func (s *homeStub) SavedYouTube() (streamID, apiKey string) {
	return s.streamID, s.apiKey
}

func (s *homeStub) DialogContext() context.Context { return s.ctx }

func (s *homeStub) LookupBroadcast(ctx context.Context, apiKey, videoID string) (youtube.LatestBroadcast, error) {
	if s.lookup == nil {
		return youtube.LatestBroadcast{}, nil
	}
	return s.lookup(ctx, apiKey, videoID)
}

func (s *homeStub) NotifyRun() { s.notified = true }

func (s *homeStub) ChatThemes() []ChatTheme { return s.themes }

func (s *homeStub) ChatURLWithTheme(name string) string {
	if name == "" {
		return s.obs.ChatURL
	}
	return s.obs.ChatURL + "?theme=" + name
}

func (s *homeStub) ThemesFolder() (string, error) { return s.themesDir, s.themesErr }

func (s *homeStub) ChatTheme() string { return s.chatTheme }

func (s *homeStub) SetChatTheme(name string) error {
	if s.setThemeErr != nil {
		return s.setThemeErr
	}
	s.chatTheme = name
	return nil
}
