package traffic

import (
	"crypto/subtle"
	"io"
	"net"
	"os"
	"strings"

	"github.com/Autumn-27/artex/egress"
)

// LamplighterSOCKS5PasswordEnv holds the password a client off this machine
// must give. ARTEX accepted any username and password from any address, so
// binding the listener to a non-loopback address (ARTEX_SOCKS5_ADDR) made an
// open proxy. Loopback clients are unchanged: the agents' tools connect from
// there and carry the pace marker in the username.
const LamplighterSOCKS5PasswordEnv = "LAMPLIGHTER_SOCKS5_PASSWORD"

// lamplighterSOCKS5Remote negotiates with a client that is not on loopback:
// username/password only, and the password must be LAMPLIGHTER_SOCKS5_PASSWORD.
// With that unset, such clients are refused.
func lamplighterSOCKS5Remote(conn net.Conn, hasUserPass bool) (paced bool, ok bool) {
	want := strings.TrimSpace(os.Getenv(LamplighterSOCKS5PasswordEnv))
	if want == "" || !hasUserPass {
		_, _ = conn.Write([]byte{socks5Version, socks5AuthNoAccept})
		return false, false
	}
	if _, err := conn.Write([]byte{socks5Version, socks5AuthUserPass}); err != nil {
		return false, false
	}
	var head [2]byte
	if _, err := io.ReadFull(conn, head[:]); err != nil || head[0] != socks5UserPassVer {
		_, _ = conn.Write([]byte{socks5UserPassVer, 0x01})
		return false, false
	}
	uname := make([]byte, int(head[1]))
	if _, err := io.ReadFull(conn, uname); err != nil {
		return false, false
	}
	var plen [1]byte
	if _, err := io.ReadFull(conn, plen[:]); err != nil {
		return false, false
	}
	pass := make([]byte, int(plen[0]))
	if _, err := io.ReadFull(conn, pass); err != nil {
		return false, false
	}
	if subtle.ConstantTimeCompare(pass, []byte(want)) != 1 {
		_, _ = conn.Write([]byte{socks5UserPassVer, 0x01})
		return false, false
	}
	if _, err := conn.Write([]byte{socks5UserPassVer, 0x00}); err != nil {
		return false, false
	}
	return string(uname) == egress.PaceUser, true
}
