package review

import (
	"fmt"
	"regexp"
	"strings"

	"github.com/o2ba/kino/internal/config"
	"github.com/o2ba/kino/internal/github"
)

type Request struct {
	Repository  string
	Number      int
	PullRequest github.PullRequest
	Files       []github.File
	Subagents   config.Subagents
	Priority    []string
	Chosen      bool
	SinceSHA    string
	DiffFile    string
	SinceFile   string
}

func (r Request) Prompt() string {
	var b strings.Builder
	fmt.Fprintf(&b, "Review pull request #%d in %s.\n\n", r.Number, r.Repository)
	fmt.Fprintf(&b, "Base commit: %s (%s)\nHead commit: %s\n", r.PullRequest.Base.SHA, r.PullRequest.Base.Ref, r.PullRequest.Head.SHA)
	fmt.Fprintf(&b, "The pull request's diff (`git diff %s...%s`) is in `%s`.\n\n", r.PullRequest.Base.SHA, r.PullRequest.Head.SHA, r.DiffFile)
	if r.SinceSHA != "" {
		fmt.Fprintf(&b, "You already reviewed this pull request at %s. Review only what changed since, which is in `%s`. Report nothing about code that was already there.\n\n", r.SinceSHA, r.SinceFile)
	}

	b.WriteString("Sub-agents:\n")
	for _, name := range SubagentNames(r.Subagents) {
		d := r.Subagents[name].Description
		switch {
		case r.Chosen:
			fmt.Fprintf(&b, "- %s: run it, the person asked for it\n", name)
		case d != "":
			fmt.Fprintf(&b, "- %s: run it when the change touches this: %s\n", name, d)
		default:
			fmt.Fprintf(&b, "- %s: always run it\n", name)
		}
	}
	var priority []string
	for _, name := range r.Priority {
		if _, ok := r.Subagents[name]; ok {
			priority = append(priority, name)
		}
	}
	if len(priority) > 1 {
		fmt.Fprintf(&b, "\nWhen findings conflict, the sub-agent earlier in this list wins: %s\n", strings.Join(priority, ", "))
	}

	b.WriteString("\nChanged files:\n")
	for _, f := range r.Files {
		fmt.Fprintf(&b, "- %s (%s)\n", f.Filename, f.Status)
	}
	fmt.Fprintf(&b, "\n<pull_request_title>\n%s\n</pull_request_title>\n", r.PullRequest.Title)
	fmt.Fprintf(&b, "<pull_request_description>\n%s\n</pull_request_description>\n", r.PullRequest.Body)
	return b.String()
}

var reviewedMarker = regexp.MustCompile(`<!-- kino:head=([0-9a-f]{40}) -->`)

func reviewedMarkerFor(sha string) string {
	return "<!-- kino:head=" + sha + " -->"
}

// LastReviewedSHA returns the head commit of Kino's latest review, read from the marker it leaves in each review body.
// Only reviews by login count, because anyone can write the marker in a review of their own.
func LastReviewedSHA(reviews []github.PostedReview, login string) string {
	for i := len(reviews) - 1; i >= 0; i-- {
		if reviews[i].User.Login != login {
			continue
		}
		if m := reviewedMarker.FindStringSubmatch(reviews[i].Body); m != nil {
			return m[1]
		}
	}
	return ""
}

// Only keeps the named sub-agents and returns the names that aren't configured.
func Only(subagents config.Subagents, names []string) (config.Subagents, []string) {
	chosen := config.Subagents{}
	var unknown []string
	for _, name := range names {
		if s, ok := subagents[name]; ok {
			chosen[name] = s
		} else {
			unknown = append(unknown, name)
		}
	}
	return chosen, unknown
}

func UnknownSubagentsMessage(unknown []string, subagents config.Subagents) string {
	return fmt.Sprintf("Kino has no sub-agent named %s. Its sub-agents are %s.", codeList(unknown), codeList(SubagentNames(subagents)))
}

const maxErrorLength = 1000

func FailureMessage(err error) string {
	text := err.Error()
	if len(text) > maxErrorLength {
		text = strings.ToValidUTF8(text[:maxErrorLength], "") + "…"
	}
	return "Kino couldn't finish:\n\n````\n" + text + "\n````"
}

func NothingNewMessage(sha string) string {
	return fmt.Sprintf("Nothing changed since my last review at %s.", sha)
}

func codeList(names []string) string {
	quoted := make([]string, len(names))
	for i, n := range names {
		quoted[i] = "`" + n + "`"
	}
	return strings.Join(quoted, ", ")
}
