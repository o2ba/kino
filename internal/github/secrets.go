package github

import (
	"encoding/json"
	"errors"
	"strings"

	"github.com/o2ba/kino/internal/secrets"
)

var ErrSecret = errors.New("refused to post text that holds a credential")

// Protect adds values that must never appear in anything the App's clients post.
func (a *App) Protect(values ...string) {
	a.guard.Add(values...)
}

func (a *App) Guard() *secrets.Guard {
	return a.guard
}

func (c *Client) checkSecrets(in any) error {
	b, err := json.Marshal(in)
	if err != nil {
		return err
	}
	var decoded any
	if err := json.Unmarshal(b, &decoded); err != nil {
		return err
	}
	var texts []string
	collectStrings(decoded, &texts)
	if c.guard.Holds(strings.Join(texts, "\n")) {
		return ErrSecret
	}
	return nil
}

func collectStrings(v any, out *[]string) {
	switch v := v.(type) {
	case string:
		*out = append(*out, v)
	case []any:
		for _, e := range v {
			collectStrings(e, out)
		}
	case map[string]any:
		for _, e := range v {
			collectStrings(e, out)
		}
	}
}
