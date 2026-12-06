package review

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"os/exec"
	"strings"
)

type Claude struct {
	Model  string
	Effort string
	Home   string
	Env    []string
}

type Run struct {
	SessionID string
	Result    Result
}

type cliOutput struct {
	Subtype          string  `json:"subtype"`
	IsError          bool    `json:"is_error"`
	SessionID        string  `json:"session_id"`
	Result           string  `json:"result"`
	StructuredOutput *Result `json:"structured_output"`
}

var allowedTools = []string{"Read", "Grep", "Glob", "Agent", "Skill", "Bash(git diff *)", "Bash(git log *)", "Bash(git show *)"}

func (c Claude) Review(ctx context.Context, dir, prompt, agentsFile, orchestratorFile string) (Run, error) {
	args := []string{
		"-p", prompt,
		"--output-format", "json",
		"--json-schema", resultSchema,
		"--agents", agentsFile,
		"--append-system-prompt-file", orchestratorFile,
		"--setting-sources", "user",
		"--strict-mcp-config",
		"--tools", "Read,Grep,Glob,Agent,Skill,Bash",
		"--permission-mode", "dontAsk",
		"--allowedTools",
	}
	args = append(args, allowedTools...)
	if c.Model != "" {
		args = append(args, "--model", c.Model)
	}
	if c.Effort != "" {
		args = append(args, "--effort", c.Effort)
	}

	cmd := exec.CommandContext(ctx, "claude", args...)
	cmd.Dir = dir
	cmd.Env = append(c.Env, "HOME="+c.Home)
	var stdout, stderr bytes.Buffer
	cmd.Stdout = &stdout
	cmd.Stderr = &stderr
	runErr := cmd.Run()

	var out cliOutput
	if err := json.Unmarshal(stdout.Bytes(), &out); err != nil {
		return Run{}, fmt.Errorf("claude: %v: %s", errors.Join(runErr, err), strings.TrimSpace(stderr.String()))
	}
	if runErr != nil || out.IsError || out.StructuredOutput == nil {
		return Run{SessionID: out.SessionID}, fmt.Errorf("claude ended with %s: %s", out.Subtype, out.Result)
	}
	return Run{SessionID: out.SessionID, Result: *out.StructuredOutput}, nil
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
