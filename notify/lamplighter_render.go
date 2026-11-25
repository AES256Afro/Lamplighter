package notify

import "strings"

// lamplighterDropOpenLink cuts a truncated HTML message back to before a link
// whose closing tag was cut off. Telegram refuses a message with an unclosed
// <a> (HTTP 400), which counts as permanent, so the whole digest was marked
// failed (audit F-11). The link's text is lost; the rest of the message goes.
func lamplighterDropOpenLink(s string) string {
	open := strings.LastIndex(s, "<a ")
	if open < 0 || strings.Contains(s[open:], "</a>") {
		return s
	}
	return s[:open]
}
