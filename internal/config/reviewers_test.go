package config

import "testing"

func TestParseReviewers(t *testing.T) {
	got, err := ParseReviewers(`{"a11y-guard":{"app_id":123,"skills":[".claude/skills/voiceover",".claude/skills/dynamic-type"]}}`)
	if err != nil {
		t.Fatal(err)
	}
	r, ok := got["a11y-guard"]
	if !ok || r.AppID != 123 || len(r.Skills) != 2 || r.Skills[1] != ".claude/skills/dynamic-type" {
		t.Errorf("got %+v", got)
	}
}

func TestParseReviewersInvalid(t *testing.T) {
	tests := map[string]string{
		"not json":       `{`,
		"empty":          `{}`,
		"no app":         `{"a":{"skills":["s"]}}`,
		"no skills":      `{"a":{"app_id":1,"skills":[]}}`,
		"absolute skill": `{"a":{"app_id":1,"skills":["/etc"]}}`,
		"escaping skill": `{"a":{"app_id":1,"skills":["skills/../../etc"]}}`,
		"repo root":      `{"a":{"app_id":1,"skills":["."]}}`,
	}
	for name, raw := range tests {
		t.Run(name, func(t *testing.T) {
			if _, err := ParseReviewers(raw); err == nil {
				t.Error("want an error")
			}
		})
	}
}
