package main

import (
	"context"
	"errors"
	"fmt"
	"log/slog"
	"os"

	"github.com/gin-gonic/gin"

	"github.com/o2ba/kino/internal/config"
	"github.com/o2ba/kino/internal/server"
	"github.com/o2ba/kino/internal/webhook"
)

func serve() error {
	secret := os.Getenv("KINO_WEBHOOK_SECRET")
	if secret == "" {
		return errors.New("KINO_WEBHOOK_SECRET is not set")
	}
	reviewTeam := os.Getenv("KINO_REVIEW_TEAM")
	if reviewTeam == "" {
		return errors.New("KINO_REVIEW_TEAM is not set")
	}
	if _, err := config.ParseSubagents(os.Getenv("KINO_SUBAGENTS")); err != nil {
		return fmt.Errorf("KINO_SUBAGENTS: %w", err)
	}
	port := os.Getenv("PORT")
	if port == "" {
		port = "8080"
	}

	handler := webhook.NewHandler([]byte(secret), reviewTeam, logReviewRequest)
	gin.SetMode(gin.ReleaseMode)
	r := gin.New()
	r.Use(gin.Recovery())
	server.RegisterRoutes(r, handler)
	return r.Run(":" + port)
}

func logReviewRequest(ctx context.Context, r webhook.ReviewRequest) error {
	slog.InfoContext(ctx, "review requested",
		"delivery_id", r.DeliveryID,
		"repository", r.Repository,
		"pull_request", r.PullRequest,
		"head_sha", r.HeadSHA,
		"team", r.Team,
		"requested_by", r.RequestedBy,
	)
	return nil
}
