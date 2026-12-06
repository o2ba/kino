// Package server mounts the webhook service's routes.
package server

import (
	"net/http"

	"github.com/gin-gonic/gin"

	"github.com/o2ba/kino/internal/webhook"
)

// RegisterRoutes mounts every endpoint.
func RegisterRoutes(r *gin.Engine, h *webhook.Handler) {
	r.GET("/healthz", func(c *gin.Context) { c.Status(http.StatusNoContent) })
	r.POST("/webhook", h.Receive)
}
