package review

import (
	"fmt"
	"strings"

	"github.com/o2ba/kino/internal/config"
	"github.com/o2ba/kino/internal/github"
)

func RequestPrompt(repo string, number int, pr github.PullRequest, files []github.File, subagents config.Subagents, priority []string) string {
	var b strings.Builder
	fmt.Fprintf(&b, "Review pull request #%d in %s.\n\n", number, repo)
	fmt.Fprintf(&b, "Base commit: %s (%s)\nHead commit: %s\n\n", pr.Base.SHA, pr.Base.Ref, pr.Head.SHA)
	b.WriteString("Sub-agents:\n")
	for _, name := range SubagentNames(subagents) {
		if d := subagents[name].Description; d != "" {
			fmt.Fprintf(&b, "- %s: run it when the change touches this: %s\n", name, d)
		} else {
			fmt.Fprintf(&b, "- %s: always run it\n", name)
		}
	}
	if len(priority) > 0 {
		fmt.Fprintf(&b, "\nWhen findings conflict, the sub-agent earlier in this list wins: %s\n", strings.Join(priority, ", "))
	}
	b.WriteString("\n")
	b.WriteString("Changed files:\n")
	for _, f := range files {
		fmt.Fprintf(&b, "- %s (%s)\n", f.Filename, f.Status)
	}
	fmt.Fprintf(&b, "\n<pull_request_title>\n%s\n</pull_request_title>\n", pr.Title)
	fmt.Fprintf(&b, "<pull_request_description>\n%s\n</pull_request_description>\n", pr.Body)
	return b.String()
}
