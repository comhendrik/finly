// Package web serves the user interface and the API.
package web

import (
	"sync"

	"finly/backend/auth"
	"finly/backend/domain"
	"finly/backend/storage"
	"github.com/gin-gonic/gin"
)

type Server struct {
	// requestMu serializes the requests of signed-in users. An account is loaded,
	// changed and saved as a whole, so parallel changes would overwrite each other.
	requestMu    sync.Mutex
	db           *storage.DB
	oidc         *auth.Client
	secureCookie bool
}

func NewServer(db *storage.DB, oidc *auth.Client, secureCookie bool) *Server {
	return &Server{db: db, oidc: oidc, secureCookie: secureCookie}
}

const accountContextKey = "account"

// currentAccount returns the account that authMiddleware loaded for the request.
func currentAccount(c *gin.Context) *storage.Account {
	return c.MustGet(accountContextKey).(*storage.Account)
}

// change applies a change to the account of the request and saves it. A failed
// change needs no rollback, because every request loads the account again.
func (s *Server) change(c *gin.Context, apply func(*domain.Store) error) error {
	account := currentAccount(c)
	if err := apply(&account.State); err != nil {
		return err
	}
	return s.db.SaveAccount(account)
}
