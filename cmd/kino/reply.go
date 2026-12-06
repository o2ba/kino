package main

import (
	"context"
	"errors"
	"fmt"

	"github.com/o2ba/kino/internal/review"
	"github.com/o2ba/kino/internal/sessions"
)

func (j *reviewJob) answerReply(ctx context.Context) error {
	r := j.request
	root, err := j.gh.ReviewComment(ctx, r.Repository, r.ReplyTo)
	if err != nil {
		return err
	}

	ws, err := newWorkspace()
	if err != nil {
		return err
	}
	defer ws.remove()
	key := sessions.Key(r.Repository, root.ReviewID)
	sessionID, err := j.sessions.Restore(ctx, key, ws.projects())
	if errors.Is(err, sessions.ErrNotFound) {
		j.log.Info("ignored a reply outside Kino's stored reviews", "review_id", root.ReviewID)
		return nil
	}
	if err != nil {
		return err
	}
	j.inThread = true
	if err := j.gh.ReactToReviewComment(ctx, r.Repository, r.CommentID, "eyes"); err != nil {
		j.log.Warn("react to reply", "error", err)
	}

	pr, err := j.gh.PullRequest(ctx, r.Repository, r.PullRequest)
	if err != nil {
		return err
	}
	thread, err := j.gh.Thread(ctx, r.Repository, r.PullRequest, r.ReplyTo)
	if err != nil {
		return err
	}
	if len(thread) == 0 || thread[0].ID != r.ReplyTo {
		return fmt.Errorf("thread of comment %d not found", r.ReplyTo)
	}
	if err := ws.prepare(ctx, j.gh.Token, j.web, r.Repository, pr, j.subagents, j.model, review.ReplyPrompt); err != nil {
		return err
	}

	j.log.Info("reply started", "review_id", root.ReviewID, "session_id", sessionID, "comment_id", r.CommentID)
	request := review.ReplyRequest{Repository: r.Repository, Number: r.PullRequest, HeadSHA: pr.Head.SHA, Thread: thread}
	if from := root.OriginalCommitID; from != "" && from != pr.Head.SHA {
		if request.SinceFile, err = ws.repo.WriteDiff(ctx, from, pr.Head.SHA, "since-comment.diff"); err != nil {
			j.log.Warn("diff since the comment", "error", err)
		}
	}
	run, err := ws.claude(j.model, j.effort).Reply(ctx, ws.repo.Dir, request.Prompt(), sessionID, ws.agentsFile, ws.systemPromptFile)
	if err != nil {
		return fmt.Errorf("session %s: %w", run.SessionID, err)
	}
	if err := j.gh.ReplyToReviewComment(ctx, r.Repository, r.PullRequest, r.ReplyTo, run.Reply.Body); err != nil {
		return err
	}
	j.log.Info("reply posted", "session_id", run.SessionID, "turns", run.Usage.Turns, "duration_ms", run.Usage.DurationMS, "cost_usd", run.Usage.CostUSD)
	return j.sessions.Save(ctx, key, run.SessionID, ws.projects())
}
