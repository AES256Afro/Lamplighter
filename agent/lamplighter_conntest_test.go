package agent

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
	"slices"
	"strings"
	"sync"
	"testing"

	"github.com/Autumn-27/norma/agentcore"
	acperm "github.com/Autumn-27/norma/permission"
	actool "github.com/Autumn-27/norma/tool"
)

// fakeReasoner is an OpenAI-compatible server that answers like LM Studio
// serving qwen3.5-4b-uncensored-hauhaucs-aggressive (captured 2026-11-23): it
// streams reasoning_content first, then, if the request offers any tool, calls
// one (finish_reason "tool_calls"); if it offers none, it answers "OK"
// (finish_reason "stop"). The live model did the first in 4 of 8 connection
// tests, always after reasoning that it should output OK.
type fakeReasoner struct {
	mu    sync.Mutex
	tools [][]string // tool names offered by each request, in order
}

func (f *fakeReasoner) offered() [][]string {
	f.mu.Lock()
	defer f.mu.Unlock()
	return slices.Clone(f.tools)
}

func (f *fakeReasoner) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	if r.URL.Path != "/v1/chat/completions" {
		http.NotFound(w, r)
		return
	}
	var req struct {
		Stream bool `json:"stream"`
		Tools  []struct {
			Function struct {
				Name string `json:"name"`
			} `json:"function"`
		} `json:"tools"`
	}
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		http.Error(w, err.Error(), 400)
		return
	}
	names := []string{}
	for _, t := range req.Tools {
		names = append(names, t.Function.Name)
	}
	f.mu.Lock()
	f.tools = append(f.tools, names)
	f.mu.Unlock()

	reasoning := []string{"The", " user", " said", " \"ping\".", " I", " should", " output", " just", " OK", "."}
	call := ""
	if slices.Contains(names, "TaskOutput") {
		call = "TaskOutput"
	} else if len(names) > 0 {
		call = names[0]
	}
	const args = `{"task_id":"task_1"}`

	if !req.Stream {
		msg := map[string]any{"role": "assistant", "reasoning_content": strings.Join(reasoning, "")}
		finish := "stop"
		if call != "" {
			msg["content"] = ""
			msg["tool_calls"] = []map[string]any{{"id": "call_1", "type": "function", "function": map[string]any{"name": call, "arguments": args}}}
			finish = "tool_calls"
		} else {
			msg["content"] = "OK"
		}
		w.Header().Set("Content-Type", "application/json")
		json.NewEncoder(w).Encode(map[string]any{
			"id": "chatcmpl-fake", "object": "chat.completion", "model": "fake-reasoner",
			"choices": []map[string]any{{"index": 0, "message": msg, "finish_reason": finish}},
			"usage":   map[string]any{"prompt_tokens": 825, "completion_tokens": 41},
		})
		return
	}

	w.Header().Set("Content-Type", "text/event-stream")
	frame := func(delta map[string]any, finish any) {
		b, _ := json.Marshal(map[string]any{
			"id": "chatcmpl-fake", "object": "chat.completion.chunk", "model": "fake-reasoner",
			"choices": []map[string]any{{"index": 0, "delta": delta, "logprobs": nil, "finish_reason": finish}},
		})
		fmt.Fprintf(w, "data: %s\n\n", b)
		w.(http.Flusher).Flush()
	}
	for i, chunk := range reasoning {
		d := map[string]any{"reasoning_content": chunk}
		if i == 0 {
			d["role"] = "assistant"
		}
		frame(d, nil)
	}
	finish := "stop"
	if call != "" {
		frame(map[string]any{"tool_calls": []map[string]any{{"index": 0, "id": "call_1", "type": "function", "function": map[string]any{"name": call, "arguments": ""}}}}, nil)
		frame(map[string]any{"tool_calls": []map[string]any{{"index": 0, "type": "function", "function": map[string]any{"arguments": args}}}}, nil)
		finish = "tool_calls"
	} else {
		frame(map[string]any{"content": "OK"}, nil)
	}
	frame(map[string]any{}, finish)
	fmt.Fprint(w, `data: {"id":"chatcmpl-fake","object":"chat.completion.chunk","model":"fake-reasoner","choices":[],"usage":{"prompt_tokens":825,"completion_tokens":41}}`+"\n\n")
	fmt.Fprint(w, "data: [DONE]\n\n")
	w.(http.Flusher).Flush()
}

// The fake server reproduces the failure: norma adds its four background-task
// tools to a session whose Tools list is empty unless DisableBackgroundTasks is
// set, the reasoning model calls one, and with MaxTurns 1 the run ends after
// that tool turn with no text. This pins norma's behaviour; if a norma upgrade
// stops adding the tools, this test says so.
func TestLamplighterConnTestOfferedToolEndsRunWithoutText(t *testing.T) {
	if actool.BackgroundTasksDisabled() {
		t.Skip("AGENT_CORE_DISABLE_BACKGROUND_TASKS is set: norma adds no tools")
	}
	fake := &fakeReasoner{}
	srv := httptest.NewServer(fake)
	defer srv.Close()
	prov, err := Config{Format: FormatOllama, BaseURL: srv.URL + "/v1", Model: "fake-reasoner"}.NewProvider()
	if err != nil {
		t.Fatal(err)
	}
	reply, err := agentcore.Run(context.Background(), agentcore.Options{
		Provider:       prov,
		SystemPrompt:   []string{"You are a connection test. Just output the two characters OK."},
		Tools:          []actool.CoreTool{},
		PermissionMode: acperm.ModeBypass,
		MaxTurns:       1,
		MaxTokens:      8192,
	}, "ping")
	if err != nil {
		t.Fatalf("Run: %v", err)
	}
	if reply != "" {
		t.Fatalf("reply = %q, want empty: the model called a tool instead of answering", reply)
	}
	got := fake.offered()
	want := []string{"TaskOutput", "TaskStop", "TaskList", "Monitor"}
	if len(got) != 1 || !slices.Equal(got[0], want) {
		t.Fatalf("tools offered = %v, want one request offering %v", got, want)
	}
}

// TestConnection must offer the model no tools, so a reasoning model that
// streams reasoning_content before its answer passes, streaming or not.
func TestLamplighterConnTestReasoningModel(t *testing.T) {
	for _, stream := range []bool{true, false} {
		t.Run(fmt.Sprintf("stream=%v", stream), func(t *testing.T) {
			fake := &fakeReasoner{}
			srv := httptest.NewServer(fake)
			defer srv.Close()
			_, reply, err := TestConnection(context.Background(), Config{
				Format: FormatOllama, BaseURL: srv.URL + "/v1", Model: "fake-reasoner", Stream: stream,
			})
			if err != nil {
				t.Fatalf("TestConnection: %v (tools offered: %v)", err, fake.offered())
			}
			if reply != "OK" {
				t.Fatalf("reply = %q, want OK", reply)
			}
			got := fake.offered()
			if len(got) != 1 || len(got[0]) != 0 {
				t.Fatalf("tools offered = %v, want one request offering none", got)
			}
		})
	}
}
