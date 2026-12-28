// Package auth signs users in with Pocket ID and issues tokens for the API.
package auth

import (
	"context"
	"errors"
	"fmt"
	"net/http"
	"net/url"
	"slices"
	"strings"
	"sync"
	"time"

	"finly/backend/domain"
	"github.com/coreos/go-oidc/v3/oidc"
	"golang.org/x/oauth2"
)

// Config is the Pocket ID configuration. HTTPClient is optional.
type Config struct {
	Issuer, ClientID, ClientSecret, RedirectURI string

	SecureCookie bool
	HTTPClient   *http.Client
}

// Client talks to the configured Pocket ID instance. Discovery happens on
// first use, so Finly can start while Pocket ID is temporarily unavailable.
type Client struct {
	config   Config
	mu       sync.Mutex
	provider *oidc.Provider
}

func NewClient(config Config) (*Client, error) {
	config.Issuer = strings.TrimRight(config.Issuer, "/")
	if config.HTTPClient == nil {
		config.HTTPClient = &http.Client{Timeout: 10 * time.Second}
	}
	var missing []string
	for _, setting := range []struct{ name, value string }{
		{"OIDC_ISSUER_URL", config.Issuer},
		{"OIDC_CLIENT_ID", config.ClientID},
		{"OIDC_CLIENT_SECRET", config.ClientSecret},
		{"OIDC_REDIRECT_URI", config.RedirectURI},
	} {
		if setting.value == "" {
			missing = append(missing, setting.name)
		}
	}
	if len(missing) > 0 {
		return nil, fmt.Errorf("missing required OIDC configuration: %s", strings.Join(missing, ", "))
	}
	if _, err := requireHTTPSOrLoopback("OIDC_ISSUER_URL", config.Issuer); err != nil {
		return nil, err
	}
	redirect, err := requireHTTPSOrLoopback("OIDC_REDIRECT_URI", config.RedirectURI)
	if err != nil {
		return nil, err
	}
	if redirect.Path != "/auth/callback" {
		return nil, errors.New("OIDC_REDIRECT_URI must end in /auth/callback")
	}
	if config.SecureCookie && redirect.Scheme != "https" {
		return nil, errors.New("COOKIE_SECURE=true requires an HTTPS OIDC_REDIRECT_URI")
	}
	return &Client{config: config}, nil
}

// Issuer returns the address that identifies the Pocket ID instance.
func (o *Client) Issuer() string { return o.config.Issuer }

func requireHTTPSOrLoopback(name, raw string) (*url.URL, error) {
	parsed, err := url.Parse(raw)
	if err != nil || parsed.Host == "" {
		return nil, fmt.Errorf("%s must be an absolute URL", name)
	}
	loopback := slices.Contains([]string{"localhost", "127.0.0.1", "::1"}, parsed.Hostname())
	if parsed.Scheme != "https" && !(parsed.Scheme == "http" && loopback) {
		return nil, fmt.Errorf("%s must use HTTPS except on localhost", name)
	}
	return parsed, nil
}

func (o *Client) discover() (*oidc.Provider, error) {
	o.mu.Lock()
	defer o.mu.Unlock()
	if o.provider != nil {
		return o.provider, nil
	}
	// The provider keeps this context for later signing-key refreshes, so it
	// must not be tied to a single request.
	provider, err := oidc.NewProvider(oidc.ClientContext(context.Background(), o.config.HTTPClient), o.config.Issuer)
	if err != nil {
		return nil, fmt.Errorf("OIDC discovery: %w", err)
	}
	var metadata struct {
		PKCEMethods []string `json:"code_challenge_methods_supported"`
	}
	if err := provider.Claims(&metadata); err != nil {
		return nil, fmt.Errorf("OIDC discovery: %w", err)
	}
	if !slices.Contains(metadata.PKCEMethods, "S256") {
		return nil, errors.New("the configured OIDC provider does not support PKCE S256")
	}
	o.provider = provider
	return provider, nil
}

func (o *Client) oauthConfig(provider *oidc.Provider) *oauth2.Config {
	endpoint := provider.Endpoint()
	endpoint.AuthStyle = oauth2.AuthStyleInParams
	return &oauth2.Config{
		ClientID: o.config.ClientID, ClientSecret: o.config.ClientSecret, RedirectURL: o.config.RedirectURI,
		Endpoint: endpoint, Scopes: []string{oidc.ScopeOpenID, "profile"},
	}
}

// AuthorizationURL returns the address of the Pocket ID login page.
func (o *Client) AuthorizationURL(state, nonce, verifier string) (string, error) {
	provider, err := o.discover()
	if err != nil {
		return "", err
	}
	return o.oauthConfig(provider).AuthCodeURL(state, oidc.Nonce(nonce), oauth2.S256ChallengeOption(verifier)), nil
}

// Exchange redeems the code and validates signature, issuer, audience, expiry
// and nonce of the ID token.
func (o *Client) Exchange(ctx context.Context, code, nonce, verifier string) (domain.Identity, error) {
	provider, err := o.discover()
	if err != nil {
		return domain.Identity{}, err
	}
	ctx = oidc.ClientContext(ctx, o.config.HTTPClient)
	token, err := o.oauthConfig(provider).Exchange(ctx, code, oauth2.VerifierOption(verifier))
	if err != nil {
		return domain.Identity{}, fmt.Errorf("exchange authorization code: %w", err)
	}
	rawIDToken, ok := token.Extra("id_token").(string)
	if !ok {
		return domain.Identity{}, errors.New("token response contains no ID token")
	}
	idToken, err := provider.Verifier(&oidc.Config{ClientID: o.config.ClientID}).Verify(ctx, rawIDToken)
	if err != nil {
		return domain.Identity{}, fmt.Errorf("verify ID token: %w", err)
	}
	if idToken.Nonce != nonce {
		return domain.Identity{}, errors.New("ID token nonce does not match")
	}
	if idToken.Subject == "" {
		return domain.Identity{}, errors.New("ID token contains no subject")
	}
	var claims struct {
		PreferredUsername string `json:"preferred_username"`
	}
	if err := idToken.Claims(&claims); err != nil {
		return domain.Identity{}, fmt.Errorf("decode ID token claims: %w", err)
	}
	username := strings.TrimSpace(claims.PreferredUsername)
	if username == "" {
		return domain.Identity{}, errors.New("ID token contains no preferred_username")
	}
	return domain.Identity{Issuer: idToken.Issuer, Subject: idToken.Subject, Username: username}, nil
}
