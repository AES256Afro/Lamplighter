package notify

import (
	"strings"
	"testing"
)

func TestLamplighterTruncateKeepsLinksClosed(t *testing.T) {
	msg := `<b>Finding</b> one <a href="https://console.example/f/1">open the finding in the console</a> end`
	for max := 1; max <= len([]rune(msg)); max++ {
		got := TruncateHTML(msg, max)
		if strings.Count(got, "<a ") != strings.Count(got, "</a>") {
			t.Fatalf("max %d: an unclosed link: %q", max, got)
		}
	}
	if got := TruncateHTML(msg, len(msg)); got != msg {
		t.Errorf("a message that fits was changed: %q", got)
	}
}
