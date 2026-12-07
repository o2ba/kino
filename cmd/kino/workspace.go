package main

import (
	"context"
	"os"
	"path/filepath"

	"github.com/o2ba/kino/internal/config"
	"github.com/o2ba/kino/internal/github"
	"github.com/o2ba/kino/internal/review"
)

type workspace struct {
	root             string
	repo             *review.Workspace
	agentsFile       string
	systemPromptFile string
}

// newWorkspace always uses the same path because Claude Code files a session under its working directory,
// and a reply resumes the review's session in a later job.
func newWorkspace() (*workspace, error) {
	root := filepath.Join(os.TempDir(), "kino")
	if err := os.RemoveAll(root); err != nil {
		return nil, err
	}
	if err := os.MkdirAll(filepath.Join(root, "home", ".claude", "projects"), 0o700); err != nil {
		return nil, err
	}
	return &workspace{root: root}, nil
}

func (w *workspace) remove() {
	os.RemoveAll(w.root)
}

func (w *workspace) home() string {
	return filepath.Join(w.root, "home")
}

func (w *workspace) projects() string {
	return filepath.Join(w.home(), ".claude", "projects")
}

func (w *workspace) prepare(ctx context.Context, token, web, repo string, pr github.PullRequest, subagents config.Subagents, model, systemPrompt string) error {
	checkout, err := review.Checkout(ctx, filepath.Join(w.root, "repo"), token, web, repo, pr.Base.SHA, pr.Head.SHA)
	if err != nil {
		return err
	}
	w.repo = checkout
	if err := review.WriteSettings(filepath.Join(w.home(), ".claude")); err != nil {
		return err
	}
	skills, err := review.InstallSkills(ctx, checkout, subagents, filepath.Join(w.home(), ".claude"))
	if err != nil {
		return err
	}
	agents, err := review.AgentsJSON(subagents, skills, model)
	if err != nil {
		return err
	}
	w.agentsFile = filepath.Join(w.root, "agents.json")
	w.systemPromptFile = filepath.Join(w.root, "system-prompt.md")
	if err := os.WriteFile(w.agentsFile, agents, 0o600); err != nil {
		return err
	}
	return os.WriteFile(w.systemPromptFile, []byte(systemPrompt), 0o600)
}

func (w *workspace) claude(j *reviewJob) review.Claude {
	return review.Claude{Model: j.model, Effort: j.effort, Home: w.home(), Env: j.claudeEnv, Guard: j.app.Guard()}
}
