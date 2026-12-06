package github

import (
	"context"
	"fmt"
	"net/http"
)

type User struct {
	Login string `json:"login"`
	Type  string `json:"type"`
}

type PostedReviewComment struct {
	ID               int64  `json:"id"`
	ReviewID         int64  `json:"pull_request_review_id"`
	InReplyToID      int64  `json:"in_reply_to_id"`
	Path             string `json:"path"`
	Line             int    `json:"line"`
	OriginalLine     int    `json:"original_line"`
	OriginalCommitID string `json:"original_commit_id"`
	Body             string `json:"body"`
	User             User   `json:"user"`
}

func (c *Client) ReviewComment(ctx context.Context, repo string, id int64) (PostedReviewComment, error) {
	var comment PostedReviewComment
	err := c.do(ctx, http.MethodGet, fmt.Sprintf("/repos/%s/pulls/comments/%d", repo, id), nil, &comment)
	return comment, err
}

// Thread returns the comment and its replies, oldest first.
func (c *Client) Thread(ctx context.Context, repo string, number int, rootID int64) ([]PostedReviewComment, error) {
	var thread []PostedReviewComment
	for page := 1; ; page++ {
		var comments []PostedReviewComment
		path := fmt.Sprintf("/repos/%s/pulls/%d/comments?sort=created&direction=asc&per_page=100&page=%d", repo, number, page)
		if err := c.do(ctx, http.MethodGet, path, nil, &comments); err != nil {
			return nil, err
		}
		for _, comment := range comments {
			if comment.ID == rootID || comment.InReplyToID == rootID {
				thread = append(thread, comment)
			}
		}
		if len(comments) < 100 {
			return thread, nil
		}
	}
}

func (c *Client) ReplyToReviewComment(ctx context.Context, repo string, number int, rootID int64, body string) error {
	path := fmt.Sprintf("/repos/%s/pulls/%d/comments/%d/replies", repo, number, rootID)
	return c.do(ctx, http.MethodPost, path, map[string]string{"body": body}, nil)
}

func (c *Client) ReactToReviewComment(ctx context.Context, repo string, commentID int64, content string) error {
	return c.do(ctx, http.MethodPost, fmt.Sprintf("/repos/%s/pulls/comments/%d/reactions", repo, commentID), map[string]string{"content": content}, nil)
}
