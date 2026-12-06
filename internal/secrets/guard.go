package secrets

import (
	"regexp"
	"strings"
	"unicode"
)

var credentialPattern = regexp.MustCompile(`sk-ant-[A-Za-z0-9_-]{16,}|gh[opsur]_[A-Za-z0-9]{30,}|github_pat_[A-Za-z0-9_]{30,}|-----BEGIN [A-Z ]*PRIVATE KEY-----`)

// Guard spots credentials written out in text. It catches mistakes, not a determined encoder: a reversed or
// base64'd credential gets past it.
type Guard struct {
	values []string
}

func (g *Guard) Add(values ...string) {
	for _, v := range values {
		if v = strings.TrimSpace(v); len(v) >= 8 {
			g.values = append(g.values, v)
		}
	}
}

// AddPEM adds a private key's base64 lines, which survive in text even when the PEM's line breaks don't.
func (g *Guard) AddPEM(pem []byte) {
	for _, line := range strings.Split(string(pem), "\n") {
		if line = strings.TrimSpace(line); len(line) >= 40 && !strings.HasPrefix(line, "-----") {
			g.values = append(g.values, line)
		}
	}
}

func (g *Guard) Holds(text string) bool {
	compact := strings.Map(func(r rune) rune {
		if unicode.IsSpace(r) || unicode.Is(unicode.Cf, r) {
			return -1
		}
		return r
	}, text)
	if credentialPattern.MatchString(text) || credentialPattern.MatchString(compact) {
		return true
	}
	if g == nil {
		return false
	}
	for _, v := range g.values {
		if strings.Contains(text, v) || strings.Contains(compact, v) {
			return true
		}
	}
	return false
}

const maxSafeLength = 2000

// Safe returns text for an error or a log: cut short, or withheld when it holds a credential.
func (g *Guard) Safe(text string) string {
	if g.Holds(text) {
		return "(withheld: it holds a credential)"
	}
	if len(text) > maxSafeLength {
		return strings.ToValidUTF8(text[:maxSafeLength], "") + "…"
	}
	return text
}
