// Package claudeauth keeps the Claude credential out of the claude process. Claude gets a placeholder and a
// loopback base URL, and a proxy in the job swaps in the real credential on the way to Anthropic's API, so
// nothing Claude can read holds it.
package claudeauth

import (
	"context"
	"errors"
	"net"
	"net/http"
	"net/http/httputil"
	"net/url"
	"os"
	"strings"
	"time"
)

const (
	DefaultBaseURL = "https://api.anthropic.com"
	Placeholder    = "kino-placeholder-credential"
)

var credentialVariables = []string{"ANTHROPIC_API_KEY", "CLAUDE_CODE_OAUTH_TOKEN", "ANTHROPIC_AUTH_TOKEN", "ANTHROPIC_BASE_URL"}

type Proxy struct {
	server     *http.Server
	url        string
	variable   string
	credential string
}

// Start reads the credential from the job's environment and serves the proxy on a loopback port.
func Start() (*Proxy, error) {
	p := &Proxy{}
	switch {
	case os.Getenv("CLAUDE_CODE_OAUTH_TOKEN") != "":
		p.variable, p.credential = "CLAUDE_CODE_OAUTH_TOKEN", os.Getenv("CLAUDE_CODE_OAUTH_TOKEN")
	case os.Getenv("ANTHROPIC_API_KEY") != "":
		p.variable, p.credential = "ANTHROPIC_API_KEY", os.Getenv("ANTHROPIC_API_KEY")
	default:
		return nil, errors.New("set CLAUDE_CODE_OAUTH_TOKEN or ANTHROPIC_API_KEY")
	}
	base := os.Getenv("ANTHROPIC_BASE_URL")
	if base == "" {
		base = DefaultBaseURL
	}
	upstream, err := url.Parse(base)
	if err != nil {
		return nil, err
	}
	ln, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		return nil, err
	}
	proxy := &httputil.ReverseProxy{
		Rewrite: func(r *httputil.ProxyRequest) {
			r.SetURL(upstream)
			r.Out.Host = upstream.Host
			r.Out.Header.Del("Authorization")
			r.Out.Header.Del("X-Api-Key")
			if p.variable == "CLAUDE_CODE_OAUTH_TOKEN" {
				r.Out.Header.Set("Authorization", "Bearer "+p.credential)
			} else {
				r.Out.Header.Set("X-Api-Key", p.credential)
			}
		},
		FlushInterval: -1,
	}
	p.url = "http://" + ln.Addr().String()
	p.server = &http.Server{Handler: proxy, ReadHeaderTimeout: 30 * time.Second}
	go func() { _ = p.server.Serve(ln) }()
	return p, nil
}

// Env is env without any Claude credential, plus the placeholder and the proxy's URL.
func (p *Proxy) Env(env []string) []string {
	var out []string
	for _, kv := range env {
		name, _, _ := strings.Cut(kv, "=")
		if !isCredentialVariable(name) {
			out = append(out, kv)
		}
	}
	return append(out, p.variable+"="+Placeholder, "ANTHROPIC_BASE_URL="+p.url)
}

func (p *Proxy) Credential() string {
	return p.credential
}

func (p *Proxy) Close() error {
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()
	return p.server.Shutdown(ctx)
}

func isCredentialVariable(name string) bool {
	for _, v := range credentialVariables {
		if name == v {
			return true
		}
	}
	return false
}
