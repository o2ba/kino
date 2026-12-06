package github

import (
	"context"
	"crypto"
	"crypto/rand"
	"crypto/rsa"
	"crypto/sha256"
	"crypto/x509"
	"encoding/base64"
	"encoding/json"
	"encoding/pem"
	"errors"
	"fmt"
	"net/http"
	"strconv"
	"strings"
	"time"

	"github.com/o2ba/kino/internal/secrets"
)

type App struct {
	id    int64
	key   *rsa.PrivateKey
	http  *http.Client
	api   string
	guard *secrets.Guard
}

// NewApp talks to api, the REST API's base URL: DefaultAPI, or a GitHub Enterprise Server's.
func NewApp(id int64, privateKeyPEM []byte, api string) (*App, error) {
	key, err := parsePrivateKey(privateKeyPEM)
	if err != nil {
		return nil, err
	}
	guard := &secrets.Guard{}
	guard.AddPEM(privateKeyPEM)
	return &App{id: id, key: key, http: http.DefaultClient, api: strings.TrimSuffix(api, "/"), guard: guard}, nil
}

func parsePrivateKey(pemBytes []byte) (*rsa.PrivateKey, error) {
	block, _ := pem.Decode(pemBytes)
	if block == nil {
		return nil, errors.New("GitHub App private key is not PEM")
	}
	if key, err := x509.ParsePKCS1PrivateKey(block.Bytes); err == nil {
		return key, nil
	}
	parsed, err := x509.ParsePKCS8PrivateKey(block.Bytes)
	if err != nil {
		return nil, fmt.Errorf("parse GitHub App private key: %w", err)
	}
	key, ok := parsed.(*rsa.PrivateKey)
	if !ok {
		return nil, errors.New("GitHub App private key is not RSA")
	}
	return key, nil
}

// jwt backdates iat by a minute because GitHub rejects tokens issued in its future.
func (a *App) jwt(now time.Time) (string, error) {
	header := base64.RawURLEncoding.EncodeToString([]byte(`{"alg":"RS256","typ":"JWT"}`))
	claims, err := json.Marshal(map[string]any{
		"iat": now.Add(-time.Minute).Unix(),
		"exp": now.Add(9 * time.Minute).Unix(),
		"iss": strconv.FormatInt(a.id, 10),
	})
	if err != nil {
		return "", err
	}
	signed := header + "." + base64.RawURLEncoding.EncodeToString(claims)
	digest := sha256.Sum256([]byte(signed))
	signature, err := rsa.SignPKCS1v15(rand.Reader, a.key, crypto.SHA256, digest[:])
	if err != nil {
		return "", fmt.Errorf("sign app JWT: %w", err)
	}
	return signed + "." + base64.RawURLEncoding.EncodeToString(signature), nil
}

func (a *App) InstallationClient(ctx context.Context, installationID int64) (*Client, error) {
	token, err := a.jwt(time.Now())
	if err != nil {
		return nil, err
	}
	var out struct {
		Token string `json:"token"`
	}
	c := &Client{http: a.http, api: a.api, auth: "Bearer " + token}
	if err := c.do(ctx, http.MethodPost, fmt.Sprintf("/app/installations/%d/access_tokens", installationID), nil, &out); err != nil {
		return nil, fmt.Errorf("create installation token: %w", err)
	}
	a.guard.Add(out.Token)
	return &Client{http: a.http, api: a.api, auth: "Bearer " + out.Token, Token: out.Token, guard: a.guard}, nil
}

// Login is the name the App posts under, such as kino[bot].
func (a *App) Login(ctx context.Context) (string, error) {
	token, err := a.jwt(time.Now())
	if err != nil {
		return "", err
	}
	var out struct {
		Slug string `json:"slug"`
	}
	c := &Client{http: a.http, api: a.api, auth: "Bearer " + token}
	if err := c.do(ctx, http.MethodGet, "/app", nil, &out); err != nil {
		return "", fmt.Errorf("read the App: %w", err)
	}
	return out.Slug + "[bot]", nil
}
