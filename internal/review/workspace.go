package review

import (
	"bytes"
	"context"
	"encoding/base64"
	"fmt"
	"io/fs"
	"os"
	"os/exec"
	"path"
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
		{"-C", dir, "config", "core.symlinks", "false"},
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

// useBaseClaudeConfig replaces the pull request's instruction files, at every depth, with the base branch's,
// and removes every .claude folder, so a pull request can't instruct its own reviewer. Skills are installed apart.
func (w *Workspace) useBaseClaudeConfig(ctx context.Context) error {
	err := filepath.WalkDir(w.Dir, func(path string, d fs.DirEntry, err error) error {
		if err != nil {
			return err
		}
		if path == w.Dir {
			return nil
		}
		if d.IsDir() && d.Name() == ".git" {
			return filepath.SkipDir
		}
		if isClaudeConfig(d.Name()) {
			if err := os.RemoveAll(path); err != nil {
				return err
			}
			if d.IsDir() {
				return filepath.SkipDir
			}
		}
		return nil
	})
	if err != nil {
		return err
	}
	entries, err := w.baseEntries(ctx)
	if err != nil {
		return err
	}
	var config []string
	for _, e := range entries {
		if name := path.Base(e.path); !e.symlink && isClaudeConfig(name) && name != ".claude" && !strings.Contains("/"+e.path, "/.claude/") {
			config = append(config, e.path)
		}
	}
	if len(config) == 0 {
		return nil
	}
	return w.exportFromBase(ctx, config, w.Dir)
}

type treeEntry struct {
	path    string
	symlink bool
}

func (w *Workspace) baseEntries(ctx context.Context, paths ...string) ([]treeEntry, error) {
	tree, err := git(ctx, w.auth, append([]string{"-C", w.Dir, "ls-tree", "-r", "-z", w.BaseSHA, "--"}, paths...)...)
	if err != nil {
		return nil, err
	}
	var entries []treeEntry
	for _, line := range strings.Split(strings.TrimSuffix(string(tree), "\x00"), "\x00") {
		meta, p, ok := strings.Cut(line, "\t")
		if !ok {
			continue
		}
		entries = append(entries, treeEntry{path: p, symlink: strings.HasPrefix(meta, "120000 ")})
	}
	return entries, nil
}

func isClaudeConfig(name string) bool {
	switch strings.ToLower(name) {
	case ".claude", "claude.md", "claude.local.md", "agents.md":
		return true
	}
	return false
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
	return w.exportFromBase(ctx, []string{path}, dest)
}

// exportFromBase refuses symbolic links, because tar recreates them and one could lead Claude out of the
// folders it may read.
func (w *Workspace) exportFromBase(ctx context.Context, paths []string, dest string) error {
	entries, err := w.baseEntries(ctx, paths...)
	if err != nil {
		return err
	}
	for _, e := range entries {
		if e.symlink {
			return fmt.Errorf("%s on the base branch is a symbolic link", e.path)
		}
	}
	if err := os.MkdirAll(dest, 0o755); err != nil {
		return err
	}
	archive := exec.CommandContext(ctx, "git", append([]string{"-C", w.Dir, "archive", "--format=tar", w.BaseSHA, "--"}, paths...)...)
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
		return fmt.Errorf("%s is not on the base branch: %s", strings.Join(paths, ", "), bytes.TrimSpace(stderr.Bytes()))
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
