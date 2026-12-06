package review

import (
	"context"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
)

// The remote's URL only resolves through the auth environment, as GitHub only answers with the token,
// so any blob fetched later without that environment fails the test.
func TestCheckoutFetchesMissingBlobsWithAuth(t *testing.T) {
	origin := t.TempDir()
	run := func(args ...string) string {
		t.Helper()
		cmd := exec.Command("git", append([]string{"-C", origin, "-c", "user.name=t", "-c", "user.email=t@example.com"}, args...)...)
		out, err := cmd.CombinedOutput()
		if err != nil {
			t.Fatalf("git %v: %v: %s", args, err, out)
		}
		return strings.TrimSpace(string(out))
	}
	write := func(name, content string) {
		t.Helper()
		path := filepath.Join(origin, name)
		if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(path, []byte(content), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	run("init", "--quiet")
	run("config", "uploadpack.allowFilter", "true")
	run("config", "uploadpack.allowAnySHA1InWant", "true")
	write(".claude/skills/a11y/SKILL.md", "---\nname: a11y\n---\nRules")
	write("CLAUDE.md", "base rules")
	write("app.go", "package app\n")
	run("add", "-A")
	run("commit", "--quiet", "-m", "base")
	base := run("rev-parse", "HEAD")
	write("app.go", "package app\n\nfunc New() {}\n")
	write("CLAUDE.md", "pull request rules")
	if err := os.Symlink("/proc/self/environ", filepath.Join(origin, "environ")); err != nil {
		t.Fatal(err)
	}
	run("add", "-A")
	run("commit", "--quiet", "-m", "head")
	head := run("rev-parse", "HEAD")

	remote := "https://kino.invalid/repo.git"
	authEnv := []string{"GIT_CONFIG_COUNT=1", "GIT_CONFIG_KEY_0=url.file://" + origin + ".insteadOf", "GIT_CONFIG_VALUE_0=" + remote, "GIT_TERMINAL_PROMPT=0"}
	ctx := context.Background()
	w, err := checkout(ctx, filepath.Join(t.TempDir(), "repo"), remote, authEnv, base, head)
	if err != nil {
		t.Fatal(err)
	}

	diff := exec.Command("git", "-C", w.Dir, "diff", base+"..."+head)
	diff.Env = append(os.Environ(), "GIT_NO_LAZY_FETCH=1")
	if out, err := diff.CombinedOutput(); err != nil || !strings.Contains(string(out), "func New()") {
		t.Errorf("git diff without auth: %v: %s", err, out)
	}

	diffFile, err := w.WriteDiff(ctx, base, head, "pull-request.diff")
	if err != nil {
		t.Fatal(err)
	}
	written, err := os.ReadFile(filepath.Join(w.Dir, diffFile))
	if err != nil || !strings.Contains(string(written), "func New()") || diffFile != ".kino/pull-request.diff" {
		t.Errorf("%s = %q, %v", diffFile, written, err)
	}

	if info, err := os.Lstat(filepath.Join(w.Dir, "environ")); err != nil || !info.Mode().IsRegular() {
		t.Errorf("the pull request's symlink was checked out as a link: %v, %v", info, err)
	}
	claudeMD, err := os.ReadFile(filepath.Join(w.Dir, "CLAUDE.md"))
	if err != nil || string(claudeMD) != "base rules" {
		t.Errorf("CLAUDE.md = %q, %v; want the base branch's", claudeMD, err)
	}
	dest := t.TempDir()
	if err := w.ExportFromBase(ctx, ".claude/skills/a11y", dest); err != nil {
		t.Fatal(err)
	}
	if _, err := os.Stat(filepath.Join(dest, ".claude/skills/a11y/SKILL.md")); err != nil {
		t.Error(err)
	}
}
