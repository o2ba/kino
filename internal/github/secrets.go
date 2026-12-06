package github

import (
	"encoding/json"
	"errors"
	"regexp"
	"strings"
	"unicode"
)

var ErrSecret = errors.New("refused to post text that holds a credential")

var credentialPattern = regexp.MustCompile(`sk-ant-[A-Za-z0-9_-]{16,}|gh[opsur]_[A-Za-z0-9]{30,}|github_pat_[A-Za-z0-9_]{30,}|-----BEGIN [A-Z ]*PRIVATE KEY-----`)

// Protect adds values that must never appear in anything the App's clients post.
func (a *App) Protect(secrets ...string) {
	for _, s := range secrets {
		if s = strings.TrimSpace(s); len(s) >= 8 {
			a.secrets = append(a.secrets, s)
		}
	}
}

// keyLines are the private key's base64 lines, which survive in a body even when the PEM's line breaks don't.
func keyLines(pemBytes []byte) []string {
	var lines []string
	for _, line := range strings.Split(string(pemBytes), "\n") {
		if line = strings.TrimSpace(line); len(line) >= 40 && !strings.HasPrefix(line, "-----") {
			lines = append(lines, line)
		}
	}
	return lines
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
	text := strings.Join(texts, "\n")
	compact := strings.Map(func(r rune) rune {
		if unicode.IsSpace(r) || unicode.Is(unicode.Cf, r) {
			return -1
		}
		return r
	}, text)
	if credentialPattern.MatchString(text) || credentialPattern.MatchString(compact) {
		return ErrSecret
	}
	for _, s := range c.secrets {
		if strings.Contains(text, s) || strings.Contains(compact, s) {
			return ErrSecret
		}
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
