package config

import "testing"

func TestParseSubagents(t *testing.T) {
	got, err := ParseSubagents(`{"a11y":{"skills":[".claude/skills/voiceover",".claude/skills/dynamic-type"]},"hig":{"description":"SwiftUI views","skills":[".claude/skills/hig"]}}`)
	if err != nil {
		t.Fatal(err)
	}
	if len(got) != 2 || len(got["a11y"].Skills) != 2 || got["a11y"].Skills[1] != ".claude/skills/dynamic-type" || got["hig"].Description != "SwiftUI views" {
		t.Errorf("got %+v", got)
	}
}

func TestParseSubagentsInvalid(t *testing.T) {
	tests := map[string]string{
		"not json":       `{`,
		"empty":          `{}`,
		"bad name":       `{"A11y Bot":{"skills":["s"]}}`,
		"no skills":      `{"a11y":{"skills":[]}}`,
		"absolute skill": `{"a11y":{"skills":["/etc"]}}`,
		"escaping skill": `{"a11y":{"skills":["skills/../../etc"]}}`,
		"repo root":      `{"a11y":{"skills":["."]}}`,
	}
	for name, raw := range tests {
		t.Run(name, func(t *testing.T) {
			if _, err := ParseSubagents(raw); err == nil {
				t.Error("want an error")
			}
		})
	}
}

func TestParsePriority(t *testing.T) {
	subagents := Subagents{"a11y": {Skills: []string{"s"}}, "hig": {Skills: []string{"s"}}}
	got, err := ParsePriority(`["a11y","hig"]`, subagents)
	if err != nil || len(got) != 2 || got[0] != "a11y" {
		t.Errorf("got %v, %v", got, err)
	}
	if got, err := ParsePriority("", subagents); got != nil || err != nil {
		t.Errorf("empty: got %v, %v", got, err)
	}
	for _, raw := range []string{`["nope"]`, `["a11y","a11y"]`, `{`} {
		if _, err := ParsePriority(raw, subagents); err == nil {
			t.Errorf("ParsePriority(%s): want an error", raw)
		}
	}
}
