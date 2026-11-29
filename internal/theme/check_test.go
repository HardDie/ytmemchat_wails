package theme

import (
	"reflect"
	"testing"
	"testing/fstest"
)

func TestCheckNames(t *testing.T) {
	fsys := fstest.MapFS{
		"themes/ok.json":                        {Data: []byte("{}")},
		"themes/My.json":                        {Data: []byte("{}")},
		"themes/loud.JSON":                      {Data: []byte("{}")},
		"themes/notes.txt":                      {Data: []byte("x")},
		"fonts/manrope/font.css":                {Data: []byte("")},
		"fonts/manrope/manrope-500.woff2":       {Data: []byte("")},
		"fonts/manrope/Manrope-500-latin.woff2": {Data: []byte("")},
		"fonts/manrope/README.md":               {Data: []byte("")},
		"fonts/Open Sans/font.css":              {Data: []byte("")},
		"fonts/Open Sans/Bad.woff2":             {Data: []byte("")},
		"fonts/inter/Font.CSS":                  {Data: []byte("")},
		"fonts/inter/inter.WOFF2":               {Data: []byte("")},
	}
	got := CheckNames(fsys)
	want := []Problem{
		{"themes/My.json", "rename the file in lower case to my.json"},
		{"themes/loud.JSON", "rename the file in lower case to loud.json"},
		{"fonts/Open Sans", "rename the folder in lower case to open-sans"},
		{"fonts/inter/Font.CSS", "rename the file in lower case to font.css"},
		{"fonts/inter/inter.WOFF2", "rename the file in lower case to inter.woff2 and update font.css"},
		{"fonts/manrope/Manrope-500-latin.woff2", "rename the file in lower case to manrope-500-latin.woff2 and update font.css"},
	}
	if !reflect.DeepEqual(got, want) {
		t.Fatalf("got  %#v\nwant %#v", got, want)
	}
}

func TestCheckNames_clean(t *testing.T) {
	if p := CheckNames(fstest.MapFS{}); len(p) != 0 {
		t.Fatalf("empty fs: %v", p)
	}
	if p := CheckNames(Builtin()); len(p) != 0 {
		t.Fatalf("builtin: %v", p)
	}
}
