package config

import (
	"os"
	"path/filepath"
	"runtime"
	"testing"
)

func TestUserDirs(t *testing.T) {
	base, err := os.UserConfigDir()
	if err != nil {
		t.Skip("no user config dir:", err)
	}
	app := filepath.Join(base, AppDirName)
	cases := []struct {
		name string
		fn   func() (string, error)
		want string
	}{
		{"AppDir", AppDir, app},
		{"DefaultPath", DefaultPath, filepath.Join(app, FileName)},
		{"ThemesDir", ThemesDir, filepath.Join(app, "themes")},
		{"FontsDir", FontsDir, filepath.Join(app, "fonts")},
	}
	for _, c := range cases {
		got, err := c.fn()
		if err != nil {
			t.Fatalf("%s: %v", c.name, err)
		}
		if got != c.want {
			t.Fatalf("%s = %q, want %q", c.name, got, c.want)
		}
	}
}

func TestUserDirs_noConfigDir(t *testing.T) {
	if runtime.GOOS == "windows" || runtime.GOOS == "plan9" {
		t.Skip("config dir comes from other variables")
	}
	t.Setenv("HOME", "")
	t.Setenv("XDG_CONFIG_HOME", "")
	for name, fn := range map[string]func() (string, error){
		"AppDir": AppDir, "ThemesDir": ThemesDir, "FontsDir": FontsDir,
	} {
		if _, err := fn(); err == nil {
			t.Fatalf("%s: want error without HOME", name)
		}
	}
}
