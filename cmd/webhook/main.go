// Command webhook receives GitHub webhook deliveries for Kino.
package main

import (
	"context"
	"log/slog"
	"os"

	"github.com/gin-gonic/gin"

	"github.com/o2ba/kino/internal/server"
	"github.com/o2ba/kino/internal/webhook"
)

func main() {
	slog.SetDefault(slog.New(slog.NewJSONHandler(os.Stdout, nil)))

	secret := os.Getenv("KINO_WEBHOOK_SECRET")
	if secret == "" {
		slog.Error("KINO_WEBHOOK_SECRET is not set")
		os.Exit(1)
	}
	port := os.Getenv("PORT")
	if port == "" {
		port = "8080"
	}

	handler := webhook.NewHandler([]byte(secret), logReviewRequest)
	gin.SetMode(gin.ReleaseMode)
	r := gin.New()
	r.Use(gin.Recovery())
	server.RegisterRoutes(r, handler)
	if err := r.Run(":" + port); err != nil {
		slog.Error("server stopped", "error", err)
		os.Exit(1)
	}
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
