package review

import (
	"bytes"
	_ "embed"
	"encoding/json"
	"fmt"
	"strings"
	"text/template"
)

//go:embed prompts/orchestrator.md
var OrchestratorPrompt string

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

func AgentsJSON(skills map[string][]string, model string) ([]byte, error) {
	agents := map[string]agentDefinition{}
	for name, names := range skills {
		var prompt bytes.Buffer
		if err := subagentTemplate.Execute(&prompt, struct{ Name string }{name}); err != nil {
			return nil, err
		}
		agents[name] = agentDefinition{
			Description: fmt.Sprintf("Reviews the pull request for %s, using the skills %s.", name, strings.Join(names, ", ")),
			Prompt:      prompt.String(),
			Tools:       readOnlyTools,
			Skills:      names,
			Model:       model,
		}
	}
	return json.Marshal(agents)
}
