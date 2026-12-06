package review

import (
	"strings"
	"testing"

	"github.com/o2ba/kino/internal/config"
	"github.com/o2ba/kino/internal/github"
)

func TestRequestPrompt(t *testing.T) {
	subagents := config.Subagents{
		"a11y": {Skills: []string{"s"}},
		"hig":  {Description: "SwiftUI views", Skills: []string{"s"}},
	}
	got := RequestPrompt("o/r", 3, github.PullRequest{Title: "Add view"}, []github.File{{Filename: "V.swift", Status: "added"}}, subagents, []string{"a11y", "hig"})

	for _, want := range []string{
		"- a11y: always run it\n",
		"- hig: run it when the change touches this: SwiftUI views\n",
		"the sub-agent earlier in this list wins: a11y, hig\n",
		"- V.swift (added)\n",
		"<pull_request_title>\nAdd view\n</pull_request_title>",
	} {
		if !strings.Contains(got, want) {
			t.Errorf("prompt is missing %q:\n%s", want, got)
		}
	}
}
