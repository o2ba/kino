package review

import (
	"bytes"
	_ "embed"
	"encoding/json"
	"fmt"
	"strings"
	"text/template"

	"github.com/o2ba/kino/internal/config"
)

//go:embed prompts/orchestrator.md
var OrchestratorPrompt string

//go:embed prompts/reply.md
var ReplyPrompt string

//go:embed prompts/subagent.md
var subagentPrompt string

var subagentTemplate = template.Must(template.New("subagent").Parse(subagentPrompt))

type agentDefinition struct {
	Description string   `json:"description"`
	Prompt      string   `json:"prompt"`
	Tools       []string `json:"tools"`
	Skills      []string `json:"skills"`
	Model       string   `json:"model,omitempty"`
}

var readOnlyTools = []string{"Read", "Grep", "Glob", "Skill", "Bash"}

func AgentsJSON(subagents config.Subagents, skills map[string][]string, model string) ([]byte, error) {
	agents := map[string]agentDefinition{}
	for name, names := range skills {
		description := subagents[name].Description
		if description == "" {
			description = "Runs on every review."
		}
		var prompt bytes.Buffer
		if err := subagentTemplate.Execute(&prompt, struct{ Name string }{name}); err != nil {
			return nil, err
		}
		agents[name] = agentDefinition{
			Description: fmt.Sprintf("%s Reviews with the skills %s.", description, strings.Join(names, ", ")),
			Prompt:      prompt.String(),
			Tools:       readOnlyTools,
			Skills:      names,
			Model:       model,
		}
	}
	return json.Marshal(agents)
}
