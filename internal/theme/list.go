package theme

import (
	"io/fs"
	"sort"
)

// Entry is one theme name with the sources that have it.
type Entry struct {
	// Name is the theme file name without ".json".
	Name string
	// Builtin is true when the built-in source has the theme.
	Builtin bool
	// User is true when the user source has the theme. With Builtin also
	// true, the user file overrides the built-in one.
	User bool
}

// List returns the themes in user and builtin, each name once, sorted
// with [DefaultName] first. Names follow [Store.Names], so skipped files
// are not listed. A nil source has no themes.
func List(user, builtin fs.FS) []Entry {
	byName := map[string]*Entry{}
	var out []*Entry
	add := func(src fs.FS, mark func(*Entry)) {
		if src == nil {
			return
		}
		for _, n := range NewStore(src).Names() {
			e := byName[n]
			if e == nil {
				e = &Entry{Name: n}
				byName[n] = e
				out = append(out, e)
			}
			mark(e)
		}
	}
	add(user, func(e *Entry) { e.User = true })
	add(builtin, func(e *Entry) { e.Builtin = true })
	sort.Slice(out, func(i, j int) bool {
		a, b := out[i].Name, out[j].Name
		if (a == DefaultName) != (b == DefaultName) {
			return a == DefaultName
		}
		return a < b
	})
	res := make([]Entry, len(out))
	for i, e := range out {
		res[i] = *e
	}
	return res
}
