package webhook

import (
	"encoding/json"
	"errors"
	"fmt"
)

type reviewCommentEvent struct {
	Action  string `json:"action"`
	Comment struct {
		ID                int64  `json:"id"`
		InReplyToID       int64  `json:"in_reply_to_id"`
		AuthorAssociation string `json:"author_association"`
		User              struct {
			Login string `json:"login"`
			Type  string `json:"type"`
		} `json:"user"`
	} `json:"comment"`
	PullRequest struct {
		Number int `json:"number"`
	} `json:"pull_request"`
	Repository struct {
		FullName string `json:"full_name"`
	} `json:"repository"`
	Installation struct {
		ID int64 `json:"id"`
	} `json:"installation"`
}

// ParseReply reads a reply by an owner, member or collaborator in a review comment thread.
// The payload doesn't say who started the thread, so the job checks that it is one of Kino's reviews.
// Replies by bots are ignored, which keeps Kino from answering itself.
func ParseReply(deliveryID string, payload []byte) (ReviewRequest, error) {
	var e reviewCommentEvent
	if err := json.Unmarshal(payload, &e); err != nil {
		return ReviewRequest{}, fmt.Errorf("decode pull_request_review_comment payload: %w", err)
	}
	if e.Action != "created" || e.Comment.InReplyToID == 0 || e.Comment.User.Type == "Bot" || !trustedAssociations[e.Comment.AuthorAssociation] {
		return ReviewRequest{}, ErrIgnored
	}
	if e.Repository.FullName == "" || e.PullRequest.Number == 0 || e.Comment.ID == 0 || e.Installation.ID == 0 {
		return ReviewRequest{}, errors.New("pull_request_review_comment payload is missing the repository, number, comment or installation")
	}
	return ReviewRequest{
		DeliveryID:     deliveryID,
		InstallationID: e.Installation.ID,
		Repository:     e.Repository.FullName,
		PullRequest:    e.PullRequest.Number,
		CommentID:      e.Comment.ID,
		ReplyTo:        e.Comment.InReplyToID,
		RequestedBy:    e.Comment.User.Login,
	}, nil
}
