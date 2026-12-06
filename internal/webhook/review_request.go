package webhook

import (
	"encoding/json"
	"errors"
	"fmt"
)

// ErrIgnored marks a pull_request event that asks no Kino reviewer for a review.
var ErrIgnored = errors.New("event asks no team for a review")

// ReviewRequest is a request for one reviewer team to review a pull request.
type ReviewRequest struct {
	DeliveryID     string `json:"delivery_id"`
	InstallationID int64  `json:"installation_id"`
	Repository     string `json:"repository"`
	PullRequest    int    `json:"pull_request"`
	HeadSHA        string `json:"head_sha"`
	Reviewer       string `json:"reviewer"`
	RequestedBy    string `json:"requested_by"`
}

// pullRequestEvent is the part of GitHub's pull_request webhook payload Kino reads.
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

// ParseReviewRequest reads a pull_request payload and returns the team review it asks for.
// It returns ErrIgnored for any other action and for review requests sent to a person.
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
		Reviewer:       e.RequestedTeam.Slug,
		RequestedBy:    e.Sender.Login,
	}, nil
}
