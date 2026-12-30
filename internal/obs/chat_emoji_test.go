package obs

import (
	"regexp"
	"strings"
	"testing"
)

// TestChatHTMLYouTubeEmoji checks the YouTube emoji table: every name is
// safe to join into the page regex and listed once, no value is empty or
// plain ASCII, and message text goes through the swap.
func TestChatHTMLYouTubeEmoji(t *testing.T) {
	// Git on Windows may check the page out with CRLF.
	html := strings.ReplaceAll(string(chatHTML), "\r\n", "\n")
	_, rest, ok := strings.Cut(html, "const YOUTUBE_EMOJI = {\n")
	if !ok {
		t.Fatal("chat.html has no YOUTUBE_EMOJI table")
	}
	table, _, _ := strings.Cut(rest, "};")
	rowRe := regexp.MustCompile(`^'(:[a-z]+(?:-[a-z]+)*:)': '([^\x00-\x7f]+)',$`)
	got := map[string]string{}
	for _, line := range strings.Split(strings.TrimSpace(table), "\n") {
		m := rowRe.FindStringSubmatch(strings.TrimSpace(line))
		if m == nil {
			t.Errorf("bad row %q", line)
			continue
		}
		if got[m[1]] != "" {
			t.Errorf("%s is listed twice", m[1])
		}
		got[m[1]] = m[2]
	}
	if len(got) != 99 {
		t.Errorf("got %d emoji, want 99", len(got))
	}
	if got[":face-blue-smiling:"] != "😄" {
		t.Errorf(":face-blue-smiling: = %q", got[":face-blue-smiling:"])
	}
	if _, ok := got[":socialdist:"]; ok {
		t.Error(":socialdist: has no good match and must stay as text")
	}
	if !strings.Contains(html, "textSpan.textContent = replaceYouTubeEmoji(msg.messageText);") {
		t.Error("message text does not go through replaceYouTubeEmoji")
	}
}
