package config

import (
	"os"
	"path/filepath"
)

// ThemesDirName is the user theme folder inside [AppDirName].
const ThemesDirName = "themes"

// FontsDirName is the user font folder inside [AppDirName].
const FontsDirName = "fonts"

// DefaultPath is os.UserConfigDir()/ytmemchat/config.json.
func DefaultPath() (string, error) {
	dir, err := AppDir()
	if err != nil {
		return "", err
	}
	return filepath.Join(dir, FileName), nil
}

// AppDir is os.UserConfigDir()/ytmemchat. It holds config.json and the
// user themes/ and fonts/ folders.
func AppDir() (string, error) {
	base, err := os.UserConfigDir()
	if err != nil {
		return "", err
	}
	return filepath.Join(base, AppDirName), nil
}

// ThemesDir is os.UserConfigDir()/ytmemchat/themes. It holds user chat
// themes as <name>.json.
func ThemesDir() (string, error) {
	dir, err := AppDir()
	if err != nil {
		return "", err
	}
	return filepath.Join(dir, ThemesDirName), nil
}

// FontsDir is os.UserConfigDir()/ytmemchat/fonts. It holds one folder per
// user font family: fonts/<family-slug>/.
func FontsDir() (string, error) {
	dir, err := AppDir()
	if err != nil {
		return "", err
	}
	return filepath.Join(dir, FontsDirName), nil
}

// DirPath is the directory that contains config.json for path p.
func DirPath(configFile string) string {
	return filepath.Dir(configFile)
}
