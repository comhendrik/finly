package web

import (
	"errors"
	"log"
	"net/http"
	"time"

	"finly/backend/auth"
	"finly/backend/services"
	"finly/backend/storage"
	"github.com/gin-gonic/gin"
	"golang.org/x/oauth2"
)

const (
	sessionCookie       = "finly_session"
	transactionCookie   = "finly_oidc_transaction"
	sessionLifetime     = 12 * time.Hour
	transactionLifetime = 10 * time.Minute
)

// setCookie uses SameSite=Lax because the login ends with a cross-site
// redirect from Pocket ID. POST requests are additionally checked for origin.
func (s *Server) setCookie(c *gin.Context, name, value, path string, lifetime time.Duration) {
	c.SetSameSite(http.SameSiteLaxMode)
	c.SetCookie(name, value, int(lifetime.Seconds()), path, "", s.secureCookie, true)
}

func (s *Server) clearCookie(c *gin.Context, name, path string) {
	s.setCookie(c, name, "", path, -time.Second)
}

func loginFailed(c *gin.Context, status int, message string) {
	c.HTML(status, "login.html", gin.H{"Error": message})
}

func (s *Server) loginPage(c *gin.Context) {
	data := gin.H{}
	if c.Query("deleted") == "1" {
		data["Notice"] = "Dein Konto und die zugehörigen Daten wurden gelöscht."
	}
	c.HTML(http.StatusOK, "login.html", data)
}

func (s *Server) startLogin(c *gin.Context) {
	c.Header("Cache-Control", "no-store")
	login := storage.Login{State: storage.NewToken(), Nonce: storage.NewToken(), Verifier: oauth2.GenerateVerifier()}
	target, err := s.oidc.AuthorizationURL(login.State, login.Nonce, login.Verifier)
	if err != nil {
		log.Printf("start login: %v", err)
		loginFailed(c, http.StatusBadGateway, "Pocket ID ist gerade nicht erreichbar. Bitte versuche es später erneut.")
		return
	}
	if err := s.db.DeleteExpired(); err != nil {
		log.Print(err)
	}
	token, err := s.db.StartLogin(login, transactionLifetime)
	if err != nil {
		log.Printf("store login transaction: %v", err)
		loginFailed(c, http.StatusInternalServerError, "Die Anmeldung konnte nicht gestartet werden.")
		return
	}
	s.setCookie(c, transactionCookie, token, "/auth", transactionLifetime)
	c.Redirect(http.StatusFound, target)
}

func (s *Server) finishLogin(c *gin.Context) {
	c.Header("Cache-Control", "no-store")
	token, _ := c.Cookie(transactionCookie)
	s.clearCookie(c, transactionCookie, "/auth")
	login, err := s.db.TakeLogin(token, c.Query("state"))
	if errors.Is(err, storage.ErrNotFound) {
		loginFailed(c, http.StatusBadRequest, "Die Anmeldung ist abgelaufen oder ungültig. Bitte starte sie erneut.")
		return
	}
	if err != nil {
		log.Printf("load login transaction: %v", err)
		loginFailed(c, http.StatusInternalServerError, "Die Anmeldung konnte nicht abgeschlossen werden.")
		return
	}
	issuer := c.Query("iss")
	if c.Query("error") != "" || c.Query("code") == "" || (issuer != "" && issuer != s.oidc.Issuer()) {
		loginFailed(c, http.StatusUnauthorized, "Die Anmeldung bei Pocket ID wurde abgebrochen oder abgelehnt.")
		return
	}
	identity, err := s.oidc.Exchange(c.Request.Context(), c.Query("code"), login.Nonce, login.Verifier)
	if err != nil {
		log.Printf("finish login: %v", err)
		loginFailed(c, http.StatusUnauthorized, "Pocket ID konnte die Anmeldung nicht bestätigen. Bitte versuche es erneut.")
		return
	}

	state := services.NewState(time.Now())
	state.Auth = auth.NewConfig()
	previous, _ := c.Cookie(sessionCookie)
	session, err := s.db.SignIn(identity, state, previous, sessionLifetime)
	if err != nil {
		log.Printf("complete login: %v", err)
		loginFailed(c, http.StatusInternalServerError, "Die Anmeldung konnte nicht abgeschlossen werden.")
		return
	}
	s.setCookie(c, sessionCookie, session, "/", sessionLifetime)
	c.Redirect(http.StatusSeeOther, "/")
}

func (s *Server) logout(c *gin.Context) {
	if token, err := c.Cookie(sessionCookie); err == nil {
		if err := s.db.DeleteSession(token); err != nil {
			log.Printf("revoke session: %v", err)
			c.String(http.StatusInternalServerError, "Abmeldung fehlgeschlagen.")
			return
		}
	}
	s.clearCookie(c, sessionCookie, "/")
	c.Redirect(http.StatusSeeOther, "/login")
}
