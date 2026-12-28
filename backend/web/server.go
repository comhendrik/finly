// Package web serves the user interface and the API.
package web

import (
	"sync"
	"time"

	"finly/backend/auth"
	"finly/backend/domain"
	"finly/backend/services"
	"finly/backend/storage"
	kit "github.com/comhendrik/appkit/auth"
	"github.com/comhendrik/appkit/ui"
	"github.com/gin-gonic/gin"
)

type Server struct {
	// requestMu serializes the requests of signed-in users. An account is loaded,
	// changed and saved as a whole, so parallel changes would overwrite each other.
	requestMu sync.Mutex
	db        *storage.DB
	login     *kit.Login
	design    *ui.UI
}

func NewServer(db *storage.DB, client *kit.Client) (*Server, error) {
	design, err := ui.New(ui.App{
		Name: "finly", Icon: "wallet", Head: `<link rel="stylesheet" href="/static/app.css">`,
		Nav: []ui.NavItem{
			{Key: "overview", Label: "Übersicht", Href: "/", Icon: "layout-dashboard"},
			{Key: "analytics", Label: "Statistik", Href: "/?tab=analytics", Icon: "chart-no-axes-combined"},
			{Key: "settings", Label: "Einstellungen", Href: "/?tab=settings", Icon: "settings-2"},
			{Key: "account", Label: "Konto", Href: "/?tab=account", Icon: "user-round"},
		},
	})
	if err != nil {
		return nil, err
	}
	sessions := db.Sessions(func() domain.Store {
		state := services.NewState(time.Now())
		state.Auth = auth.NewConfig()
		return state
	})
	return &Server{db: db, design: design, login: kit.NewLogin(client, sessions, "finly", design.LoginPage)}, nil
}

const accountContextKey = "account"

// currentAccount returns the account that withAccount loaded for the request.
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
