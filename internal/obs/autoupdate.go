package obs

import (
	"net/http"
	"net/url"

	"github.com/HardDie/ytmemchat_wails/internal/theme"
)

// autoUpdateOn reports whether a chat page follows the saved theme.
// Only "0" and "false" turn it off.
func autoUpdateOn(q url.Values) bool {
	switch q.Get(QueryAutoUpdate) {
	case "0", "false":
		return false
	}
	return true
}

// followTheme returns the theme a chat page with query q should show.
// ok is false when the page does not follow: no ChatTheme, or autoupdate off.
// The name is resolved like a theme query, so it always renders.
func (s *Server) followTheme(q url.Values) (name string, ok bool) {
	if s.cfg.ChatTheme == nil || !autoUpdateOn(q) {
		return "", false
	}
	return s.chatThemeName(s.cfg.ChatTheme()), true
}

// redirectIfOtherTheme sends a following chat page to the saved theme.
// It reports whether it wrote a redirect.
func (s *Server) redirectIfOtherTheme(w http.ResponseWriter, r *http.Request) bool {
	q := r.URL.Query()
	want, ok := s.followTheme(q)
	if !ok || s.chatThemeName(q.Get(QueryTheme)) == want {
		return false
	}
	http.Redirect(w, r, pageURLWithTheme(r.URL.Path, q, want), http.StatusFound)
	return true
}

// pageURLWithTheme is path with q, where theme is name.
// The default theme drops the theme query. Other keys stay.
func pageURLWithTheme(path string, q url.Values, name string) string {
	next := cloneQuery(q)
	if name == theme.DefaultName {
		next.Del(QueryTheme)
	} else {
		next.Set(QueryTheme, name)
	}
	if len(next) == 0 {
		return path
	}
	return path + "?" + next.Encode()
}

// chatHello is the first event a new chat socket gets: the saved theme.
// ok is false when the page does not follow it.
func (s *Server) chatHello(q url.Values) func() (ChatEvent, bool) {
	return func() (ChatEvent, bool) {
		name, ok := s.followTheme(q)
		if !ok {
			return ChatEvent{}, false
		}
		msg := ChatThemeEvent(name)
		msg.Debug = s.debugOn()
		return msg, true
	}
}

// PublishChatTheme tells every chat client the saved theme is name.
// Pages with autoupdate on move to it; the others ignore it.
func (s *Server) PublishChatTheme(name string) {
	s.PublishChat(ChatThemeEvent(name))
}
