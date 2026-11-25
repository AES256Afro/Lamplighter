package mcphttp

import (
	"bufio"
	"errors"
	"fmt"
)

// Lamplighter: a bounded legacy SSE transport (audit C-8, C-11).

var errLamplighterStreamClosed = errors.New("mcp sse stream closed")

// lamplighterReadSSELine reads one line of the legacy SSE stream, refusing a
// line longer than mcpMaxRPCBytes. ARTEX read lines with ReadString, which
// grows without limit, so a hostile MCP server could take the server's memory;
// the Streamable HTTP transport already had this cap.
func lamplighterReadSSELine(r *bufio.Reader) (string, error) {
	var buf []byte
	for {
		chunk, err := r.ReadSlice('\n')
		buf = append(buf, chunk...)
		if len(buf) > mcpMaxRPCBytes {
			return "", fmt.Errorf("mcp sse line over %d bytes", mcpMaxRPCBytes)
		}
		if errors.Is(err, bufio.ErrBufferFull) {
			continue
		}
		return string(buf), err
	}
}
