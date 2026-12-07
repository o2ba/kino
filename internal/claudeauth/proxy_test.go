package claudeauth

import (
	"net/http"
	"net/http/httptest"
	"slices"
	"strings"
	"testing"
)

func TestProxySwapsInTheCredential(t *testing.T) {
	tests := map[string]struct {
		variable, header, want string
	}{
		"OAuth token": {"CLAUDE_CODE_OAUTH_TOKEN", "Authorization", "Bearer real-oauth-token"},
		"API key":     {"ANTHROPIC_API_KEY", "X-Api-Key", "real-oauth-token"},
	}
	for name, tt := range tests {
		t.Run(name, func(t *testing.T) {
			var got http.Header
			var path string
			upstream := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				got, path = r.Header.Clone(), r.URL.RequestURI()
				_, _ = w.Write([]byte("ok"))
			}))
			defer upstream.Close()
			t.Setenv("CLAUDE_CODE_OAUTH_TOKEN", "")
			t.Setenv("ANTHROPIC_API_KEY", "")
			t.Setenv(tt.variable, "real-oauth-token")
			t.Setenv("ANTHROPIC_BASE_URL", upstream.URL)

			p, err := Start()
			if err != nil {
				t.Fatal(err)
			}
			defer p.Close()
			env := p.Env([]string{"PATH=/bin", tt.variable + "=real-oauth-token", "ANTHROPIC_BASE_URL=" + upstream.URL, "ANTHROPIC_AUTH_TOKEN=x"})
			if strings.Contains(strings.Join(env, "\n"), "real-oauth-token") || !slices.Contains(env, tt.variable+"="+Placeholder) || !slices.Contains(env, "PATH=/bin") {
				t.Fatalf("env = %v", env)
			}
			var base string
			for _, kv := range env {
				if v, ok := strings.CutPrefix(kv, "ANTHROPIC_BASE_URL="); ok {
					base = v
				}
			}
			if !strings.HasPrefix(base, "http://127.0.0.1:") {
				t.Fatalf("base URL = %q", base)
			}

			req, _ := http.NewRequest(http.MethodPost, base+"/v1/messages?beta=true", strings.NewReader("{}"))
			req.Header.Set("Authorization", "Bearer "+Placeholder)
			req.Header.Set("X-Api-Key", Placeholder)
			resp, err := http.DefaultClient.Do(req)
			if err != nil {
				t.Fatal(err)
			}
			resp.Body.Close()
			if got.Get(tt.header) != tt.want || strings.Contains(got.Get("Authorization")+got.Get("X-Api-Key"), Placeholder) || path != "/v1/messages?beta=true" {
				t.Errorf("upstream got %s %v", path, got)
			}
		})
	}
}

func TestStartWithoutCredential(t *testing.T) {
	t.Setenv("CLAUDE_CODE_OAUTH_TOKEN", "")
	t.Setenv("ANTHROPIC_API_KEY", "")
	if _, err := Start(); err == nil {
		t.Error("want an error")
	}
}
