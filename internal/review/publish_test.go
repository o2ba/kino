package review

import (
	"strings"
	"testing"

	"github.com/o2ba/kino/internal/github"
)

func TestBuildReview(t *testing.T) {
	files := []github.File{{Filename: "App/View.swift", Patch: "@@ -10,2 +10,3 @@\n struct V {\n+  let a = 1\n }"}}
	result := Result{
		Verdict: VerdictChangesRequested,
		Summary: "### a11y\n- Missing label",
		Comments: []Comment{
			{Subagent: "a11y", Path: "App/View.swift", Line: 11, Body: "Add an accessibility label."},
			{Subagent: "hig", Path: "App/Other.swift", Line: 3, Body: "Use a system color."},
		},
	}

	got := BuildReview(result, "abc", files)

	if got.Event != "REQUEST_CHANGES" || got.CommitID != "abc" {
		t.Errorf("event %q commit %q", got.Event, got.CommitID)
	}
	if !strings.HasPrefix(got.Body, "Хочу перемен!\n\n### a11y") {
		t.Errorf("body starts %q", got.Body[:40])
	}
	if !strings.Contains(got.Body, "`App/Other.swift:3` **[hig]** Use a system color.") {
		t.Errorf("outside-diff comment missing from body:\n%s", got.Body)
	}
	if len(got.Comments) != 1 || got.Comments[0].Line != 11 || got.Comments[0].Body != "**[a11y]** Add an accessibility label." {
		t.Errorf("comments = %+v", got.Comments)
	}
}

func TestBuildReviewComment(t *testing.T) {
	got := BuildReview(Result{Verdict: VerdictComment, Summary: "Nothing to change."}, "abc", nil)
	if got.Event != "COMMENT" || got.Body != "Nothing to change.\n\n<!-- kino:head=abc -->" {
		t.Errorf("got %+v", got)
	}
}

func TestSkillName(t *testing.T) {
	tests := map[string]string{
		"---\nname: voiceover\ndescription: x\n---\nbody": "voiceover",
		"---\nname: \"quoted\"\n---":                      "quoted",
		"no front matter":                                 "fallback",
		"---\ndescription: x\n---":                        "fallback",
	}
	for manifest, want := range tests {
		if got := skillName([]byte(manifest), "fallback"); got != want {
			t.Errorf("skillName(%q) = %q, want %q", manifest, got, want)
		}
	}
}
