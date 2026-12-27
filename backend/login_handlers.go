package backend

import (
	"crypto/rand"
	"crypto/sha256"
	"database/sql"
	"encoding/base64"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"log"
	"net/http"
	"strings"
	"time"

	"github.com/gin-gonic/gin"
	"golang.org/x/oauth2"
)

const (
	sessionCookie       = "finly_session"
	transactionCookie   = "finly_oidc_transaction"
	sessionLifetime     = 12 * time.Hour
	transactionLifetime = 10 * time.Minute
)

func randomToken() string {
	value := make([]byte, 32)
	rand.Read(value) // never fails since Go 1.24
	return base64.RawURLEncoding.EncodeToString(value)
}

func hashToken(token string) string {
	digest := sha256.Sum256([]byte(token))
	return hex.EncodeToString(digest[:])
}

// setCookie uses SameSite=Lax because the login ends with a cross-site
// redirect from Pocket ID. POST requests are additionally checked for origin.
func (a *App) setCookie(c *gin.Context, name, value, path string, lifetime time.Duration) {
	c.SetSameSite(http.SameSiteLaxMode)
	c.SetCookie(name, value, int(lifetime.Seconds()), path, "", a.secureCookie, true)
}

func (a *App) clearCookie(c *gin.Context, name, path string) {
	a.setCookie(c, name, "", path, -time.Second)
}

func loginFailed(c *gin.Context, status int, message string) {
	c.HTML(status, "login.html", gin.H{"Error": message})
}

func (a *App) loginPage(c *gin.Context) {
	data := gin.H{}
	if c.Query("deleted") == "1" {
		data["Notice"] = "Dein Konto und die zugehörigen Daten wurden gelöscht."
	}
	c.HTML(http.StatusOK, "login.html", data)
}

func (a *App) startLogin(c *gin.Context) {
	c.Header("Cache-Control", "no-store")
	token, state, nonce, verifier := randomToken(), randomToken(), randomToken(), oauth2.GenerateVerifier()
	target, err := a.oidc.authorizationURL(state, nonce, verifier)
	if err != nil {
		log.Printf("start login: %v", err)
		loginFailed(c, http.StatusBadGateway, "Pocket ID ist gerade nicht erreichbar. Bitte versuche es später erneut.")
		return
	}
	for _, table := range []string{"finly_oidc_transactions", "finly_sessions"} {
		if _, err := a.db.Exec(`DELETE FROM ` + table + ` WHERE expires_at <= ?`, time.Now().Unix()); err != nil {
			log.Printf("remove expired rows from %s: %v", table, err)
		}
	}
	if _, err := a.db.Exec(`INSERT INTO finly_oidc_transactions (token_hash, state, nonce, code_verifier, expires_at) VALUES (?, ?, ?, ?, ?)`,
		hashToken(token), state, nonce, verifier, time.Now().Add(transactionLifetime).Unix()); err != nil {
		log.Printf("store login transaction: %v", err)
		loginFailed(c, http.StatusInternalServerError, "Die Anmeldung konnte nicht gestartet werden.")
		return
	}
	a.setCookie(c, transactionCookie, token, "/auth", transactionLifetime)
	c.Redirect(http.StatusFound, target)
}

func (a *App) finishLogin(c *gin.Context) {
	c.Header("Cache-Control", "no-store")
	token, _ := c.Cookie(transactionCookie)
	a.clearCookie(c, transactionCookie, "/auth")
	var nonce, verifier string
	err := a.db.QueryRow(`DELETE FROM finly_oidc_transactions WHERE token_hash = ? AND state = ? AND expires_at > ? RETURNING nonce, code_verifier`,
		hashToken(token), c.Query("state"), time.Now().Unix()).Scan(&nonce, &verifier)
	if errors.Is(err, sql.ErrNoRows) {
		loginFailed(c, http.StatusBadRequest, "Die Anmeldung ist abgelaufen oder ungültig. Bitte starte sie erneut.")
		return
	}
	if err != nil {
		log.Printf("load login transaction: %v", err)
		loginFailed(c, http.StatusInternalServerError, "Die Anmeldung konnte nicht abgeschlossen werden.")
		return
	}
	issuer := c.Query("iss")
	if c.Query("error") != "" || c.Query("code") == "" || (issuer != "" && issuer != a.oidc.issuer) {
		loginFailed(c, http.StatusUnauthorized, "Die Anmeldung bei Pocket ID wurde abgebrochen oder abgelehnt.")
		return
	}
	identity, err := a.oidc.exchange(c.Request.Context(), c.Query("code"), nonce, verifier)
	if err != nil {
		log.Printf("finish login: %v", err)
		loginFailed(c, http.StatusUnauthorized, "Pocket ID konnte die Anmeldung nicht bestätigen. Bitte versuche es erneut.")
		return
	}

	var key string
	err = a.db.QueryRow(`SELECT username_key FROM finly_users WHERE issuer = ? AND subject = ?`, identity.Issuer, identity.Subject).Scan(&key)
	if err == nil {
		a.completeLogin(c, a.startSession(c, a.db, key))
		return
	}
	if !errors.Is(err, sql.ErrNoRows) {
		a.completeLogin(c, err)
		return
	}

	a.completeLogin(c, a.withTx(func(tx *sql.Tx) error {
		key, err := createAccount(tx, identity)
		if err != nil {
			return err
		}
		return a.startSession(c, tx, key)
	}))
}

