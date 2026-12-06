package review

import (
	"reflect"
	"strings"
	"testing"

	"github.com/o2ba/kino/internal/config"
	"github.com/o2ba/kino/internal/github"
)

var testSubagents = config.Subagents{
	"a11y": {Skills: []string{"s"}},
	"hig":  {Description: "SwiftUI views", Skills: []string{"s"}},
}

func TestPrompt(t *testing.T) {
	r := Request{
		Repository:  "o/r",
		Number:      3,
		PullRequest: github.PullRequest{Title: "Add view"},
		Files:       []github.File{{Filename: "V.swift", Status: "added"}},
		Subagents:   testSubagents,
		Priority:    []string{"a11y", "hig"},
		DiffFile:    ".kino/pull-request.diff",
	}
	got := r.Prompt()

	for _, want := range []string{
		"- a11y: always run it\n",
		"- hig: run it when the change touches this: SwiftUI views\n",
		"the sub-agent earlier in this list wins: a11y, hig\n",
		"- V.swift (added)\n",
		"is in `.kino/pull-request.diff`",
		"<pull_request_title>\nAdd view\n</pull_request_title>",
	} {
		if !strings.Contains(got, want) {
			t.Errorf("prompt is missing %q:\n%s", want, got)
		}
	}
	if strings.Contains(got, "already reviewed") {
		t.Error("full review mentions an earlier review")
	}
}

func TestPromptChosenSince(t *testing.T) {
	r := Request{Subagents: config.Subagents{"hig": testSubagents["hig"]}, Chosen: true, SinceSHA: "aaa", SinceFile: ".kino/since-last-review.diff"}
	r.PullRequest.Head.SHA = "bbb"
	got := r.Prompt()
	for _, want := range []string{"- hig: run it, the person asked for it\n", "which is in `.kino/since-last-review.diff`"} {
		if !strings.Contains(got, want) {
			t.Errorf("prompt is missing %q:\n%s", want, got)
		}
	}
}

func TestLastReviewedSHA(t *testing.T) {
	a := strings.Repeat("a", 40)
	b := strings.Repeat("b", 40)
	c := strings.Repeat("c", 40)
	kino := github.User{Login: "kino[bot]"}
	reviews := []github.PostedReview{
		{Body: "x " + reviewedMarkerFor(a), User: kino},
		{Body: "a person's review", User: github.User{Login: "octocat"}},
		{Body: "y " + reviewedMarkerFor(b), User: kino},
		{Body: "spoofed " + reviewedMarkerFor(c), User: github.User{Login: "mallory"}},
	}
	if got := LastReviewedSHA(reviews, "kino[bot]"); got != b {
		t.Errorf("got %q, want %q", got, b)
	}
	if got := LastReviewedSHA(nil, "kino[bot]"); got != "" {
		t.Errorf("got %q", got)
	}
}

func TestOnly(t *testing.T) {
	got, unknown := Only(testSubagents, []string{"hig", "nope"})
	if !reflect.DeepEqual(got, config.Subagents{"hig": testSubagents["hig"]}) || !reflect.DeepEqual(unknown, []string{"nope"}) {
		t.Errorf("got %v, unknown %v", got, unknown)
	}
}
