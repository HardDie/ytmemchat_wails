package obs

import (
	"strings"
	"testing"

	"github.com/HardDie/ytmemchat_wails/internal/theme"
)

// TestChatHTMLThemeDefaults checks that chat.html declares every theme
// variable with the value of theme.Default, so no theme means the default.
func TestChatHTMLThemeDefaults(t *testing.T) {
	html := string(chatHTML)
	css := string(theme.Default().CSS(nil))
	// Not read by a CSS rule; the page script uses them later.
	scriptOnly := map[string]bool{
		"--chat-colors-usernames":       true,
		"--chat-effects-expire-seconds": true,
	}
	n := 0
	for _, line := range strings.Split(css, "\n") {
		line = strings.TrimSpace(line)
		if !strings.HasPrefix(line, "--chat-") {
			continue
		}
		n++
		if !strings.Contains(html, line) {
			t.Errorf("chat.html missing %q", line)
		}
		name, _, _ := strings.Cut(line, ":")
		if !scriptOnly[name] && !strings.Contains(html, "var("+name+")") {
			t.Errorf("chat.html does not use %s", name)
		}
	}
	if n == 0 {
		t.Fatal("no variables in theme CSS")
	}
}
