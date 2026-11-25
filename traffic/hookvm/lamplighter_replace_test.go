package hookvm

import (
	"context"
	"errors"
	"testing"
	"time"
)

// Audit D-5: a replacement whose result cannot fit the budget is stopped
// before it is built.
func TestLamplighterReplaceStoppedBeforeBuilding(t *testing.T) {
	for name, body := range map[string]string{
		"strings": `s := strings.Repeat("a", 200000)
	_ = strings.ReplaceAll(s, "a", strings.Repeat("b", 20000))`,
		"bytes": `s := []byte(strings.Repeat("a", 200000))
	_ = bytes.ReplaceAll(s, []byte("a"), []byte(strings.Repeat("b", 20000)))`,
		"regexp": `s := strings.Repeat("a", 200000)
	_ = regexp.ReplaceAllString("a", s, strings.Repeat("b", 20000))`,
	} {
		src := `package hook
import (
	"bytes"
	"regexp"
	"strings"
)
func OnRequest(req *Request) error {
	` + body + `
	_ = bytes.Equal
	_ = regexp.MatchString
	return nil
}`
		prog, err := Compile("request", src)
		if err != nil {
			t.Fatalf("%s: %v", name, err)
		}
		start := time.Now()
		err = prog.RunRequest(context.Background(), &Request{}, RunOptions{MaxMemory: 4 << 20})
		if !errors.Is(err, ErrMemoryLimit) {
			t.Errorf("%s: err = %v, want ErrMemoryLimit", name, err)
		}
		if time.Since(start) > 5*time.Second {
			t.Errorf("%s: took %s; the result was built before the check", name, time.Since(start))
		}
	}
}

// A replacement that fits still runs.
func TestLamplighterReplaceWithinBudget(t *testing.T) {
	src := `package hook
import "strings"
func OnRequest(req *Request) error {
	req.Body = []byte(strings.ReplaceAll(string(req.Body), "secret", "[redacted]"))
	return nil
}`
	prog, err := Compile("request", src)
	if err != nil {
		t.Fatal(err)
	}
	req := &Request{Body: []byte("token=secret&x=secret")}
	if err := prog.RunRequest(context.Background(), req, RunOptions{MaxMemory: 4 << 20}); err != nil {
		t.Fatal(err)
	}
	if string(req.Body) != "token=[redacted]&x=[redacted]" {
		t.Errorf("body = %q", req.Body)
	}
}
