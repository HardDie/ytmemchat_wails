package obs

import (
	"os"
	"strings"
	"testing"

	"github.com/HardDie/ytmemchat_wails/internal/theme"
)

// TestChatHTMLThemeDefaults checks that chat.html declares every theme
// variable with the value of theme.Default, so no theme means the default.
func TestChatHTMLThemeDefaults(t *testing.T) {
	html := string(chatHTML)
	css := string(theme.Default().CSS(nil))
	// Not read by a CSS rule; the page script reads them.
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
		if scriptOnly[name] && !strings.Contains(html, "themeVar('"+name+"')") {
			t.Errorf("chat.html script does not read %s", name)
		}
	}
	if n == 0 {
		t.Fatal("no variables in theme CSS")
	}
}

// enterKeyframes are the effects.enter names listed in internal/theme/doc.go.
var enterKeyframes = []string{"slideDown", "slideUp", "fadeIn"}

// TestChatHTMLEnterKeyframes checks that every documented enter keyframe
// exists in chat.html, including the one the default theme uses.
func TestChatHTMLEnterKeyframes(t *testing.T) {
	html := string(chatHTML)
	doc, err := os.ReadFile("../theme/doc.go")
	if err != nil {
		t.Fatal(err)
	}
	for _, name := range enterKeyframes {
		if !strings.Contains(html, "@keyframes "+name+" {") {
			t.Errorf("chat.html missing @keyframes %s", name)
		}
		if !strings.Contains(string(doc), name) {
			t.Errorf("internal/theme/doc.go does not list %s", name)
		}
	}
	def := strings.Fields(string(theme.Default().Effects.Enter))
	if len(def) == 0 || !strings.Contains(html, "@keyframes "+def[0]+" {") {
		t.Errorf("chat.html missing the default enter keyframe %v", def)
	}
}

// TestChatHTMLThemeScript checks the script hooks for hash colors and
// expire: role classes must still beat the per-row name color, and expire
// timers must skip rows that cap or chat_flush already removed. The
// transparent query must beat the theme page fill both ways.
func TestChatHTMLThemeScript(t *testing.T) {
	html := string(chatHTML)
	for _, want := range []string{
		"color: var(--chat-name-color, var(--chat-colors-usernames-first));",
		".author.owner { color: var(--chat-colors-roles-owner-name); }",
		".author.moderator { color: var(--chat-colors-roles-moderator-name); }",
		"div.style.setProperty('--chat-name-color', color);",
		"function nameHash(name)",
		".message-row.expiring {",
		"scheduleExpire(div);",
		"if (!row.isConnected) return;",
		"if (row.isConnected) row.remove();",
		"body.transparent { background-color: transparent !important; }",
		"body.opaque { background-color: var(--chat-page-background) !important; }",
		"document.body.classList.add('transparent');",
		"document.body.classList.add('opaque');",
	} {
		if !strings.Contains(html, want) {
			t.Errorf("chat.html missing %q", want)
		}
	}
}

// TestChatHTMLThemeFollow checks the chat_theme hooks: autoupdate off and
// the same theme stay; a move keeps other queries and uses redirectPage,
// so the socket close does not flash the disconnected banner.
func TestChatHTMLThemeFollow(t *testing.T) {
	html := string(chatHTML)
	for _, want := range []string{
		"function themeFollowURL(name)",
		"if (autoUpdate === '0' || autoUpdate === 'false') return '';",
		"const current = params.get('theme') || 'default';",
		"params.delete('theme');",
		"params.set('theme', name);",
		"if (msg.type === 'chat_theme') {",
		"if (url) redirectPage(url);",
	} {
		if !strings.Contains(html, want) {
			t.Errorf("chat.html missing %q", want)
		}
	}
	js := string(scriptJS)
	if !strings.Contains(js, "function redirectPage(url)") || !strings.Contains(js, "versionRedirecting = true;") {
		t.Error("script.js must own redirectPage and set versionRedirecting")
	}
	if strings.Count(js, "window.location.replace(") != 1 {
		t.Error("script.js must leave the page only through redirectPage")
	}
}
