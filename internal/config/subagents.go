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
	Description string   `json:"description,omitempty"`
	Skills      []string `json:"skills"`
}

type Subagents map[string]Subagent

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

// ParsePriority reads KINO_PRIORITY, the order in which sub-agents win conflicts. Empty means no order.
func ParsePriority(raw string, subagents Subagents) ([]string, error) {
	if raw == "" {
		return nil, nil
	}
	var priority []string
	if err := json.Unmarshal([]byte(raw), &priority); err != nil {
		return nil, fmt.Errorf("decode priority: %w", err)
	}
	seen := map[string]bool{}
	for _, name := range priority {
		if _, ok := subagents[name]; !ok {
			return nil, fmt.Errorf("priority names %q, which is not a sub-agent", name)
		}
		if seen[name] {
			return nil, fmt.Errorf("priority names %q twice", name)
		}
		seen[name] = true
	}
	return priority, nil
}
