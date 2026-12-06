package webhook

import (
	"encoding/json"
	"errors"
	"reflect"
	"testing"
)

func commentPayload(t *testing.T, body, association string, onPullRequest bool) []byte {
	t.Helper()
	e := map[string]any{
		"action":       "created",
		"issue":        map[string]any{"number": 9},
		"comment":      map[string]any{"id": 55, "body": body, "author_association": association, "user": map[string]any{"login": "octocat"}},
		"repository":   map[string]any{"full_name": "o/r"},
		"installation": map[string]any{"id": 7},
	}
	if onPullRequest {
		e["issue"].(map[string]any)["pull_request"] = map[string]any{"url": "https://api.github.com/repos/o/r/pulls/9"}
	}
	b, err := json.Marshal(e)
	if err != nil {
		t.Fatal(err)
	}
	return b
}

func TestParseCommand(t *testing.T) {
	tests := []struct {
		body      string
		subagents []string
		reReview  bool
	}{
		{"/kino", nil, false},
		{"  /kino\nplease", nil, false},
		{"/kino a11y", []string{"a11y"}, false},
		{"/kino a11y architecture", []string{"a11y", "architecture"}, false},
		{"/kino re-review", nil, true},
	}
	for _, tt := range tests {
		t.Run(tt.body, func(t *testing.T) {
			got, err := ParseCommand("d", commentPayload(t, tt.body, "OWNER", true))
			if err != nil {
				t.Fatal(err)
			}
			if !reflect.DeepEqual(got.Subagents, tt.subagents) || got.ReReview != tt.reReview {
				t.Errorf("subagents %v re-review %v", got.Subagents, got.ReReview)
			}
			if got.CommentID != 55 || got.PullRequest != 9 || got.InstallationID != 7 || got.RequestedBy != "octocat" {
				t.Errorf("got %+v", got)
			}
		})
	}
}

func TestParseCommandIgnored(t *testing.T) {
	tests := map[string][]byte{
		"not a command":       commentPayload(t, "looks good", "OWNER", true),
		"command mid-comment": commentPayload(t, "try /kino", "OWNER", true),
		"other word":          commentPayload(t, "/kinoreview", "OWNER", true),
		"issue, not PR":       commentPayload(t, "/kino", "OWNER", false),
		"outside contributor": commentPayload(t, "/kino", "CONTRIBUTOR", true),
		"edited":              []byte(`{"action":"edited","issue":{"number":9,"pull_request":{}},"comment":{"id":1,"body":"/kino","author_association":"OWNER"}}`),
	}
	for name, payload := range tests {
		t.Run(name, func(t *testing.T) {
			if _, err := ParseCommand("d", payload); !errors.Is(err, ErrIgnored) {
				t.Errorf("err = %v, want ErrIgnored", err)
			}
		})
	}
}
