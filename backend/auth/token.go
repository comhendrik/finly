// Package auth issues tokens for the API.
package auth

import (
	"crypto/hmac"
	"crypto/rand"
	"crypto/sha256"
	"crypto/subtle"
	"encoding/base64"
	"encoding/hex"
	"encoding/json"
	"errors"
	"strings"
	"time"

	"finly/backend/domain"
)

// NewConfig returns the authentication data of a new account.
func NewConfig() *domain.AuthConfig {
	secret := make([]byte, 32)
	rand.Read(secret) // never fails since Go 1.24
	return &domain.AuthConfig{JWTSecret: base64.RawStdEncoding.EncodeToString(secret)}
}

func tokenSecret(config *domain.AuthConfig) ([]byte, error) {
	secret, err := base64.RawStdEncoding.DecodeString(config.JWTSecret)
	if err != nil || len(secret) != 32 {
		return nil, errors.New("invalid API token key")
	}
	return secret, nil
}

// CreateToken returns an API token that is valid for a year, and its hash.
func CreateToken(username string, config *domain.AuthConfig, now time.Time) (string, string, error) {
	secret, err := tokenSecret(config)
	if err != nil {
		return "", "", err
	}
	header := base64.RawURLEncoding.EncodeToString([]byte(`{"alg":"HS256","typ":"JWT"}`))
	jtiBytes := make([]byte, 16)
	if _, err := rand.Read(jtiBytes); err != nil {
		return "", "", err
	}
	claims, err := json.Marshal(map[string]any{
		"sub":   username,
		"scope": "expenses:create",
		"iat":   now.Unix(),
		"exp":   now.AddDate(1, 0, 0).Unix(),
		"jti":   base64.RawURLEncoding.EncodeToString(jtiBytes),
	})
	if err != nil {
		return "", "", err
	}
	payload := header + "." + base64.RawURLEncoding.EncodeToString(claims)
	mac := hmac.New(sha256.New, secret)
	mac.Write([]byte(payload))
	token := payload + "." + base64.RawURLEncoding.EncodeToString(mac.Sum(nil))
	digest := sha256.Sum256([]byte(token))
	return token, hex.EncodeToString(digest[:]), nil
}

// ValidToken reports whether a token is the current API token of an account.
func ValidToken(token, username string, config *domain.AuthConfig) bool {
	secret, err := tokenSecret(config)
	if err != nil {
		return false
	}
	if len(token) > 8192 {
		return false
	}
	parts := strings.Split(token, ".")
	if len(parts) != 3 {
		return false
	}
	headerJSON, err := base64.RawURLEncoding.DecodeString(parts[0])
	if err != nil {
		return false
	}
	var header struct {
		Algorithm string `json:"alg"`
		Type      string `json:"typ"`
	}
	if json.Unmarshal(headerJSON, &header) != nil || header.Algorithm != "HS256" || header.Type != "JWT" {
		return false
	}
	wantHash := config.APIKeyHash
	if wantHash == "" {
		return false
	}
	sig, err := base64.RawURLEncoding.DecodeString(parts[2])
	if err != nil {
		return false
	}
	mac := hmac.New(sha256.New, secret)
	mac.Write([]byte(parts[0] + "." + parts[1]))
	if !hmac.Equal(sig, mac.Sum(nil)) {
		return false
	}
	claimsJSON, err := base64.RawURLEncoding.DecodeString(parts[1])
	if err != nil {
		return false
	}
	var claims struct {
		Subject  string `json:"sub"`
		Scope    string `json:"scope"`
		Expires  int64  `json:"exp"`
		IssuedAt int64  `json:"iat"`
		ID       string `json:"jti"`
	}
	if json.Unmarshal(claimsJSON, &claims) != nil || claims.Subject != username || claims.Scope != "expenses:create" || claims.ID == "" || claims.IssuedAt <= 0 || claims.IssuedAt > time.Now().Add(time.Minute).Unix() || claims.Expires <= claims.IssuedAt || time.Now().Unix() >= claims.Expires {
		return false
	}
	digest := sha256.Sum256([]byte(token))
	gotHash := hex.EncodeToString(digest[:])
	return subtle.ConstantTimeCompare([]byte(gotHash), []byte(wantHash)) == 1
}

// TokenUsername reads the account name of a token without checking the token.
func TokenUsername(token string) string {
	parts := strings.Split(token, ".")
	if len(parts) != 3 {
		return ""
	}
	claimsJSON, err := base64.RawURLEncoding.DecodeString(parts[1])
	if err != nil {
		return ""
	}
	var claims struct {
		Subject string `json:"sub"`
	}
	if json.Unmarshal(claimsJSON, &claims) != nil {
		return ""
	}
	return claims.Subject
}
