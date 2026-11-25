package notify

import (
	"errors"
	"net"
	"strings"
)

// lamplighterPlaintextAllowed decides whether a message may go out on an SMTP
// session the server did not offer to encrypt. ARTEX sent it anyway when no
// account was set, so anyone on the path could strip STARTTLS and read the
// finding summaries. Now that needs the channel's "allow_plaintext" switch, or
// a relay on this machine.
func lamplighterPlaintextAllowed(cfg map[string]any, host string) error {
	if cfgBool(cfg, "allow_plaintext") {
		return nil
	}
	h := strings.TrimSuffix(strings.ToLower(host), ".")
	if h == "localhost" {
		return nil
	}
	if ip := net.ParseIP(h); ip != nil && ip.IsLoopback() {
		return nil
	}
	return errors.New("the SMTP server does not offer STARTTLS, so the message would go out unencrypted. Use port 465 with Implicit TLS, a server that offers STARTTLS, or turn on \"Allow unencrypted\" for this channel")
}