func (a *App) completeLogin(c *gin.Context, err error) {
	if err != nil {
		log.Printf("complete login: %v", err)
		loginFailed(c, http.StatusInternalServerError, "Die Anmeldung konnte nicht abgeschlossen werden.")
		return
	}
	c.Redirect(http.StatusSeeOther, "/")
}

// createAccount adds an account named after the Pocket ID user. A numeric
// suffix resolves names already taken by another account.
func createAccount(tx *sql.Tx, identity oidcIdentity) (string, error) {
	jwtSecret := make([]byte, 32)
	rand.Read(jwtSecret)
	username, key := "", ""
	for attempt := 1; attempt <= 100; attempt++ {
		username = identity.Username
		if attempt > 1 {
			username = fmt.Sprintf("%s-%d", identity.Username, attempt)
		}
		key = strings.ToLower(username)
		result, err := tx.Exec(`INSERT INTO finly_users (username_key, username, issuer, subject) VALUES (?, ?, ?, ?) ON CONFLICT (username_key) DO NOTHING`, key, username, identity.Issuer, identity.Subject)
		if err != nil {
			return "", err
		}
		rows, err := result.RowsAffected()
		if err != nil {
			return "", err
		}
		if rows == 1 {
			break
		}
		key = ""
	}
	if key == "" {
		return "", errors.New("no free username found")
	}

	state := Store{
		Months: make(map[string]MonthData), FixedCosts: []FixedCost{},
		Auth: &AuthConfig{Username: username, JWTSecret: base64.RawStdEncoding.EncodeToString(jwtSecret)},
	}
	contents, err := json.Marshal(state)
	if err != nil {
		return "", err
	}
	if _, err := tx.Exec(`INSERT INTO finly_tenant_state (username_key, payload) VALUES (?, ?)`, key, string(contents)); err != nil {
		return "", err
	}
	return key, nil
}

func (a *App) withTx(run func(*sql.Tx) error) error {
	tx, err := a.db.Begin()
	if err != nil {
		return err
	}
	defer tx.Rollback()
	if err := run(tx); err != nil {
		return err
	}
	return tx.Commit()
}

type execer interface {
	Exec(query string, args ...any) (sql.Result, error)
}

// startSession replaces the browser's current session. Only the token hash is
// stored, so database contents cannot be used to sign in.
func (a *App) startSession(c *gin.Context, db execer, key string) error {
	if previous, err := c.Cookie(sessionCookie); err == nil {
		if _, err := db.Exec(`DELETE FROM finly_sessions WHERE token_hash = ?`, hashToken(previous)); err != nil {
			return err
		}
	}
	token := randomToken()
	if _, err := db.Exec(`INSERT INTO finly_sessions (token_hash, username_key, expires_at) VALUES (?, ?, ?)`, hashToken(token), key, time.Now().Add(sessionLifetime).Unix()); err != nil {
		return err
	}
	a.setCookie(c, sessionCookie, token, "/", sessionLifetime)
	return nil
}

func (a *App) sessionAccount(c *gin.Context) string {
	token, err := c.Cookie(sessionCookie)
	if err != nil {
		return ""
	}
	var key string
	if err := a.db.QueryRow(`SELECT username_key FROM finly_sessions WHERE token_hash = ? AND expires_at > ?`, hashToken(token), time.Now().Unix()).Scan(&key); err != nil {
		if !errors.Is(err, sql.ErrNoRows) {
			log.Printf("load session: %v", err)
		}
		return ""
	}
	return key
}

func (a *App) logout(c *gin.Context) {
	if token, err := c.Cookie(sessionCookie); err == nil {
		if _, err := a.db.Exec(`DELETE FROM finly_sessions WHERE token_hash = ?`, hashToken(token)); err != nil {
			log.Printf("revoke session: %v", err)
			c.String(http.StatusInternalServerError, "Abmeldung fehlgeschlagen.")
			return
		}
	}
	a.clearCookie(c, sessionCookie, "/")
	c.Redirect(http.StatusSeeOther, "/login")
}
