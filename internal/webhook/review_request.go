package webhook

import (
	"encoding/json"
	"errors"
	"fmt"
)

var ErrIgnored = errors.New("event asks Kino for no review")

type ReviewRequest struct {
	DeliveryID     string   `json:"delivery_id"`
	InstallationID int64    `json:"installation_id"`
	Repository     string   `json:"repository"`
	PullRequest    int      `json:"pull_request"`
	HeadSHA        string   `json:"head_sha"`
	Team           string   `json:"team,omitempty"`
	CommentID      int64    `json:"comment_id,omitempty"`
	Subagents      []string `json:"subagents,omitempty"`
	ReReview       bool     `json:"re_review,omitempty"`
	ReplyTo        int64    `json:"reply_to,omitempty"`
	RequestedBy    string   `json:"requested_by"`
}

type pullRequestEvent struct {
	Action      string `json:"action"`
	Number      int    `json:"number"`
	PullRequest struct {
		Head struct {
			SHA string `json:"sha"`
		} `json:"head"`
	} `json:"pull_request"`
	RequestedTeam *struct {
		Slug string `json:"slug"`
	} `json:"requested_team"`
	Repository struct {
		FullName string `json:"full_name"`
	} `json:"repository"`
	Installation struct {
		ID int64 `json:"id"`
	} `json:"installation"`
	Sender struct {
		Login string `json:"login"`
	} `json:"sender"`
}

// ParseReviewRequest returns ErrIgnored for any action but review_requested and for requests sent to a person.
func ParseReviewRequest(deliveryID string, payload []byte) (ReviewRequest, error) {
	var e pullRequestEvent
	if err := json.Unmarshal(payload, &e); err != nil {
		return ReviewRequest{}, fmt.Errorf("decode pull_request payload: %w", err)
	}
	if e.Action != "review_requested" || e.RequestedTeam == nil || e.RequestedTeam.Slug == "" {
		return ReviewRequest{}, ErrIgnored
	}
	if e.Repository.FullName == "" || e.Number == 0 || e.PullRequest.Head.SHA == "" || e.Installation.ID == 0 {
		return ReviewRequest{}, errors.New("pull_request payload is missing the repository, number, head commit or installation")
	}
	return ReviewRequest{
		DeliveryID:     deliveryID,
		InstallationID: e.Installation.ID,
		Repository:     e.Repository.FullName,
		PullRequest:    e.Number,
		HeadSHA:        e.PullRequest.Head.SHA,
		Team:           e.RequestedTeam.Slug,
		RequestedBy:    e.Sender.Login,
	}, nil
}
