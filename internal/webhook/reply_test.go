package webhook

import (
	"encoding/json"
	"errors"
	"reflect"
	"testing"
)

func replyPayload(t *testing.T, edit func(map[string]any)) []byte {
	t.Helper()
	comment := map[string]any{
		"id":                 77,
		"in_reply_to_id":     66,
		"author_association": "MEMBER",
		"user":               map[string]any{"login": "octocat", "type": "User"},
	}
	e := map[string]any{
		"action":       "created",
		"comment":      comment,
		"pull_request": map[string]any{"number": 9},
		"repository":   map[string]any{"full_name": "o/r"},
		"installation": map[string]any{"id": 7},
	}
	if edit != nil {
		edit(e)
	}
	b, err := json.Marshal(e)
	if err != nil {
		t.Fatal(err)
	}
	return b
}

func TestParseReply(t *testing.T) {
	got, err := ParseReply("d", replyPayload(t, nil))
	if err != nil {
		t.Fatal(err)
	}
	want := ReviewRequest{DeliveryID: "d", InstallationID: 7, Repository: "o/r", PullRequest: 9, CommentID: 77, ReplyTo: 66, RequestedBy: "octocat"}
	if !reflect.DeepEqual(got, want) {
		t.Errorf("got %+v, want %+v", got, want)
	}
}

func TestParseReplyIgnored(t *testing.T) {
	comment := func(key string, value any) func(map[string]any) {
		return func(e map[string]any) { e["comment"].(map[string]any)[key] = value }
	}
	tests := map[string]func(map[string]any){
		"edited":        func(e map[string]any) { e["action"] = "edited" },
		"new thread":    comment("in_reply_to_id", 0),
		"bot":           comment("user", map[string]any{"login": "kino[bot]", "type": "Bot"}),
		"outside party": comment("author_association", "CONTRIBUTOR"),
	}
	for name, edit := range tests {
		t.Run(name, func(t *testing.T) {
			if _, err := ParseReply("d", replyPayload(t, edit)); !errors.Is(err, ErrIgnored) {
				t.Errorf("err = %v, want ErrIgnored", err)
			}
		})
	}
}
