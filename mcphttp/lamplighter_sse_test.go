package mcphttp

import (
	"bufio"
	"strings"
	"testing"
)

func TestLamplighterReadSSELine(t *testing.T) {
	r := bufio.NewReaderSize(strings.NewReader("data: one\nevent: x\n"), 16)
	if line, err := lamplighterReadSSELine(r); err != nil || line != "data: one\n" {
		t.Fatalf("first line: %q, %v", line, err)
	}
	if line, err := lamplighterReadSSELine(r); err != nil || line != "event: x\n" {
		t.Fatalf("second line: %q, %v", line, err)
	}
	long := bufio.NewReader(strings.NewReader("data: " + strings.Repeat("a", mcpMaxRPCBytes) + "\n"))
	if _, err := lamplighterReadSSELine(long); err == nil || !strings.Contains(err.Error(), "over") {
		t.Fatalf("an over-long line: %v, want refused", err)
	}
}
