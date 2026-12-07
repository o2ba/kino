package github

import (
	"context"
	"crypto/rand"
	"crypto/rsa"
	"crypto/x509"
	"encoding/pem"
	"errors"
	"net/http"
	"net/http/httptest"
	"strings"
	"sync/atomic"
	"testing"
)

func TestClientRefusesToPostSecrets(t *testing.T) {
	key, err := rsa.GenerateKey(rand.Reader, 2048)
	if err != nil {
		t.Fatal(err)
	}
	keyPEM := pem.EncodeToMemory(&pem.Block{Type: "RSA PRIVATE KEY", Bytes: x509.MarshalPKCS1PrivateKey(key)})
	var posts atomic.Int32
	api := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path == "/app/installations/1/access_tokens" {
			w.WriteHeader(http.StatusCreated)
			_, _ = w.Write([]byte(`{"token":"installation-token-123"}`))
			return
		}
		posts.Add(1)
		w.WriteHeader(http.StatusCreated)
	}))
	defer api.Close()

	app, err := NewApp(1, keyPEM, api.URL)
	if err != nil {
		t.Fatal(err)
	}
	const claudeToken = "claude-credential-value-0123456789"
	app.Protect(claudeToken, "", "short")
	ctx := context.Background()
	c, err := app.InstallationClient(ctx, 1)
	if err != nil {
		t.Fatal(err)
	}
	keyLine := strings.Split(string(keyPEM), "\n")[3]

	leaks := map[string]string{
		"Claude credential":            "Here it is: " + claudeToken,
		"Claude credential, split":     "claude-credential-\nvalue-0123456789",
		"installation token":           "`installation-token-123`",
		"a line of the App key":        "> " + keyLine,
		"another Anthropic key":        "sk-ant-oat01-" + strings.Repeat("x", 40),
		"another GitHub token":         "ghp_" + strings.Repeat("A", 36),
		"a private key":                "-----BEGIN OPENSSH PRIVATE KEY-----",
		"zero-width characters inside": "claude-credential​-value-0123456789",
	}
	for name, body := range leaks {
		t.Run(name, func(t *testing.T) {
			if err := c.Comment(ctx, "o/r", 1, body); !errors.Is(err, ErrSecret) {
				t.Errorf("err = %v, want ErrSecret", err)
			}
			if err := postInline(ctx, c, body); !errors.Is(err, ErrSecret) {
				t.Errorf("inline comment: err = %v, want ErrSecret", err)
			}
		})
	}
	if posts.Load() != 0 {
		t.Fatalf("%d posts reached GitHub", posts.Load())
	}
	if err := c.Comment(ctx, "o/r", 1, "The token check runs before posting."); err != nil {
		t.Errorf("clean comment: %v", err)
	}
	if posts.Load() != 1 {
		t.Errorf("%d posts reached GitHub, want 1", posts.Load())
	}
}

func postInline(ctx context.Context, c *Client, body string) error {
	_, err := c.CreateReview(ctx, "o/r", 1, Review{CommitID: "abc", Body: "Summary", Event: "COMMENT", Comments: []ReviewComment{{Path: "a.go", Line: 1, Side: "RIGHT", Body: body}}})
	return err
}
