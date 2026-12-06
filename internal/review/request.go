package review

import (
	"fmt"
	"strings"

	"github.com/o2ba/kino/internal/github"
)

func RequestPrompt(repo string, number int, pr github.PullRequest, files []github.File, subagents []string) string {
	var b strings.Builder
	fmt.Fprintf(&b, "Review pull request #%d in %s.\n\n", number, repo)
	fmt.Fprintf(&b, "Base commit: %s (%s)\nHead commit: %s\n\n", pr.Base.SHA, pr.Base.Ref, pr.Head.SHA)
	fmt.Fprintf(&b, "Sub-agents you can start: %s\n\n", strings.Join(subagents, ", "))
	b.WriteString("Changed files:\n")
	for _, f := range files {
		fmt.Fprintf(&b, "- %s (%s)\n", f.Filename, f.Status)
	}
	fmt.Fprintf(&b, "\n<pull_request_title>\n%s\n</pull_request_title>\n", pr.Title)
	fmt.Fprintf(&b, "<pull_request_description>\n%s\n</pull_request_description>\n", pr.Body)
	return b.String()
}
