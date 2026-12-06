package review

import (
	"fmt"
	"sort"
	"strings"
	"unicode/utf8"

	"github.com/o2ba/kino/internal/diff"
	"github.com/o2ba/kino/internal/github"
)

const (
	changesRequestedOpening = "Хочу перемен!"
	// GitHub rejects a review or comment body longer than this.
	maxBodyLength = 65536
)

// BuildReview moves comments on lines outside the diff to the summary, because GitHub only accepts inline comments on changed lines.
func BuildReview(r Result, headSHA string, files []github.File) github.Review {
	commentable := map[string]diff.Lines{}
	for _, f := range files {
		commentable[f.Filename] = diff.NewSideLines(f.Patch)
	}

	var inline []github.ReviewComment
	var outside []Comment
	for _, c := range r.Comments {
		if commentable[c.Path][c.Line] {
			inline = append(inline, github.ReviewComment{Path: c.Path, Line: c.Line, Side: "RIGHT", Body: truncate(tagged(c), maxBodyLength)})
		} else {
			outside = append(outside, c)
		}
	}

	var body strings.Builder
	event := "COMMENT"
	if r.Verdict == VerdictChangesRequested {
		event = "REQUEST_CHANGES"
		body.WriteString(changesRequestedOpening + "\n\n")
	}
	body.WriteString(strings.TrimSpace(r.Summary))
	if len(outside) > 0 {
		sort.SliceStable(outside, func(i, j int) bool { return outside[i].Path < outside[j].Path })
		body.WriteString("\n\n### Outside the diff\n")
		for _, c := range outside {
			fmt.Fprintf(&body, "\n- `%s:%d` %s", c.Path, c.Line, tagged(c))
		}
	}

	marker := "\n\n" + reviewedMarkerFor(headSHA)
	return github.Review{CommitID: headSHA, Body: truncate(body.String(), maxBodyLength-len(marker)) + marker, Event: event, Comments: inline}
}

const truncatedNote = "\n\n(Cut short: GitHub limits the length of a comment.)"

func truncate(s string, limit int) string {
	if len(s) <= limit {
		return s
	}
	cut := limit - len(truncatedNote)
	for cut > 0 && !utf8.RuneStart(s[cut]) {
		cut--
	}
	return s[:cut] + truncatedNote
}

func tagged(c Comment) string {
	return fmt.Sprintf("**[%s]** %s", c.Subagent, strings.TrimSpace(c.Body))
}
