package review

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"strings"

	"github.com/o2ba/kino/internal/secrets"
)

type Claude struct {
	Model  string
	Effort string
	Home   string
	Env    []string
	Guard  *secrets.Guard
}

type Run struct {
	SessionID string
	Usage     Usage
	Result    Result
}

type ReplyRun struct {
	SessionID string
	Usage     Usage
	Reply     Reply
}

type Usage struct {
	Turns      int     `json:"num_turns"`
	DurationMS int     `json:"duration_ms"`
	CostUSD    float64 `json:"total_cost_usd"`
}

type cliOutput struct {
	Subtype          string          `json:"subtype"`
	IsError          bool            `json:"is_error"`
	TerminalReason   string          `json:"terminal_reason"`
	SessionID        string          `json:"session_id"`
	Result           string          `json:"result"`
	StructuredOutput json.RawMessage `json:"structured_output"`
	Usage
}

type invocation struct {
	prompt           string
	schema           string
	agentsFile       string
	systemPromptFile string
	resume           string
}

// Read, Grep and Glob are left out on purpose: a bare allow rule would let them read outside the working
// directories, where /proc holds the Claude credential. Inside them they need no rule.
var allowedTools = []string{"Agent", "Skill"}

func (c Claude) Review(ctx context.Context, dir, prompt, agentsFile, orchestratorFile string) (Run, error) {
	var result Result
	out, err := c.run(ctx, dir, invocation{prompt: prompt, schema: resultSchema, agentsFile: agentsFile, systemPromptFile: orchestratorFile}, &result)
	return Run{SessionID: out.SessionID, Usage: out.Usage, Result: result}, err
}

// Reply resumes the review's session, so the answer starts from the reasoning behind the comment.
func (c Claude) Reply(ctx context.Context, dir, prompt, sessionID, agentsFile, replyFile string) (ReplyRun, error) {
	var reply Reply
	out, err := c.run(ctx, dir, invocation{prompt: prompt, schema: replySchema, agentsFile: agentsFile, systemPromptFile: replyFile, resume: sessionID}, &reply)
	return ReplyRun{SessionID: out.SessionID, Usage: out.Usage, Reply: reply}, err
}

func (c Claude) run(ctx context.Context, dir string, inv invocation, result any) (cliOutput, error) {
	args := []string{
		"-p", inv.prompt,
		"--output-format", "json",
		"--json-schema", inv.schema,
		"--agents", inv.agentsFile,
		"--append-system-prompt-file", inv.systemPromptFile,
		"--setting-sources", "user",
		"--strict-mcp-config",
		"--tools", "Read,Grep,Glob,Agent,Skill",
		"--permission-mode", "dontAsk",
		"--add-dir", filepath.Join(c.Home, ".claude", "skills"),
	}
	if inv.resume != "" {
		args = append(args, "--resume", inv.resume)
	}
	if c.Model != "" {
		args = append(args, "--model", c.Model)
	}
	if c.Effort != "" {
		args = append(args, "--effort", c.Effort)
	}
	args = append(args, "--allowedTools")
	args = append(args, allowedTools...)

	cmd := exec.CommandContext(ctx, "claude", args...)
	cmd.Dir = dir
	cmd.Env = append(c.Env, "HOME="+c.Home)
	var stdout, stderr bytes.Buffer
	cmd.Stdout = &stdout
	cmd.Stderr = &stderr
	runErr := cmd.Run()

	var out cliOutput
	if err := json.Unmarshal(stdout.Bytes(), &out); err != nil {
		return out, fmt.Errorf("claude: %v: %s", errors.Join(runErr, err), c.Guard.Safe(strings.TrimSpace(stderr.String())))
	}
	if runErr != nil || out.IsError {
		reason := out.Subtype
		if out.TerminalReason != "" {
			reason = out.TerminalReason
		}
		return out, fmt.Errorf("claude failed (%s): %s", reason, c.Guard.Safe(out.Result))
	}
	if len(out.StructuredOutput) == 0 {
		return out, fmt.Errorf("claude gave no structured output: %s", c.Guard.Safe(out.Result))
	}
	if err := json.Unmarshal(out.StructuredOutput, result); err != nil {
		return out, fmt.Errorf("claude structured output: %w", err)
	}
	return out, nil
}

// ClaudeEnv is the job's environment without Kino's own variables, so Claude never sees the GitHub App key.
func ClaudeEnv() []string {
	var env []string
	for _, kv := range os.Environ() {
		if strings.HasPrefix(kv, "KINO_") || strings.HasPrefix(kv, "HOME=") {
			continue
		}
		env = append(env, kv)
	}
	return env
}

// MinClaudeVersion is the first Claude Code release that has every permission setting the job relies on.
var MinClaudeVersion = [3]int{2, 1, 314}

func CheckClaudeVersion(ctx context.Context) error {
	out, err := exec.CommandContext(ctx, "claude", "--version").Output()
	if err != nil {
		return fmt.Errorf("claude --version: %w", err)
	}
	var v [3]int
	if _, err := fmt.Sscanf(string(out), "%d.%d.%d", &v[0], &v[1], &v[2]); err != nil {
		return fmt.Errorf("claude --version printed %q", strings.TrimSpace(string(out)))
	}
	for i := range v {
		if v[i] != MinClaudeVersion[i] {
			if v[i] < MinClaudeVersion[i] {
				return fmt.Errorf("Claude Code %d.%d.%d is older than %d.%d.%d, which Kino needs to keep Claude in the checkout", v[0], v[1], v[2], MinClaudeVersion[0], MinClaudeVersion[1], MinClaudeVersion[2])
			}
			return nil
		}
	}
	return nil
}
