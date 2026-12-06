package review

import (
	"bufio"
	"bytes"
	"context"
	"fmt"
	"os"
	"path"
	"path/filepath"
	"sort"
	"strings"

	"github.com/o2ba/kino/internal/config"
)

// InstallSkills returns the skill names each sub-agent preloads.
func InstallSkills(ctx context.Context, w *Workspace, subagents config.Subagents, claudeHome string) (map[string][]string, error) {
	staging := filepath.Join(claudeHome, "kino-staging")
	skillsDir := filepath.Join(claudeHome, "skills")
	if err := os.MkdirAll(skillsDir, 0o755); err != nil {
		return nil, err
	}

	installed := map[string]string{}
	names := map[string][]string{}
	for _, agent := range SubagentNames(subagents) {
		for _, skillPath := range subagents[agent].Skills {
			clean := path.Clean(skillPath)
			name, err := installSkill(ctx, w, clean, staging, skillsDir, installed)
			if err != nil {
				return nil, fmt.Errorf("sub-agent %q: %w", agent, err)
			}
			names[agent] = append(names[agent], name)
		}
	}
	return names, os.RemoveAll(staging)
}

func installSkill(ctx context.Context, w *Workspace, skillPath, staging, skillsDir string, installed map[string]string) (string, error) {
	if err := w.ExportFromBase(ctx, skillPath, staging); err != nil {
		return "", err
	}
	src := filepath.Join(staging, filepath.FromSlash(skillPath))
	manifest, err := os.ReadFile(filepath.Join(src, "SKILL.md"))
	if err != nil {
		return "", fmt.Errorf("skill %s has no SKILL.md on the base branch", skillPath)
	}
	name := skillName(manifest, path.Base(skillPath))
	if previous, ok := installed[name]; ok {
		if previous == skillPath {
			return name, nil
		}
		return "", fmt.Errorf("skills %s and %s are both named %q", previous, skillPath, name)
	}
	if err := os.Rename(src, filepath.Join(skillsDir, name)); err != nil {
		return "", err
	}
	installed[name] = skillPath
	return name, nil
}

func skillName(manifest []byte, fallback string) string {
	s := bufio.NewScanner(bytes.NewReader(manifest))
	if !s.Scan() || strings.TrimSpace(s.Text()) != "---" {
		return fallback
	}
	for s.Scan() {
		line := s.Text()
		if strings.TrimSpace(line) == "---" {
			break
		}
		if v, ok := strings.CutPrefix(line, "name:"); ok {
			if name := strings.Trim(strings.TrimSpace(v), `"'`); name != "" {
				return name
			}
		}
	}
	return fallback
}

func SubagentNames(subagents config.Subagents) []string {
	names := make([]string, 0, len(subagents))
	for name := range subagents {
		names = append(names, name)
	}
	sort.Strings(names)
	return names
}
