package webhook

import (
	"context"
	"errors"
	"io"
	"log/slog"
	"net/http"

	"github.com/gin-gonic/gin"

	"github.com/o2ba/kino/internal/apierr"
)

const maxPayloadBytes = 25 << 20

type Dispatch func(context.Context, ReviewRequest) error

type Handler struct {
	secret     []byte
	reviewTeam string
	dispatch   Dispatch
}

func NewHandler(secret []byte, reviewTeam string, dispatch Dispatch) *Handler {
	return &Handler{secret: secret, reviewTeam: reviewTeam, dispatch: dispatch}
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

	var request ReviewRequest
	switch event {
	case "pull_request":
		request, err = ParseReviewRequest(delivery, body)
		if err == nil && request.Team != h.reviewTeam {
			err = ErrIgnored
		}
	case "issue_comment":
		request, err = ParseCommand(delivery, body)
	case "pull_request_review_comment":
		request, err = ParseReply(delivery, body)
	default:
		err = ErrIgnored
	}
	if errors.Is(err, ErrIgnored) {
		c.Status(http.StatusNoContent)
		return
	}
	if err != nil {
		slog.WarnContext(c, "unreadable delivery", "event", event, "delivery_id", delivery, "error", err)
		apierr.Abort(c, http.StatusBadRequest, "invalid_payload", "The payload could not be read.")
		return
	}

	if err := h.dispatch(c, request); err != nil {
		slog.ErrorContext(c, "dispatch review request", "delivery_id", delivery, "error", err)
		apierr.Abort(c, http.StatusInternalServerError, "dispatch_failed", "The review could not be queued.")
		return
	}
	c.Status(http.StatusAccepted)
}
