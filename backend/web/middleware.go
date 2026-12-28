package web

import (
	"errors"
	"log"
	"net/http"
	"net/url"
	"strings"

	"finly/backend/auth"
	"finly/backend/storage"
	"github.com/gin-gonic/gin"
)

const maxAccountImportBody = 25 << 20

func (s *Server) authMiddleware() gin.HandlerFunc {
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
		s.requestMu.Lock()
		defer s.requestMu.Unlock()
		key := ""
		if isAPI {
			key = auth.TokenUsername(strings.TrimPrefix(c.GetHeader("Authorization"), "Bearer "))
		} else {
			key = s.sessionAccount(c)
		}
		if key != "" {
			if loaded, err := s.db.LoadAccount(key); err == nil {
				c.Set(accountContextKey, loaded)
				c.Next()
				return
			}
		}
		if isAPI {
			c.Header("WWW-Authenticate", `Bearer realm="finly-api"`)
			c.AbortWithStatusJSON(http.StatusUnauthorized, gin.H{"error": "valid bearer token required"})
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

// sessionAccount returns the key of the signed-in account or an empty text.
func (s *Server) sessionAccount(c *gin.Context) string {
	token, err := c.Cookie(sessionCookie)
	if err != nil {
		return ""
	}
	key, err := s.db.SessionAccount(token)
	if err != nil && !errors.Is(err, storage.ErrNotFound) {
		log.Printf("load session: %v", err)
	}
	return key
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

func apiAuthMiddleware() gin.HandlerFunc {
	return func(c *gin.Context) {
		header, current := c.GetHeader("Authorization"), currentAccount(c)
		if !strings.HasPrefix(header, "Bearer ") || !auth.ValidToken(strings.TrimPrefix(header, "Bearer "), current.Username, current.State.Auth) {
			c.Header("WWW-Authenticate", `Bearer realm="finly-api"`)
			c.AbortWithStatusJSON(http.StatusUnauthorized, gin.H{"error": "valid bearer token required"})
			return
		}
		c.Next()
	}
}
