package config

import (
	"encoding/json"
	"errors"
	"fmt"
	"path"
	"strings"
)

type Reviewer struct {
	AppID  int64    `json:"app_id"`
	Skills []string `json:"skills"`
}

type Reviewers map[string]Reviewer

// ParseReviewers reads the JSON object the Terraform module passes as KINO_REVIEWERS, keyed by GitHub team slug.
func ParseReviewers(raw string) (Reviewers, error) {
	var reviewers Reviewers
	if err := json.Unmarshal([]byte(raw), &reviewers); err != nil {
		return nil, fmt.Errorf("decode reviewers: %w", err)
	}
	if len(reviewers) == 0 {
		return nil, errors.New("no reviewers are configured")
	}
	for slug, r := range reviewers {
		if r.AppID <= 0 {
			return nil, fmt.Errorf("reviewer %q has no app_id", slug)
		}
		if len(r.Skills) == 0 {
			return nil, fmt.Errorf("reviewer %q has no skills", slug)
		}
		for _, skill := range r.Skills {
			if !validSkillPath(skill) {
				return nil, fmt.Errorf("reviewer %q skill %q must be a path inside the repository", slug, skill)
			}
		}
	}
	return reviewers, nil
}

func validSkillPath(p string) bool {
	if p == "" || path.IsAbs(p) {
		return false
	}
	clean := path.Clean(p)
	return clean != "." && clean != ".." && !strings.HasPrefix(clean, "../")
}
