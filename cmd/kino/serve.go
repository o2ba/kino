package main

import (
	"context"
	"fmt"
	"os"

	"github.com/gin-gonic/gin"

	"github.com/o2ba/kino/internal/config"
	"github.com/o2ba/kino/internal/queue"
	"github.com/o2ba/kino/internal/server"
	"github.com/o2ba/kino/internal/webhook"
)

func serve() error {
	var env requiredEnv
	secret := env.get("KINO_WEBHOOK_SECRET")
	reviewTeam := env.get("KINO_REVIEW_TEAM")
	subagents := env.get("KINO_SUBAGENTS")
	queueName := env.get("KINO_QUEUE")
	job := env.get("KINO_REVIEW_JOB")
	invoker := env.get("KINO_INVOKER_SERVICE_ACCOUNT")
	if err := env.err(); err != nil {
		return err
	}
	if _, err := config.ParseSubagents(subagents); err != nil {
		return fmt.Errorf("KINO_SUBAGENTS: %w", err)
	}
	port := os.Getenv("PORT")
	if port == "" {
		port = "8080"
	}

	q, err := queue.New(context.Background(), queueName, job, invoker)
	if err != nil {
		return err
	}
	defer q.Close()

	handler := webhook.NewHandler([]byte(secret), reviewTeam, q.Enqueue)
	gin.SetMode(gin.ReleaseMode)
	r := gin.New()
	r.Use(gin.Recovery())
	server.RegisterRoutes(r, handler)
	return r.Run(":" + port)
}
