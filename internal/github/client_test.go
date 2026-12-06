package github

import (
	"encoding/json"
	"strings"
	"testing"
)

func TestReviewWithoutCommentsOmitsThem(t *testing.T) {
	b, err := json.Marshal(Review{CommitID: "abc", Body: "Looks fine.", Event: "COMMENT"})
	if err != nil {
		t.Fatal(err)
	}
	if strings.Contains(string(b), "comments") {
		t.Errorf("GitHub rejects a null comments array: %s", b)
	}
}
