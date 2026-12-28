package web

import (
	"net/http"
	"strings"

	"finly/backend/auth"
	kit "github.com/comhendrik/appkit/auth"
	"github.com/gin-gonic/gin"
)

const maxAccountImportBody = 25 << 20

// withAccount loads the account named by key and holds the lock during the request.
func (s *Server) withAccount(key func(*gin.Context) string, deny gin.HandlerFunc) gin.HandlerFunc {
	return func(c *gin.Context) {
		s.requestMu.Lock()
		defer s.requestMu.Unlock()
		loaded, err := s.db.LoadAccount(key(c))
		if err != nil {
			deny(c)
			c.Abort()
			return
		}
		c.Set(accountContextKey, loaded)
		c.Next()
	}
}

func (s *Server) sessionAccount() gin.HandlerFunc {
	return s.withAccount(kit.Account, func(c *gin.Context) { c.Redirect(http.StatusSeeOther, "/login") })
}

func (s *Server) tokenAccount() gin.HandlerFunc {
	return s.withAccount(func(c *gin.Context) string {
		return auth.TokenUsername(strings.TrimPrefix(c.GetHeader("Authorization"), "Bearer "))
	}, denyToken)
}

func denyToken(c *gin.Context) {
	c.Header("WWW-Authenticate", `Bearer realm="finly-api"`)
	c.AbortWithStatusJSON(http.StatusUnauthorized, gin.H{"error": "valid bearer token required"})
}

func apiAuthMiddleware() gin.HandlerFunc {
	return func(c *gin.Context) {
		header, current := c.GetHeader("Authorization"), currentAccount(c)
		if !strings.HasPrefix(header, "Bearer ") || !auth.ValidToken(strings.TrimPrefix(header, "Bearer "), current.Username, current.State.Auth) {
			denyToken(c)
			return
		}
		c.Next()
	}
}
