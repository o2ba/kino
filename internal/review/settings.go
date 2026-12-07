package review

import (
	"encoding/json"
	"os"
	"path/filepath"
)

// settings are Claude Code's user settings for the job. The file tools may only read the checkout and the
// installed skills, and the deny rules also cover paths a symlink could lead to.
var settings = map[string]any{
	"permissions": map[string]any{
		"blockReadsOutsideWorkingDirectories":  true,
		"blockWritesOutsideWorkingDirectories": true,
		"deny": []string{
			"Bash",
			"Write",
			"Edit",
			"NotebookEdit",
			"WebFetch",
			"WebSearch",
			"Read(//proc/**)",
			"Read(//sys/**)",
			"Read(//dev/**)",
			"Read(//etc/**)",
			"Read(~/.claude/projects/**)",
			"Read(~/.claude/settings.json)",
		},
	},
}

func WriteSettings(claudeDir string) error {
	b, err := json.MarshalIndent(settings, "", "  ")
	if err != nil {
		return err
	}
	if err := os.MkdirAll(claudeDir, 0o700); err != nil {
		return err
	}
	return os.WriteFile(filepath.Join(claudeDir, "settings.json"), b, 0o600)
}
