package webhook

import (
	"encoding/json"
	"errors"
	"fmt"
	"strings"
)

const commandPrefix = "/kino"

var trustedAssociations = map[string]bool{"OWNER": true, "MEMBER": true, "COLLABORATOR": true}

type issueCommentEvent struct {
	Action string `json:"action"`
	Issue  struct {
		Number      int `json:"number"`
		PullRequest *struct {
			URL string `json:"url"`
		} `json:"pull_request"`
	} `json:"issue"`
	Comment struct {
		ID                int64  `json:"id"`
		Body              string `json:"body"`
		AuthorAssociation string `json:"author_association"`
		User              struct {
			Login string `json:"login"`
		} `json:"user"`
	} `json:"comment"`
	Repository struct {
		FullName string `json:"full_name"`
	} `json:"repository"`
	Installation struct {
		ID int64 `json:"id"`
	} `json:"installation"`
}

// ParseCommand reads a /kino command from a new pull request comment by an owner, member or collaborator.
// The review job still checks the commenter has write access, because collaborators can be read-only.
func ParseCommand(deliveryID string, payload []byte) (ReviewRequest, error) {
	var e issueCommentEvent
	if err := json.Unmarshal(payload, &e); err != nil {
		return ReviewRequest{}, fmt.Errorf("decode issue_comment payload: %w", err)
	}
	if e.Action != "created" || e.Issue.PullRequest == nil || !trustedAssociations[e.Comment.AuthorAssociation] {
		return ReviewRequest{}, ErrIgnored
	}
	subagents, reReview, ok := parseCommand(e.Comment.Body)
	if !ok {
		return ReviewRequest{}, ErrIgnored
	}
	if e.Repository.FullName == "" || e.Issue.Number == 0 || e.Comment.ID == 0 || e.Installation.ID == 0 {
		return ReviewRequest{}, errors.New("issue_comment payload is missing the repository, number, comment or installation")
	}
	return ReviewRequest{
		DeliveryID:     deliveryID,
		InstallationID: e.Installation.ID,
		Repository:     e.Repository.FullName,
		PullRequest:    e.Issue.Number,
		CommentID:      e.Comment.ID,
		Subagents:      subagents,
		ReReview:       reReview,
		RequestedBy:    e.Comment.User.Login,
	}, nil
}

func parseCommand(body string) (subagents []string, reReview bool, ok bool) {
	line, _, _ := strings.Cut(strings.TrimSpace(body), "\n")
	fields := strings.Fields(line)
	if len(fields) == 0 || fields[0] != commandPrefix {
		return nil, false, false
	}
	args := fields[1:]
	switch {
	case len(args) == 0:
		return nil, false, true
	case len(args) == 1 && args[0] == "re-review":
		return nil, true, true
	}
	return args, false, true
}
