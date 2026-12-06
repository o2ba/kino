package webhook

import (
	"errors"
	"os"
	"reflect"
	"testing"
)

func readFixture(t *testing.T, name string) []byte {
	t.Helper()
	b, err := os.ReadFile("testdata/" + name)
	if err != nil {
		t.Fatal(err)
	}
	return b
}

func TestParseReviewRequestTeam(t *testing.T) {
	got, err := ParseReviewRequest("d-1", readFixture(t, "review_requested_team.json"))
	if err != nil {
		t.Fatal(err)
	}
	want := ReviewRequest{
		DeliveryID:     "d-1",
		InstallationID: 1234,
		Repository:     "octo-org/octo-repo",
		PullRequest:    42,
		HeadSHA:        "6dcb09b5b57875f334f61aebed695e2e4193db5e",
		Team:           "kino",
		RequestedBy:    "octocat",
	}
	if !reflect.DeepEqual(got, want) {
		t.Errorf("got %+v, want %+v", got, want)
	}
}

func TestParseReviewRequestIgnored(t *testing.T) {
	tests := map[string][]byte{
		"person requested": readFixture(t, "review_requested_user.json"),
		"other action":     []byte(`{"action":"opened","number":1}`),
	}
	for name, payload := range tests {
		t.Run(name, func(t *testing.T) {
			if _, err := ParseReviewRequest("d", payload); !errors.Is(err, ErrIgnored) {
				t.Errorf("err = %v, want ErrIgnored", err)
			}
		})
	}
}

func TestParseReviewRequestInvalid(t *testing.T) {
	tests := map[string][]byte{
		"not json":        []byte(`{`),
		"no installation": []byte(`{"action":"review_requested","number":1,"pull_request":{"head":{"sha":"a"}},"requested_team":{"slug":"x"},"repository":{"full_name":"o/r"}}`),
		"no head commit":  []byte(`{"action":"review_requested","number":1,"requested_team":{"slug":"x"},"repository":{"full_name":"o/r"},"installation":{"id":1}}`),
	}
	for name, payload := range tests {
		t.Run(name, func(t *testing.T) {
			_, err := ParseReviewRequest("d", payload)
			if err == nil || errors.Is(err, ErrIgnored) {
				t.Errorf("err = %v, want a decode or validation error", err)
			}
		})
	}
}
