package review

import (
	"bytes"
	"context"
	"encoding/base64"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
)

type Workspace struct {
	Dir     string
	BaseSHA string
	HeadSHA string
	auth    []string
}

// Checkout passes the token in a per-command header, never in .git/config, so Claude can't read it.
// The clone is blobless, so every git command that may fetch a missing blob runs with that header,
// and the diff's blobs are fetched up front for Claude, whose git commands run without it.
// web is GitHub's web URL, such as github.DefaultWeb.
func Checkout(ctx context.Context, dir, token, web, repo, baseSHA, headSHA string) (*Workspace, error) {
	web = strings.TrimSuffix(web, "/") + "/"
	auth := "AUTHORIZATION: basic " + base64.StdEncoding.EncodeToString([]byte("x-access-token:"+token))
	authEnv := []string{"GIT_CONFIG_COUNT=1", "GIT_CONFIG_KEY_0=http." + web + ".extraheader", "GIT_CONFIG_VALUE_0=" + auth, "GIT_TERMINAL_PROMPT=0"}
	return checkout(ctx, dir, web+repo+".git", authEnv, baseSHA, headSHA)
}

func checkout(ctx context.Context, dir, remote string, authEnv []string, baseSHA, headSHA string) (*Workspace, error) {
	steps := [][]string{
		{"init", "--quiet", dir},
		{"-C", dir, "remote", "add", "origin", remote},
		{"-C", dir, "fetch", "--quiet", "--filter=blob:none", "origin", baseSHA, headSHA},
		{"-C", dir, "checkout", "--quiet", "--detach", headSHA},
		{"-C", dir, "diff", "--numstat", baseSHA + "..." + headSHA},
	}
	for _, args := range steps {
		if _, err := git(ctx, authEnv, args...); err != nil {
			return nil, err
		}
	}
	w := &Workspace{Dir: dir, BaseSHA: baseSHA, HeadSHA: headSHA, auth: authEnv}
	if err := w.useBaseClaudeConfig(ctx); err != nil {
		return nil, err
	}
	return w, nil
}

// useBaseClaudeConfig replaces the pull request's Claude Code config with the base branch's, so a pull request can't instruct its own reviewer.
func (w *Workspace) useBaseClaudeConfig(ctx context.Context) error {
	if err := os.RemoveAll(filepath.Join(w.Dir, ".claude")); err != nil {
		return err
	}
	for _, name := range []string{"CLAUDE.md", "AGENTS.md"} {
		path := filepath.Join(w.Dir, name)
		if err := os.Remove(path); err != nil && !os.IsNotExist(err) {
			return err
		}
		content, err := git(ctx, w.auth, "-C", w.Dir, "show", w.BaseSHA+":"+name)
		if err != nil {
			continue
		}
		if err := os.WriteFile(path, content, 0o644); err != nil {
			return err
		}
	}
	return nil
}

const diffDir = ".kino"

// WriteDiff saves `git diff from...to` in the checkout and returns its path relative to the checkout.
// Claude reads the diff from this file: its own git commands run without the token, so they can't fetch
// blobs the clone lacks, and dontAsk mode denies piped or chained shell commands.
func (w *Workspace) WriteDiff(ctx context.Context, from, to, name string) (string, error) {
	diff, err := git(ctx, w.auth, "-C", w.Dir, "diff", from+"..."+to)
	if err != nil {
		return "", err
	}
	dir := filepath.Join(w.Dir, diffDir)
	if err := os.MkdirAll(dir, 0o755); err != nil {
		return "", err
	}
	if err := os.WriteFile(filepath.Join(dir, ".gitignore"), []byte("*\n"), 0o644); err != nil {
		return "", err
	}
	if err := os.WriteFile(filepath.Join(dir, name), diff, 0o644); err != nil {
		return "", err
	}
	return filepath.Join(diffDir, name), nil
}

func (w *Workspace) ExportFromBase(ctx context.Context, path, dest string) error {
	if err := os.MkdirAll(dest, 0o755); err != nil {
		return err
	}
	archive := exec.CommandContext(ctx, "git", "-C", w.Dir, "archive", "--format=tar", w.BaseSHA, "--", path)
	archive.Env = append(os.Environ(), w.auth...)
	extract := exec.CommandContext(ctx, "tar", "-x", "-C", dest)
	pipe, err := archive.StdoutPipe()
	if err != nil {
		return err
	}
	extract.Stdin = pipe
	var stderr bytes.Buffer
	archive.Stderr = &stderr
	if err := extract.Start(); err != nil {
		return err
	}
	if err := archive.Run(); err != nil {
		_ = extract.Wait()
		return fmt.Errorf("%s is not on the base branch: %s", path, bytes.TrimSpace(stderr.Bytes()))
	}
	return extract.Wait()
}

func git(ctx context.Context, env []string, args ...string) ([]byte, error) {
	cmd := exec.CommandContext(ctx, "git", args...)
	cmd.Env = append(os.Environ(), env...)
	var stdout, stderr bytes.Buffer
	cmd.Stdout = &stdout
	cmd.Stderr = &stderr
	if err := cmd.Run(); err != nil {
		sub := args[0]
		if sub == "-C" && len(args) > 2 {
			sub = args[2]
		}
		return nil, fmt.Errorf("git %s: %w: %s", sub, err, bytes.TrimSpace(stderr.Bytes()))
	}
	return stdout.Bytes(), nil
}
