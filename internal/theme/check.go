package theme

import (
	"io/fs"
	"path"
	"strings"
)

// Problem is a user file or folder that the store never serves because
// its name fails [ValidName].
type Problem struct {
	// Path is the slash path inside the source, e.g. "fonts/manrope/Manrope-500.woff2".
	Path string
	// Fix tells the user what to rename, e.g. "rename the file to
	// manrope-500.woff2 and update font.css".
	Fix string
}

// CheckNames scans themes/ and fonts/ in fsys and returns names the store
// skips: a theme file such as "My.json", a family folder such as "Manrope",
// or a font file such as "Manrope-500-latin.woff2". Only .json theme files,
// font.css, and font files are checked; other files are ignored. A missing
// folder is not a problem. Inside a rejected family folder only the folder
// is reported.
func CheckNames(fsys fs.FS) []Problem {
	var out []Problem
	if entries, err := fs.ReadDir(fsys, "themes"); err == nil {
		for _, e := range entries {
			name := e.Name()
			if e.IsDir() || !strings.EqualFold(path.Ext(name), ".json") {
				continue
			}
			base := strings.TrimSuffix(name, path.Ext(name))
			if path.Ext(name) == ".json" && ValidName(base) {
				continue
			}
			out = append(out, Problem{
				Path: "themes/" + name,
				Fix:  "rename the file in lower case" + suggest(name),
			})
		}
	}
	families, err := fs.ReadDir(fsys, "fonts")
	if err != nil {
		return out
	}
	for _, fam := range families {
		if !fam.IsDir() {
			continue
		}
		dir := "fonts/" + fam.Name()
		if !ValidName(fam.Name()) {
			out = append(out, Problem{
				Path: dir,
				Fix:  "rename the folder in lower case" + suggest(fam.Name()),
			})
			continue
		}
		files, err := fs.ReadDir(fsys, dir)
		if err != nil {
			continue
		}
		for _, f := range files {
			name := f.Name()
			lower := strings.ToLower(name)
			if f.IsDir() || (lower != FontCSS && !fontExt[path.Ext(lower)]) {
				continue
			}
			if ValidName(name) && (name == FontCSS || fontExt[path.Ext(name)]) {
				continue
			}
			fix := "rename the file in lower case" + suggest(name)
			if lower != FontCSS {
				fix += " and update font.css"
			}
			out = append(out, Problem{Path: dir + "/" + name, Fix: fix})
		}
	}
	return out
}

// suggest returns " to <slug>" when the slug of name is a valid name.
func suggest(name string) string {
	if s := Slug(name); ValidName(s) {
		return " to " + s
	}
	return " using only a-z, 0-9, '.', '_', '-'"
}
