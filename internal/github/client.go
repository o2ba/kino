package github

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/url"

	"github.com/o2ba/kino/internal/secrets"
)

const (
	DefaultAPI = "https://api.github.com"
	DefaultWeb = "https://github.com"
)

type APIError struct {
	Method string
	Path   string
	Status int
	Body   string
}

func (e *APIError) Error() string {
	return fmt.Sprintf("%s %s: %d: %s", e.Method, e.Path, e.Status, e.Body)
}

type Client struct {
	http  *http.Client
	api   string
	auth  string
	Token string
	guard *secrets.Guard
}

type PullRequest struct {
	Title string `json:"title"`
	Body  string `json:"body"`
	Base  struct {
		SHA string `json:"sha"`
		Ref string `json:"ref"`
	} `json:"base"`
	Head struct {
		SHA string `json:"sha"`
	} `json:"head"`
}

type File struct {
	Filename string `json:"filename"`
	Status   string `json:"status"`
	Patch    string `json:"patch"`
}

type ReviewComment struct {
	Path string `json:"path"`
	Line int    `json:"line"`
	Side string `json:"side"`
	Body string `json:"body"`
}

type Review struct {
	CommitID string          `json:"commit_id"`
	Body     string          `json:"body"`
	Event    string          `json:"event"`
	Comments []ReviewComment `json:"comments,omitempty"`
}

func (c *Client) PullRequest(ctx context.Context, repo string, number int) (PullRequest, error) {
	var pr PullRequest
	err := c.do(ctx, http.MethodGet, fmt.Sprintf("/repos/%s/pulls/%d", repo, number), nil, &pr)
	return pr, err
}

func (c *Client) Files(ctx context.Context, repo string, number int) ([]File, error) {
	var all []File
	for page := 1; ; page++ {
		var files []File
		path := fmt.Sprintf("/repos/%s/pulls/%d/files?per_page=100&page=%d", repo, number, page)
		if err := c.do(ctx, http.MethodGet, path, nil, &files); err != nil {
			return nil, err
		}
		all = append(all, files...)
		if len(files) < 100 {
			return all, nil
		}
	}
}

func (c *Client) CreateReview(ctx context.Context, repo string, number int, r Review) (int64, error) {
	var out struct {
		ID int64 `json:"id"`
	}
	err := c.do(ctx, http.MethodPost, fmt.Sprintf("/repos/%s/pulls/%d/reviews", repo, number), r, &out)
	return out.ID, err
}

func (c *Client) do(ctx context.Context, method, path string, in, out any) error {
	var body io.Reader
	if in != nil {
		b, err := json.Marshal(in)
		if err != nil {
			return err
		}
		if err := c.checkSecrets(in); err != nil {
			return fmt.Errorf("%s %s: %w", method, path, err)
		}
		body = bytes.NewReader(b)
	}
	req, err := http.NewRequestWithContext(ctx, method, c.api+path, body)
	if err != nil {
		return err
	}
	req.Header.Set("Accept", "application/vnd.github+json")
	req.Header.Set("Authorization", c.auth)
	req.Header.Set("X-GitHub-Api-Version", "2022-11-28")
	if in != nil {
		req.Header.Set("Content-Type", "application/json")
	}
	resp, err := c.http.Do(req)
	if err != nil {
		return err
	}
	defer resp.Body.Close()
	if resp.StatusCode >= 300 {
		msg, _ := io.ReadAll(io.LimitReader(resp.Body, 4096))
		return &APIError{Method: method, Path: path, Status: resp.StatusCode, Body: string(msg)}
	}
	if out == nil {
		return nil
	}
	return json.NewDecoder(resp.Body).Decode(out)
}

type PostedReview struct {
	Body     string `json:"body"`
	CommitID string `json:"commit_id"`
	User     User   `json:"user"`
}

func (c *Client) Reviews(ctx context.Context, repo string, number int) ([]PostedReview, error) {
	var all []PostedReview
	for page := 1; ; page++ {
		var reviews []PostedReview
		path := fmt.Sprintf("/repos/%s/pulls/%d/reviews?per_page=100&page=%d", repo, number, page)
		if err := c.do(ctx, http.MethodGet, path, nil, &reviews); err != nil {
			return nil, err
		}
		all = append(all, reviews...)
		if len(reviews) < 100 {
			return all, nil
		}
	}
}

func (c *Client) CanWrite(ctx context.Context, repo, login string) (bool, error) {
	var out struct {
		Permission string `json:"permission"`
	}
	if err := c.do(ctx, http.MethodGet, fmt.Sprintf("/repos/%s/collaborators/%s/permission", repo, url.PathEscape(login)), nil, &out); err != nil {
		return false, err
	}
	return out.Permission == "admin" || out.Permission == "maintain" || out.Permission == "write", nil
}

func (c *Client) ReactToComment(ctx context.Context, repo string, commentID int64, content string) error {
	return c.do(ctx, http.MethodPost, fmt.Sprintf("/repos/%s/issues/comments/%d/reactions", repo, commentID), map[string]string{"content": content}, nil)
}

func (c *Client) Comment(ctx context.Context, repo string, number int, body string) error {
	return c.do(ctx, http.MethodPost, fmt.Sprintf("/repos/%s/issues/%d/comments", repo, number), map[string]string{"body": body}, nil)
}
