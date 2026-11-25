package traffic

import (
	"net"
	"testing"
)

// lamplighterHandshake runs the remote negotiation on one end of a pipe and a
// client on the other, and reports the server's answer.
func lamplighterHandshake(t *testing.T, hasUserPass bool, password string) (methodByte, statusByte byte, ok bool) {
	t.Helper()
	server, client := net.Pipe()
	defer client.Close()
	done := make(chan bool, 1)
	go func() {
		_, ok := lamplighterSOCKS5Remote(server, hasUserPass)
		server.Close()
		done <- ok
	}()
	reply := make([]byte, 2)
	if _, err := client.Read(reply); err != nil {
		t.Fatal(err)
	}
	methodByte = reply[1]
	if methodByte == socks5AuthUserPass {
		msg := []byte{socks5UserPassVer, 4}
		msg = append(msg, "user"...)
		msg = append(msg, byte(len(password)))
		msg = append(msg, password...)
		if _, err := client.Write(msg); err != nil {
			t.Fatal(err)
		}
		if _, err := client.Read(reply); err != nil {
			t.Fatal(err)
		}
		statusByte = reply[1]
	}
	return methodByte, statusByte, <-done
}

func TestLamplighterSOCKS5Remote(t *testing.T) {
	t.Setenv(LamplighterSOCKS5PasswordEnv, "")
	if m, _, ok := lamplighterHandshake(t, true, "anything"); ok || m != socks5AuthNoAccept {
		t.Errorf("no password set: method %#x ok %v, want refused", m, ok)
	}
	t.Setenv(LamplighterSOCKS5PasswordEnv, "s3cret")
	if m, _, ok := lamplighterHandshake(t, false, ""); ok || m != socks5AuthNoAccept {
		t.Errorf("no-auth client: method %#x ok %v, want refused", m, ok)
	}
	if _, st, ok := lamplighterHandshake(t, true, "wrong"); ok || st != 0x01 {
		t.Errorf("wrong password: status %#x ok %v, want refused", st, ok)
	}
	if _, st, ok := lamplighterHandshake(t, true, "s3cret"); !ok || st != 0x00 {
		t.Errorf("right password: status %#x ok %v, want accepted", st, ok)
	}
}
