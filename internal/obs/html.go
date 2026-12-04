package obs

import (
	"bytes"
	_ "embed"
	"net/http"
)

var (
	//go:embed index.html
	indexHTML []byte
	//go:embed chat.html
	chatHTML []byte
	//go:embed overlay.html
	overlayHTML []byte
	//go:embed script.js
	scriptJS []byte
	//go:embed favicon.png
	faviconPNG []byte
)

func writeHTML(w http.ResponseWriter, body []byte) {
	w.Header().Set("Content-Type", "text/html; charset=utf-8")
	_, _ = w.Write(body)
}

func (s *Server) serveIndex(w http.ResponseWriter, _ *http.Request) {
	writeHTML(w, indexHTML)
}

func (s *Server) serveChatHTML(w http.ResponseWriter, r *http.Request) {
	if s.redirectIfStaleVersion(w, r) || s.redirectIfOtherTheme(w, r) {
		return
	}
	ver := s.appVersion()
	link := s.themeLink(s.chatThemeName(r.URL.Query().Get(QueryTheme)), ver)
	body := bytes.ReplaceAll(chatHTML, []byte(themeCSSToken), []byte(link))
	writeHTML(w, versionedHTML(body, ver))
}

func (s *Server) serveOverlayHTML(w http.ResponseWriter, r *http.Request) {
	s.serveVersionedPage(w, r, overlayHTML)
}

func (s *Server) serveScript(w http.ResponseWriter, _ *http.Request) {
	w.Header().Set("Content-Type", "text/javascript; charset=utf-8")
	_, _ = w.Write(scriptJS)
}

func (s *Server) serveFavicon(w http.ResponseWriter, _ *http.Request) {
	w.Header().Set("Content-Type", "image/png")
	_, _ = w.Write(faviconPNG)
}
