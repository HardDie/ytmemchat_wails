package configuration

import (
	"errors"
	"path/filepath"
	"reflect"
	"testing"

	"github.com/HardDie/ytmemchat_wails/internal/config"
)

func TestGetChatThemes(t *testing.T) {
	want := []ChatTheme{{Name: "default", Builtin: true}, {Name: "mine", User: true}}
	c := New(&configStub{themes: want})
	if got := c.GetChatThemes(); !reflect.DeepEqual(got, want) {
		t.Fatalf("got %+v", got)
	}
}

func TestOpenThemesFolder(t *testing.T) {
	c := New(&configStub{themesDir: t.TempDir()})
	if err := c.OpenThemesFolder(); err != nil {
		t.Fatal(err)
	}
	boom := errors.New("boom")
	c = New(&configStub{themesErr: boom})
	if err := c.OpenThemesFolder(); !errors.Is(err, boom) {
		t.Fatalf("err %v", err)
	}
}

func themeStub(t *testing.T, stored, effective string) *configStub {
	t.Helper()
	st := &configStub{store: config.NewStore(filepath.Join(t.TempDir(), config.FileName)), chatTheme: effective}
	st.settings = config.Defaults()
	st.settings.Chat.Theme = stored
	return st
}

func TestGetSettings_chatTheme(t *testing.T) {
	c := New(themeStub(t, "gone", "default"))
	if got := c.GetSettings().ChatTheme; got != "default" {
		t.Fatalf("got %q", got)
	}
}

func TestSaveSettings_chatTheme(t *testing.T) {
	cases := []struct {
		name, stored, effective, form, want string
	}{
		{"changed", "default", "default", "mine", "mine"},
		{"unchanged keeps stored", "gone", "default", "default", "gone"},
		{"empty keeps stored", "mine", "mine", "", "mine"},
		{"trimmed", "default", "default", "  mine ", "mine"},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			st := themeStub(t, tc.stored, tc.effective)
			c := New(st)
			f := c.GetSettings()
			f.ChatTheme = tc.form
			if err := c.SaveSettings(f); err != nil {
				t.Fatal(err)
			}
			if got := st.settings.Chat.Theme; got != tc.want {
				t.Fatalf("stored %q, want %q", got, tc.want)
			}
		})
	}
}
