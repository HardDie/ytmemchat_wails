package obs

import (
	"errors"
	"html"
	"net/http"
	"net/url"
	"path"
	"strings"

	"github.com/HardDie/ytmemchat_wails/internal/theme"
)

// themeCSSToken in chat.html is swapped for the theme <link>.
const themeCSSToken = "__THEME_CSS__"

// themeCSSFile is the file name under PathThemes + "<name>/".
const themeCSSFile = "theme.css"

// fontTypes maps a font route file extension to its Content-Type.
var fontTypes = map[string]string{
	".css":   "text/css; charset=utf-8",
	".woff2": "font/woff2",
	".woff":  "font/woff",
	".ttf":   "font/ttf",
	".otf":   "font/otf",
}

// chatThemeName returns the theme the chat page links. Empty, invalid,
// unknown, or broken names give theme.DefaultName.
func (s *Server) chatThemeName(name string) string {
	if name == "" || name == theme.DefaultName {
		return theme.DefaultName
	}
	if !theme.ValidName(name) {
		s.log.Debug("obs chat theme invalid, using default", "theme", name)
		return theme.DefaultName
	}
	if _, err := s.cfg.Themes.Theme(name); err != nil {
		if errors.Is(err, theme.ErrNotFound) {
			s.log.Debug("obs chat theme not found, using default", "theme", name)
		} else {
			s.log.Warn("obs chat theme broken, using default", "theme", name, "err", err)
		}
		return theme.DefaultName
	}
	return name
}

// themeLink is the <link> for chat.html. name must pass theme.ValidName.
func (s *Server) themeLink(name, version string) string {
	href := PathThemes + name + "/" + themeCSSFile + SocketQuery(version)
	return `<link rel="stylesheet" href="` + html.EscapeString(href) + `">`
}

// fontURL resolves a family to its font.css URL with the version query.
func (s *Server) fontURL(version string) func(string) string {
	base := s.cfg.Themes.FontURL(strings.TrimSuffix(PathFonts, "/"))
	return func(family string) string {
		u := base(family)
		if u == "" {
			return ""
		}
		return u + "?" + QueryVersion + "=" + url.QueryEscape(version)
	}
}

// serveThemeCSS renders PathThemes + "{name}/theme.css".
// Invalid or unknown name: 404. Broken theme file: 500, logged.
func (s *Server) serveThemeCSS(w http.ResponseWriter, r *http.Request) {
	name := r.PathValue("name")
	t, err := s.cfg.Themes.Theme(name)
	if err != nil {
		if errors.Is(err, theme.ErrNotFound) || errors.Is(err, theme.ErrInvalidName) {
			http.NotFound(w, r)
			return
		}
		s.log.Warn("obs theme css", "theme", name, "err", err)
		http.Error(w, "broken theme", http.StatusInternalServerError)
		return
	}
	w.Header().Set("Content-Type", "text/css; charset=utf-8")
	w.Header().Set("Cache-Control", "no-store")
	_, _ = w.Write(t.CSS(s.fontURL(s.appVersion())))
}

// serveFontFile serves PathFonts + "{family}/{file}" from the theme store.
// Invalid names, disallowed extensions, and missing files: 404.
func (s *Server) serveFontFile(w http.ResponseWriter, r *http.Request) {
	family, file := r.PathValue("family"), r.PathValue("file")
	ctype, ok := fontTypes[path.Ext(file)]
	if !ok {
		http.NotFound(w, r)
		return
	}
	b, err := s.cfg.Themes.FontFile(family, file)
	if err != nil {
		if !errors.Is(err, theme.ErrNotFound) && !errors.Is(err, theme.ErrInvalidName) {
			s.log.Warn("obs font file", "family", family, "file", file, "err", err)
		}
		http.NotFound(w, r)
		return
	}
	w.Header().Set("Content-Type", ctype)
	w.Header().Set("Cache-Control", "no-store")
	_, _ = w.Write(b)
}
