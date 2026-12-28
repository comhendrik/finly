package backend

import (
	"crypto/hmac"
	"crypto/rand"
	"crypto/sha256"
	"crypto/subtle"
	"encoding/base64"
	"encoding/hex"
	"encoding/json"
	"net/http"
	"net/url"
	"strings"
	"time"

	"github.com/gin-gonic/gin"
)

const maxAccountImportBody = 25 << 20

func (a *App) signJWT(username string, now time.Time) (string, string, error) {
	a.authMu.RLock()
	secret := append([]byte(nil), a.jwtSecret...)
	a.authMu.RUnlock()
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

func (a *App) validAPIToken(token string) bool {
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
	a.authMu.RLock()
	secret := append([]byte(nil), a.jwtSecret...)
	wantHash := a.apiKeyHash
	username := a.authUsername
	a.authMu.RUnlock()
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

func (a *App) authMiddleware() gin.HandlerFunc {
	return func(c *gin.Context) {
		c.Header("X-Content-Type-Options", "nosniff")
		c.Header("Referrer-Policy", "same-origin")
		c.Header("X-Frame-Options", "DENY")
		c.Header("Permissions-Policy", "camera=(), microphone=(), geolocation=()")
		if c.Request.TLS != nil || c.GetHeader("X-Forwarded-Proto") == "https" {
			c.Header("Strict-Transport-Security", "max-age=31536000; includeSubDomains")
		}
		isAPI := strings.HasPrefix(c.Request.URL.Path, "/api/")
		if c.Request.Method == http.MethodPost && !isAPI && !sameOrigin(c.Request) {
			c.AbortWithStatus(http.StatusForbidden)
			return
		}
		if c.Request.Method == http.MethodPost {
			maxBody := int64(1 << 20)
			if c.Request.URL.Path == "/account/import" {
				maxBody = maxAccountImportBody
			}
			c.Request.Body = http.MaxBytesReader(c.Writer, c.Request.Body, maxBody)
		}
		path := c.Request.URL.Path
		if path == "/health" {
			c.Next()
			return
		}
		if strings.HasPrefix(path, "/static/") {
			c.Next()
			return
		}
		if path == "/login" || path == "/logout" || strings.HasPrefix(path, "/auth/") {
			c.Next()
			return
		}
		a.tenantRequestMu.Lock()
		defer a.tenantRequestMu.Unlock()
		if isAPI {
			username := apiTokenUsername(strings.TrimPrefix(c.GetHeader("Authorization"), "Bearer "))
			if username == "" || a.loadTenant(username) != nil {
				c.Header("WWW-Authenticate", `Bearer realm="finly-api"`)
				c.AbortWithStatusJSON(http.StatusUnauthorized, gin.H{"error": "valid bearer token required"})
				return
			}
			c.Next()
			return
		}
		if key := a.sessionAccount(c); key != "" && a.loadTenant(key) == nil {
			c.Next()
			return
		}
		if c.Request.Method == http.MethodGet || c.Request.Method == http.MethodHead {
			c.Redirect(http.StatusSeeOther, "/login")
		} else {
			c.AbortWithStatus(http.StatusUnauthorized)
		}
		c.Abort()
	}
}

func apiTokenUsername(token string) string {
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

func sameOrigin(r *http.Request) bool {
	origin := r.Header.Get("Origin")
	if origin == "" {
		origin = r.Header.Get("Referer")
	}
	parsed, err := url.Parse(origin)
	if err != nil || parsed.Host == "" {
		return false
	}
	requestHost := r.Host
	if forwarded := r.Header.Get("X-Forwarded-Host"); forwarded != "" {
		requestHost = forwarded
	}
	return strings.EqualFold(parsed.Host, requestHost) && (parsed.Scheme == "https" || parsed.Scheme == "http")
}

func (a *App) apiAuthMiddleware() gin.HandlerFunc {
	return func(c *gin.Context) {
		header := c.GetHeader("Authorization")
		if !strings.HasPrefix(header, "Bearer ") || !a.validAPIToken(strings.TrimPrefix(header, "Bearer ")) {
			c.Header("WWW-Authenticate", `Bearer realm="finly-api"`)
			c.AbortWithStatusJSON(http.StatusUnauthorized, gin.H{"error": "valid bearer token required"})
			return
		}
		c.Next()
	}
}
