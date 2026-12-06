package main

import (
	"encoding/json"
	"fmt"
	"log/slog"

	"github.com/o2ba/kino/internal/config"
	"github.com/o2ba/kino/internal/queue"
	"github.com/o2ba/kino/internal/webhook"
)

func review() error {
	var env requiredEnv
	raw := env.get(queue.ReviewRequestEnv)
	subagents := env.get("KINO_SUBAGENTS")
	if err := env.err(); err != nil {
		return err
	}
	if _, err := config.ParseSubagents(subagents); err != nil {
		return fmt.Errorf("KINO_SUBAGENTS: %w", err)
	}
	var r webhook.ReviewRequest
	if err := json.Unmarshal([]byte(raw), &r); err != nil {
		return fmt.Errorf("%s: %w", queue.ReviewRequestEnv, err)
	}

	slog.Info("review started",
		"delivery_id", r.DeliveryID,
		"repository", r.Repository,
		"pull_request", r.PullRequest,
		"head_sha", r.HeadSHA,
		"requested_by", r.RequestedBy,
	)
	return nil
}
