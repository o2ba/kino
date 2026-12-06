package review

import (
	"fmt"
	"strings"

	"github.com/o2ba/kino/internal/github"
)

type ReplyRequest struct {
	Repository string
	Number     int
	HeadSHA    string
	SinceFile  string
	Thread     []github.PostedReviewComment
}

func (r ReplyRequest) Prompt() string {
	root := r.Thread[0]
	line := root.Line
	if line == 0 {
		line = root.OriginalLine
	}

	var b strings.Builder
	fmt.Fprintf(&b, "A person replied to your review comment on `%s` line %d in pull request #%d of %s.\n\n", root.Path, line, r.Number, r.Repository)
	switch {
	case root.OriginalCommitID == "" || root.OriginalCommitID == r.HeadSHA:
		fmt.Fprintf(&b, "The head is still %s, the commit you commented on.\n\n", r.HeadSHA)
	case r.SinceFile != "":
		fmt.Fprintf(&b, "You commented on %s. The head is now %s; `%s` holds what changed since.\n\n", root.OriginalCommitID, r.HeadSHA, r.SinceFile)
	default:
		fmt.Fprintf(&b, "You commented on %s. The head is now %s.\n\n", root.OriginalCommitID, r.HeadSHA)
	}

	b.WriteString("The thread, oldest first:\n\n")
	for _, c := range r.Thread {
		if c.User.Login == root.User.Login {
			fmt.Fprintf(&b, "<kino_comment>\n%s\n</kino_comment>\n", c.Body)
		} else {
			fmt.Fprintf(&b, "<reply author=%q>\n%s\n</reply>\n", c.User.Login, c.Body)
		}
	}
	b.WriteString("\nAnswer the latest reply.\n")
	return b.String()
}
