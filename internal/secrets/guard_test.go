package secrets

import (
	"strings"
	"testing"
)

func TestSafe(t *testing.T) {
	var g Guard
	g.Add("credential-0123456789", "short")
	if got := g.Safe("claude said credential-0123456789"); strings.Contains(got, "credential-0123456789") {
		t.Errorf("Safe = %q", got)
	}
	if got := g.Safe("short and harmless"); got != "short and harmless" {
		t.Errorf("Safe = %q, values under 8 characters must not count", got)
	}
	if got := g.Safe(strings.Repeat("é", 3000)); len(got) > maxSafeLength+len("…") {
		t.Errorf("Safe kept %d bytes", len(got))
	}
	var none *Guard
	if !none.Holds("ghp_" + strings.Repeat("A", 36)) {
		t.Error("a nil Guard still spots token shapes")
	}
}
