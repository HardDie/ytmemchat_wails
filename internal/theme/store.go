package theme

import (
	"errors"
	"fmt"
	"io/fs"
	"path"
	"regexp"
	"sort"
	"strings"
)

// ErrInvalidName is wrapped when a theme name, family, or file name fails
// [ValidName] or has a disallowed extension.
var ErrInvalidName = errors.New("theme: invalid name")

// ErrNotFound is wrapped when no source has the theme or font file.
var ErrNotFound = errors.New("theme: not found")

var nameRe = regexp.MustCompile(`^[a-z0-9][a-z0-9._-]{0,63}$`)

// ValidName reports whether name is a safe theme name, family slug, or
// file name: ^[a-z0-9][a-z0-9._-]{0,63}$ and no "..".
func ValidName(name string) bool {
	return nameRe.MatchString(name) && !strings.Contains(name, "..")
}

// Slug turns a font family name into its folder name: lower case, spaces
// to "-". "Open Sans" becomes "open-sans".
func Slug(family string) string {
	return strings.ReplaceAll(strings.ToLower(strings.TrimSpace(family)), " ", "-")
}

// FontCSS is the file name of the @font-face sheet in a font folder.
const FontCSS = "font.css"

// fontExt lists the font file extensions [Store.FontFile] serves.
var fontExt = map[string]bool{".woff2": true, ".woff": true, ".ttf": true, ".otf": true}

// Store reads themes and fonts from an ordered list of sources.
// It holds no cache, so edited files show on the next call.
type Store struct {
	sources []fs.FS
}

// NewStore returns a store over sources. The first source that has a file
// wins, so pass the user folder before the built-in set. Nil sources are
// skipped.
func NewStore(sources ...fs.FS) *Store {
	s := &Store{}
	for _, src := range sources {
		if src != nil {
			s.sources = append(s.sources, src)
		}
	}
	return s
}

// read returns the file at p from the first source that has it.
func (s *Store) read(p string) ([]byte, error) {
	for _, src := range s.sources {
		b, err := fs.ReadFile(src, p)
		if err == nil {
			return b, nil
		}
		if !errors.Is(err, fs.ErrNotExist) {
			return nil, err
		}
	}
	return nil, fmt.Errorf("%w: %s", ErrNotFound, p)
}

// Theme loads themes/<name>.json from the first source that has it and
// parses it with [Parse]. A broken file in an earlier source is an error;
// it does not fall through to a later one.
func (s *Store) Theme(name string) (*Theme, error) {
	if !ValidName(name) {
		return nil, fmt.Errorf("%w: %q", ErrInvalidName, name)
	}
	b, err := s.read("themes/" + name + ".json")
	if err != nil {
		return nil, err
	}
	return Parse(name, b)
}

// Names lists theme names from every source: merged, sorted, no
// duplicates. Files that are not valid "<name>.json" are skipped, and so
// is a source without a themes folder.
func (s *Store) Names() []string {
	seen := map[string]bool{}
	var out []string
	for _, src := range s.sources {
		entries, err := fs.ReadDir(src, "themes")
		if err != nil {
			continue
		}
		for _, e := range entries {
			name, ok := strings.CutSuffix(e.Name(), ".json")
			if !ok || e.IsDir() || !ValidName(name) || seen[name] {
				continue
			}
			seen[name] = true
			out = append(out, name)
		}
	}
	sort.Strings(out)
	return out
}

// FontFile returns fonts/<family>/<file> from the first source that has
// it. family is a slug (see [Slug]). file must be [FontCSS] or end in
// .woff2, .woff, .ttf, or .otf.
func (s *Store) FontFile(family, file string) ([]byte, error) {
	if !ValidName(family) || !ValidName(file) {
		return nil, fmt.Errorf("%w: %q/%q", ErrInvalidName, family, file)
	}
	if file != FontCSS && !fontExt[path.Ext(file)] {
		return nil, fmt.Errorf("%w: %q", ErrInvalidName, file)
	}
	return s.read("fonts/" + family + "/" + file)
}

// HasFont reports whether some source has fonts/<Slug(family)>/font.css.
func (s *Store) HasFont(family string) bool {
	slug := Slug(family)
	if !ValidName(slug) {
		return false
	}
	for _, src := range s.sources {
		if _, err := fs.Stat(src, "fonts/"+slug+"/"+FontCSS); err == nil {
			return true
		}
	}
	return false
}

// FontURL returns a resolver for [Theme.CSS]. It maps a family to
// prefix + "/" + slug + "/font.css" when [Store.HasFont] is true, else "".
// prefix is the HTTP path of the fonts route, for example "/obs/fonts".
func (s *Store) FontURL(prefix string) func(family string) string {
	prefix = strings.TrimRight(prefix, "/")
	return func(family string) string {
		if !s.HasFont(family) {
			return ""
		}
		return prefix + "/" + Slug(family) + "/" + FontCSS
	}
}
