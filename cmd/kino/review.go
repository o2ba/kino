package main

import (
	"context"
	"encoding/json"
	"fmt"
	"log/slog"
	"os"
	"path/filepath"
	"strconv"

	"github.com/o2ba/kino/internal/config"
	"github.com/o2ba/kino/internal/github"
	"github.com/o2ba/kino/internal/queue"
	"github.com/o2ba/kino/internal/review"
	"github.com/o2ba/kino/internal/webhook"
)

func reviewPullRequest() error {
	var env requiredEnv
	raw := env.get(queue.ReviewRequestEnv)
	rawSubagents := env.get("KINO_SUBAGENTS")
	appID := env.get("KINO_GITHUB_APP_ID")
	appKey := env.get("KINO_GITHUB_APP_KEY")
	if err := env.err(); err != nil {
		return err
	}
	subagents, err := config.ParseSubagents(rawSubagents)
	if err != nil {
		return fmt.Errorf("KINO_SUBAGENTS: %w", err)
	}
	priority, err := config.ParsePriority(os.Getenv("KINO_PRIORITY"), subagents)
	if err != nil {
		return fmt.Errorf("KINO_PRIORITY: %w", err)
	}
	var r webhook.ReviewRequest
	if err := json.Unmarshal([]byte(raw), &r); err != nil {
		return fmt.Errorf("%s: %w", queue.ReviewRequestEnv, err)
	}
	id, err := strconv.ParseInt(appID, 10, 64)
	if err != nil {
		return fmt.Errorf("KINO_GITHUB_APP_ID: %w", err)
	}
	app, err := github.NewApp(id, []byte(appKey))
	if err != nil {
		return err
	}

	ctx := context.Background()
	log := slog.With("delivery_id", r.DeliveryID, "repository", r.Repository, "pull_request", r.PullRequest)
	gh, err := app.InstallationClient(ctx, r.InstallationID)
	if err != nil {
		return err
	}
	pr, err := gh.PullRequest(ctx, r.Repository, r.PullRequest)
	if err != nil {
		return err
	}
	files, err := gh.Files(ctx, r.Repository, r.PullRequest)
	if err != nil {
		return err
	}

	tmp, err := os.MkdirTemp("", "kino-")
	if err != nil {
		return err
	}
	defer os.RemoveAll(tmp)
	home := filepath.Join(tmp, "home")
	claudeHome := filepath.Join(home, ".claude")

	w, err := review.Checkout(ctx, filepath.Join(tmp, "repo"), gh.Token, r.Repository, pr.Base.SHA, pr.Head.SHA)
	if err != nil {
		return err
	}
	skills, err := review.InstallSkills(ctx, w, subagents, claudeHome)
	if err != nil {
		return err
	}
	model := os.Getenv("KINO_MODEL")
	agents, err := review.AgentsJSON(subagents, skills, model)
	if err != nil {
		return err
	}
	agentsFile := filepath.Join(tmp, "agents.json")
	orchestratorFile := filepath.Join(tmp, "orchestrator.md")
	if err := os.WriteFile(agentsFile, agents, 0o600); err != nil {
		return err
	}
	if err := os.WriteFile(orchestratorFile, []byte(review.OrchestratorPrompt), 0o600); err != nil {
		return err
	}

	log.Info("review started", "head_sha", pr.Head.SHA, "subagents", len(subagents))
	claude := review.Claude{Model: model, Effort: os.Getenv("KINO_EFFORT"), Home: home, Env: review.ClaudeEnv()}
	prompt := review.RequestPrompt(r.Repository, r.PullRequest, pr, files, subagents, priority)
	run, err := claude.Review(ctx, w.Dir, prompt, agentsFile, orchestratorFile)
	if err != nil {
		return fmt.Errorf("session %s: %w", run.SessionID, err)
	}

	posted := review.BuildReview(run.Result, pr.Head.SHA, files)
	if err := gh.CreateReview(ctx, r.Repository, r.PullRequest, posted); err != nil {
		return err
	}
	log.Info("review posted", "session_id", run.SessionID, "event", posted.Event, "comments", len(posted.Comments))
	return nil
}
