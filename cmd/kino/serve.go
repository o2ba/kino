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
	reviewers, err := config.ParseReviewers(os.Getenv("KINO_REVIEWERS"))
	if err != nil {
		return fmt.Errorf("KINO_REVIEWERS: %w", err)
	}
	port := os.Getenv("PORT")
	if port == "" {
		port = "8080"
	}

	handler := webhook.NewHandler([]byte(secret), reviewers, logReviewRequest)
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
		"reviewer", r.Reviewer,
		"requested_by", r.RequestedBy,
	)
	return nil
}
