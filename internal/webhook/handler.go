package webhook

import (
	"context"
	"errors"
	"io"
	"log/slog"
	"net/http"

	"github.com/gin-gonic/gin"

	"github.com/o2ba/kino/internal/apierr"
	"github.com/o2ba/kino/internal/config"
)

const maxPayloadBytes = 25 << 20

type Dispatch func(context.Context, ReviewRequest) error

type Handler struct {
	secret    []byte
	reviewers config.Reviewers
	dispatch  Dispatch
}

func NewHandler(secret []byte, reviewers config.Reviewers, dispatch Dispatch) *Handler {
	return &Handler{secret: secret, reviewers: reviewers, dispatch: dispatch}
}

func (h *Handler) Receive(c *gin.Context) {
	body, err := io.ReadAll(http.MaxBytesReader(c.Writer, c.Request.Body, maxPayloadBytes))
	if err != nil {
		apierr.Abort(c, http.StatusRequestEntityTooLarge, "payload_too_large", "The payload could not be read.")
		return
	}
	if !ValidSignature(h.secret, body, c.GetHeader("X-Hub-Signature-256")) {
		apierr.Abort(c, http.StatusUnauthorized, "invalid_signature", "The payload signature does not match.")
		return
	}

	event := c.GetHeader("X-GitHub-Event")
	delivery := c.GetHeader("X-GitHub-Delivery")
	if event != "pull_request" {
		c.Status(http.StatusNoContent)
		return
	}

	request, err := ParseReviewRequest(delivery, body)
	if errors.Is(err, ErrIgnored) {
		c.Status(http.StatusNoContent)
		return
	}
	if err != nil {
		slog.WarnContext(c, "unreadable pull_request delivery", "delivery_id", delivery, "error", err)
		apierr.Abort(c, http.StatusBadRequest, "invalid_payload", "The pull_request payload could not be read.")
		return
	}

	if _, ok := h.reviewers[request.Reviewer]; !ok {
		c.Status(http.StatusNoContent)
		return
	}

	if err := h.dispatch(c, request); err != nil {
		slog.ErrorContext(c, "dispatch review request", "delivery_id", delivery, "error", err)
		apierr.Abort(c, http.StatusInternalServerError, "dispatch_failed", "The review could not be queued.")
		return
	}
	c.Status(http.StatusAccepted)
}
