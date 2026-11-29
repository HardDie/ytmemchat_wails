package theme

import (
	"embed"
	"io/fs"
)

// builtinFS holds the themes and fonts shipped in the binary. A font
// folder added under builtin/fonts/ is embedded with no code change.
//
//go:embed builtin
var builtinFS embed.FS

// Builtin returns the embedded source for [NewStore]. It has the source
// layout from the package doc: themes/<name>.json and, once fonts ship,
// fonts/<family-slug>/. It always has themes/default.json.
func Builtin() fs.FS {
	sub, err := fs.Sub(builtinFS, "builtin")
	if err != nil {
		panic(err) // "builtin" is a valid constant path
	}
	return sub
}
