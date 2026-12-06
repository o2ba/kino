package main

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"log/slog"
	"net/http"
	"os"
	"strconv"

	"github.com/o2ba/kino/internal/claudeauth"
	"github.com/o2ba/kino/internal/config"
	"github.com/o2ba/kino/internal/github"
	"github.com/o2ba/kino/internal/queue"
	"github.com/o2ba/kino/internal/review"
	"github.com/o2ba/kino/internal/sessions"
	"github.com/o2ba/kino/internal/webhook"
)

type reviewJob struct {
	request   webhook.ReviewRequest
	web       string
	subagents config.Subagents
	priority  []string
	app       *github.App
	gh        *github.Client
	sessions  *sessions.Store
	model     string
	effort    string
	log       *slog.Logger
	inThread  bool
	claudeEnv []string
}

func runReviewJob() error {
	var env requiredEnv
	raw := env.get(queue.ReviewRequestEnv)
	rawSubagents := env.get("KINO_SUBAGENTS")
	appID := env.get("KINO_GITHUB_APP_ID")
	appKey := env.get("KINO_GITHUB_APP_KEY")
	bucket := env.get("KINO_SESSIONS_BUCKET")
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
	app, err := github.NewApp(id, []byte(appKey), envOr("KINO_GITHUB_API_URL", github.DefaultAPI))
	if err != nil {
		return err
	}
	ctx := context.Background()
	if err := review.CheckClaudeVersion(ctx); err != nil {
		return err
	}
	proxy, err := claudeauth.Start()
	if err != nil {
		return err
	}
	defer proxy.Close()
	app.Protect(proxy.Credential())

	gh, err := app.InstallationClient(ctx, r.InstallationID)
	if err != nil {
		return err
	}
	store, err := sessions.New(ctx, bucket)
	if err != nil {
		return err
	}
	defer store.Close()

	j := reviewJob{
		request:   r,
		web:       envOr("KINO_GITHUB_URL", github.DefaultWeb),
		subagents: subagents,
		priority:  priority,
		app:       app,
		gh:        gh,
		sessions:  store,
		model:     os.Getenv("KINO_MODEL"),
		effort:    os.Getenv("KINO_EFFORT"),
		claudeEnv: proxy.Env(review.ClaudeEnv()),
		log:       slog.With("delivery_id", r.DeliveryID, "repository", r.Repository, "pull_request", r.PullRequest),
	}
	if r.CommentID != 0 {
		allowed, err := gh.CanWrite(ctx, r.Repository, r.RequestedBy)
		if err != nil {
			return err
		}
		if !allowed {
			j.log.Info("ignored someone without write access", "user", r.RequestedBy)
			return nil
		}
	}
	if r.ReplyTo != 0 {
		err = j.answerReply(ctx)
	} else {
		err = j.review(ctx)
	}
	if err != nil {
		j.reportFailure(ctx, err)
	}
	return err
}

// reportFailure tells the pull request that Kino stopped, because otherwise the person who asked sees only 👀.
func (j *reviewJob) reportFailure(ctx context.Context, err error) {
	r := j.request
	message := review.FailureMessage(err)
	var postErr error
	if r.ReplyTo != 0 {
		if !j.inThread {
			return
		}
		postErr = j.gh.ReplyToReviewComment(ctx, r.Repository, r.PullRequest, r.ReplyTo, message)
	} else {
		postErr = j.gh.Comment(ctx, r.Repository, r.PullRequest, message)
	}
	if postErr != nil {
		j.log.Warn("report failure", "error", postErr)
	}
}

func envOr(name, fallback string) string {
	if v := os.Getenv(name); v != "" {
		return v
	}
	return fallback
}

func (j *reviewJob) review(ctx context.Context) error {
	r := j.request
	if r.CommentID != 0 {
		if err := j.gh.ReactToComment(ctx, r.Repository, r.CommentID, "eyes"); err != nil {
			j.log.Warn("react to command", "error", err)
		}
	}
	subagents := j.subagents
	chosen := len(r.Subagents) > 0
	if chosen {
		only, unknown := review.Only(subagents, r.Subagents)
		if len(unknown) > 0 {
			return j.gh.Comment(ctx, r.Repository, r.PullRequest, review.UnknownSubagentsMessage(unknown, subagents))
		}
		subagents = only
	}

	pr, err := j.gh.PullRequest(ctx, r.Repository, r.PullRequest)
	if err != nil {
		return err
	}
	var since string
	if r.ReReview {
		reviews, err := j.gh.Reviews(ctx, r.Repository, r.PullRequest)
		if err != nil {
			return err
		}
		login, err := j.app.Login(ctx)
		if err != nil {
			return err
		}
		since = review.LastReviewedSHA(reviews, login)
		if since == pr.Head.SHA {
			return j.gh.Comment(ctx, r.Repository, r.PullRequest, review.NothingNewMessage(since))
		}
	}
	files, err := j.gh.Files(ctx, r.Repository, r.PullRequest)
	if err != nil {
		return err
	}

	ws, err := newWorkspace()
	if err != nil {
		return err
	}
	defer ws.remove()
	if err := ws.prepare(ctx, j.gh.Token, j.web, r.Repository, pr, subagents, j.model, review.OrchestratorPrompt); err != nil {
		return err
	}

	diffFile, err := ws.repo.WriteDiff(ctx, pr.Base.SHA, pr.Head.SHA, "pull-request.diff")
	if err != nil {
		return err
	}
	var sinceFile string
	if since != "" {
		if sinceFile, err = ws.repo.WriteDiff(ctx, since, pr.Head.SHA, "since-last-review.diff"); err != nil {
			return err
		}
	}

	j.log.Info("review started", "head_sha", pr.Head.SHA, "subagents", len(subagents), "since", since)
	request := review.Request{
		Repository:  r.Repository,
		Number:      r.PullRequest,
		PullRequest: pr,
		Files:       files,
		Subagents:   subagents,
		Priority:    j.priority,
		Chosen:      chosen,
		SinceSHA:    since,
		DiffFile:    diffFile,
		SinceFile:   sinceFile,
	}
	run, err := ws.claude(j).Review(ctx, ws.repo.Dir, request.Prompt(), ws.agentsFile, ws.systemPromptFile)
	if err != nil {
		return fmt.Errorf("session %s: %w", run.SessionID, err)
	}

	j.log.Info("review written", "session_id", run.SessionID, "turns", run.Usage.Turns, "duration_ms", run.Usage.DurationMS, "cost_usd", run.Usage.CostUSD,
		"verdict", run.Result.Verdict, "comments", len(run.Result.Comments))
	posted := review.BuildReview(run.Result, pr.Head.SHA, files)
	reviewID, err := j.gh.CreateReview(ctx, r.Repository, r.PullRequest, posted)
	var apiErr *github.APIError
	if errors.As(err, &apiErr) && apiErr.Status == http.StatusUnprocessableEntity && len(posted.Comments) > 0 {
		j.log.Warn("GitHub refused the inline comments, posting them in the summary", "error", err)
		posted = review.BuildReview(run.Result, pr.Head.SHA, nil)
		reviewID, err = j.gh.CreateReview(ctx, r.Repository, r.PullRequest, posted)
	}
	if err != nil {
		return err
	}
	j.log.Info("review posted", "session_id", run.SessionID, "review_id", reviewID, "event", posted.Event, "comments", len(posted.Comments))
	return j.sessions.Save(ctx, sessions.Key(r.Repository, reviewID), run.SessionID, ws.projects())
}
