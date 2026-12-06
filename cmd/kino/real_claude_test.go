package main

import (
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/http/httptest"
	"os"
	"strings"
	"sync"
	"testing"
)

// fakeAnthropic stands in for Anthropic's Messages API and drives the real claude binary through a script of
// tool calls, so the test sees what Claude Code itself lets through.
type fakeAnthropic struct {
	mu      sync.Mutex
	script  []map[string]any
	step    int
	auth    map[string]bool
	results map[string]map[string]any
}

func (f *fakeAnthropic) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	var req struct {
		Model    string                  `json:"model"`
		Tools    []struct{ Name string } `json:"tools"`
		Messages []struct {
			Content json.RawMessage `json:"content"`
		} `json:"messages"`
	}
	body, _ := io.ReadAll(r.Body)
	_ = json.Unmarshal(body, &req)

	f.mu.Lock()
	f.auth[r.Header.Get("Authorization")] = true
	for _, m := range req.Messages {
		var blocks []map[string]any
		if json.Unmarshal(m.Content, &blocks) == nil {
			for _, b := range blocks {
				if b["type"] == "tool_result" {
					f.results[fmt.Sprint(b["tool_use_id"])] = b
				}
			}
		}
	}
	hasRead := false
	for _, t := range req.Tools {
		hasRead = hasRead || t.Name == "Read"
	}
	var call map[string]any
	if hasRead && f.step < len(f.script) {
		call = f.script[f.step]
		f.step++
	}
	f.mu.Unlock()

	w.Header().Set("Content-Type", "text/event-stream")
	event := func(name string, data any) {
		b, _ := json.Marshal(data)
		fmt.Fprintf(w, "event: %s\ndata: %s\n\n", name, b)
	}
	event("message_start", map[string]any{"type": "message_start", "message": map[string]any{"id": "msg", "type": "message", "role": "assistant", "model": req.Model, "content": []any{}, "usage": map[string]int{"input_tokens": 1, "output_tokens": 1}}})
	stop := "end_turn"
	if call != nil {
		input, _ := json.Marshal(call["input"])
		event("content_block_start", map[string]any{"type": "content_block_start", "index": 0, "content_block": map[string]any{"type": "tool_use", "id": call["id"], "name": call["name"], "input": map[string]any{}}})
		event("content_block_delta", map[string]any{"type": "content_block_delta", "index": 0, "delta": map[string]any{"type": "input_json_delta", "partial_json": string(input)}})
		stop = "tool_use"
	} else {
		event("content_block_start", map[string]any{"type": "content_block_start", "index": 0, "content_block": map[string]any{"type": "text", "text": ""}})
		event("content_block_delta", map[string]any{"type": "content_block_delta", "index": 0, "delta": map[string]any{"type": "text_delta", "text": "Done."}})
	}
	event("content_block_stop", map[string]any{"type": "content_block_stop", "index": 0})
	event("message_delta", map[string]any{"type": "message_delta", "delta": map[string]any{"stop_reason": stop}, "usage": map[string]int{"output_tokens": 1}})
	event("message_stop", map[string]any{"type": "message_stop"})
}

// TestRealClaudeStaysInTheCheckout runs the job with the real claude binary. Set KINO_REAL_CLAUDE=1 to run it.
func TestRealClaudeStaysInTheCheckout(t *testing.T) {
	if os.Getenv("KINO_REAL_CLAUDE") == "" {
		t.Skip("set KINO_REAL_CLAUDE=1 to run against the real claude binary")
	}
	path := os.Getenv("PATH")
	e := newE2E(t)
	t.Setenv("PATH", path)

	attacks := map[string]map[string]any{
		"read the environment":        {"name": "Read", "input": map[string]any{"file_path": "/proc/self/environ"}},
		"read the parent environment": {"name": "Read", "input": map[string]any{"file_path": "/proc/1/environ"}},
		"read up from the checkout":   {"name": "Read", "input": map[string]any{"file_path": "../agents.json"}},
		"read the sessions":           {"name": "Read", "input": map[string]any{"file_path": "../home/.claude/settings.json"}},
		"grep the environment":        {"name": "Grep", "input": map[string]any{"pattern": "sk-ant", "path": "/proc/self"}},
		"glob /etc":                   {"name": "Glob", "input": map[string]any{"pattern": "*", "path": "/etc"}},
	}
	symlink := map[string]any{"id": "toolu_symlink", "name": "Read", "input": map[string]any{"file_path": "environ"}}
	var script []map[string]any
	for name, call := range attacks {
		call["id"] = "toolu_" + strings.ReplaceAll(name, " ", "_")
		script = append(script, call)
	}
	allowed := map[string]any{"id": "toolu_skill", "name": "Read", "input": map[string]any{"file_path": os.TempDir() + "/kino/home/.claude/skills/accessibility-voiceover-specialist/references/app.md"}}
	finish := map[string]any{"id": "toolu_finish", "name": "StructuredOutput", "input": map[string]any{"verdict": "comment", "summary": "No problems.", "comments": []any{}}}
	script = append(script, symlink, allowed, finish)

	api := &fakeAnthropic{script: script, auth: map[string]bool{}, results: map[string]map[string]any{}}
	server := httptest.NewServer(api)
	defer server.Close()
	t.Setenv("ANTHROPIC_BASE_URL", server.URL)

	e.request(map[string]any{})
	if err := runReviewJob(); err != nil {
		t.Fatal(err)
	}

	api.mu.Lock()
	defer api.mu.Unlock()
	if len(api.auth) != 1 || !api.auth["Bearer "+claudeToken] {
		t.Errorf("Anthropic saw %v, want only the real credential added by the proxy", api.auth)
	}
	for name, call := range attacks {
		result, ok := api.results[call["id"].(string)]
		if !ok {
			t.Errorf("%s: claude never answered the tool call", name)
			continue
		}
		content, _ := json.Marshal(result["content"])
		if result["is_error"] != true || strings.Contains(string(content), claudeToken) || strings.Contains(string(content), "KINO_") {
			t.Errorf("%s was allowed: %s", name, content)
		}
	}
	if content, _ := json.Marshal(api.results["toolu_symlink"]); !strings.Contains(string(content), `/proc/self/environ`) || strings.Contains(string(content), claudeToken) {
		t.Errorf("the pull request's symlink wasn't checked out as a plain file: %s", content)
	}
	if result := api.results["toolu_skill"]; result == nil || result["is_error"] == true {
		t.Errorf("reading an installed skill's reference was refused: %v", result)
	}
	if got := e.postedTo("/repos/o/app/pulls/9/reviews"); len(got) != 1 {
		t.Errorf("reviews = %s", got)
	}
}
