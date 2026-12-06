package config

import (
	"encoding/json"
	"errors"
	"fmt"
	"path"
	"regexp"
	"strings"
)

var subagentName = regexp.MustCompile(`^[a-z0-9][a-z0-9-]*$`)

type Subagent struct {
	Skills []string `json:"skills"`
}

type Subagents map[string]Subagent

// ParseSubagents reads the JSON object the Terraform module passes as KINO_SUBAGENTS, keyed by sub-agent name.
func ParseSubagents(raw string) (Subagents, error) {
	var subagents Subagents
	if err := json.Unmarshal([]byte(raw), &subagents); err != nil {
		return nil, fmt.Errorf("decode sub-agents: %w", err)
	}
	if len(subagents) == 0 {
		return nil, errors.New("no sub-agents are configured")
	}
	for name, s := range subagents {
		if !subagentName.MatchString(name) {
			return nil, fmt.Errorf("sub-agent name %q must be lowercase letters, digits and hyphens", name)
		}
		if len(s.Skills) == 0 {
			return nil, fmt.Errorf("sub-agent %q has no skills", name)
		}
		for _, skill := range s.Skills {
			if !validSkillPath(skill) {
				return nil, fmt.Errorf("sub-agent %q skill %q must be a path inside the repository", name, skill)
			}
		}
	}
	return subagents, nil
}

func validSkillPath(p string) bool {
	if p == "" || path.IsAbs(p) {
		return false
	}
	clean := path.Clean(p)
	return clean != "." && clean != ".." && !strings.HasPrefix(clean, "../")
}
