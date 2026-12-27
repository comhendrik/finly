package backend

import (
	"context"
	"errors"
	"fmt"
	"net/http"
	"net/url"
	"os"
	"slices"
	"strings"
	"sync"
	"time"

	"github.com/coreos/go-oidc/v3/oidc"
	"golang.org/x/oauth2"
)

// oidcClient talks to the configured Pocket ID instance. Discovery happens on
// first use, so Finly can start while Pocket ID is temporarily unavailable.
type oidcClient struct {
	issuer, clientID, clientSecret, redirectURI string

	httpClient *http.Client
	mu         sync.Mutex
	provider   *oidc.Provider
}

type oidcIdentity struct {
	Issuer, Subject, Username string
}

func oidcClientFromEnv(secureCookie bool) (*oidcClient, error) {
	client := &oidcClient{
		issuer:       strings.TrimRight(os.Getenv("OIDC_ISSUER_URL"), "/"),
		clientID:     os.Getenv("OIDC_CLIENT_ID"),
		clientSecret: os.Getenv("OIDC_CLIENT_SECRET"),
		redirectURI:  os.Getenv("OIDC_REDIRECT_URI"),
		httpClient:   &http.Client{Timeout: 10 * time.Second},
	}
	var missing []string
	for _, setting := range []struct{ name, value string }{
		{"OIDC_ISSUER_URL", client.issuer},
		{"OIDC_CLIENT_ID", client.clientID},
		{"OIDC_CLIENT_SECRET", client.clientSecret},
		{"OIDC_REDIRECT_URI", client.redirectURI},
	} {
		if setting.value == "" {
			missing = append(missing, setting.name)
		}
	}
	if len(missing) > 0 {
		return nil, fmt.Errorf("missing required OIDC configuration: %s", strings.Join(missing, ", "))
	}
	if _, err := requireHTTPSOrLoopback("OIDC_ISSUER_URL", client.issuer); err != nil {
		return nil, err
	}
	redirect, err := requireHTTPSOrLoopback("OIDC_REDIRECT_URI", client.redirectURI)
	if err != nil {
		return nil, err
	}
	if redirect.Path != "/auth/callback" {
		return nil, errors.New("OIDC_REDIRECT_URI must end in /auth/callback")
	}
	if secureCookie && redirect.Scheme != "https" {
		return nil, errors.New("COOKIE_SECURE=true requires an HTTPS OIDC_REDIRECT_URI")
	}
	return client, nil
}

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

func (o *oidcClient) discover() (*oidc.Provider, error) {
	o.mu.Lock()
	defer o.mu.Unlock()
	if o.provider != nil {
		return o.provider, nil
	}
	// The provider keeps this context for later signing-key refreshes, so it
	// must not be tied to a single request.
	provider, err := oidc.NewProvider(oidc.ClientContext(context.Background(), o.httpClient), o.issuer)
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

func (o *oidcClient) oauthConfig(provider *oidc.Provider) *oauth2.Config {
	endpoint := provider.Endpoint()
	endpoint.AuthStyle = oauth2.AuthStyleInParams
	return &oauth2.Config{
		ClientID: o.clientID, ClientSecret: o.clientSecret, RedirectURL: o.redirectURI,
		Endpoint: endpoint, Scopes: []string{oidc.ScopeOpenID, "profile"},
	}
}

func (o *oidcClient) authorizationURL(state, nonce, verifier string) (string, error) {
	provider, err := o.discover()
	if err != nil {
		return "", err
	}
	return o.oauthConfig(provider).AuthCodeURL(state, oidc.Nonce(nonce), oauth2.S256ChallengeOption(verifier)), nil
}

// exchange redeems the code and validates signature, issuer, audience, expiry
// and nonce of the ID token.
func (o *oidcClient) exchange(ctx context.Context, code, nonce, verifier string) (oidcIdentity, error) {
	provider, err := o.discover()
	if err != nil {
		return oidcIdentity{}, err
	}
	ctx = oidc.ClientContext(ctx, o.httpClient)
	token, err := o.oauthConfig(provider).Exchange(ctx, code, oauth2.VerifierOption(verifier))
	if err != nil {
		return oidcIdentity{}, fmt.Errorf("exchange authorization code: %w", err)
	}
	rawIDToken, ok := token.Extra("id_token").(string)
	if !ok {
		return oidcIdentity{}, errors.New("token response contains no ID token")
	}
	idToken, err := provider.Verifier(&oidc.Config{ClientID: o.clientID}).Verify(ctx, rawIDToken)
	if err != nil {
		return oidcIdentity{}, fmt.Errorf("verify ID token: %w", err)
	}
	if idToken.Nonce != nonce {
		return oidcIdentity{}, errors.New("ID token nonce does not match")
	}
	if idToken.Subject == "" {
		return oidcIdentity{}, errors.New("ID token contains no subject")
	}
	var claims struct {
		PreferredUsername string `json:"preferred_username"`
	}
	if err := idToken.Claims(&claims); err != nil {
		return oidcIdentity{}, fmt.Errorf("decode ID token claims: %w", err)
	}
	username := strings.TrimSpace(claims.PreferredUsername)
	if username == "" {
		return oidcIdentity{}, errors.New("ID token contains no preferred_username")
	}
	return oidcIdentity{Issuer: idToken.Issuer, Subject: idToken.Subject, Username: username}, nil
}
