package storage

import (
	"crypto/rand"
	"crypto/sha256"
	"database/sql"
	"encoding/base64"
	"encoding/hex"
	"errors"
	"fmt"
	"time"

	"finly/backend/domain"
)

// ErrNotFound means that a token is unknown or has expired.
var ErrNotFound = errors.New("not found")

// Login holds the secrets of a login that was started but not finished.
type Login struct {
	State, Nonce, Verifier string
}

// NewToken returns a random value for cookies and logins.
func NewToken() string {
	value := make([]byte, 32)
	rand.Read(value) // never fails since Go 1.24
	return base64.RawURLEncoding.EncodeToString(value)
}

// Only token hashes are stored, so database contents cannot be used to sign in.
func hashToken(token string) string {
	digest := sha256.Sum256([]byte(token))
	return hex.EncodeToString(digest[:])
}

// StartLogin stores a login and returns the token that belongs to it.
func (d *DB) StartLogin(login Login, lifetime time.Duration) (string, error) {
	token := NewToken()
	_, err := d.db.Exec(`INSERT INTO finly_oidc_transactions (token_hash, state, nonce, code_verifier, expires_at) VALUES (?, ?, ?, ?, ?)`,
		hashToken(token), login.State, login.Nonce, login.Verifier, time.Now().Add(lifetime).Unix())
	return token, err
}

// TakeLogin returns a started login and removes it, so it works only once.
func (d *DB) TakeLogin(token, state string) (Login, error) {
	login := Login{State: state}
	err := d.db.QueryRow(`DELETE FROM finly_oidc_transactions WHERE token_hash = ? AND state = ? AND expires_at > ? RETURNING nonce, code_verifier`,
		hashToken(token), state, time.Now().Unix()).Scan(&login.Nonce, &login.Verifier)
	return login, notFound(err)
}

// DeleteExpired removes expired logins and sessions.
func (d *DB) DeleteExpired() error {
	for _, table := range []string{"finly_oidc_transactions", "finly_sessions"} {
		if _, err := d.db.Exec(`DELETE FROM `+table+` WHERE expires_at <= ?`, time.Now().Unix()); err != nil {
			return fmt.Errorf("remove expired rows from %s: %w", table, err)
		}
	}
	return nil
}

// SignIn starts a session for the account of an identity and returns its token.
// An unknown identity gets a new account with the given state. The previous
// session of the browser ends.
func (d *DB) SignIn(identity domain.Identity, newState domain.Store, previousToken string, lifetime time.Duration) (string, error) {
	tx, err := d.db.Begin()
	if err != nil {
		return "", err
	}
	defer tx.Rollback()
	var key string
	err = tx.QueryRow(`SELECT username_key FROM finly_users WHERE issuer = ? AND subject = ?`, identity.Issuer, identity.Subject).Scan(&key)
	if errors.Is(err, sql.ErrNoRows) {
		key, err = createAccount(tx, identity, newState)
	}
	if err != nil {
		return "", err
	}
	if _, err := tx.Exec(`DELETE FROM finly_sessions WHERE token_hash = ?`, hashToken(previousToken)); err != nil {
		return "", err
	}
	token := NewToken()
	if _, err := tx.Exec(`INSERT INTO finly_sessions (token_hash, username_key, expires_at) VALUES (?, ?, ?)`, hashToken(token), key, time.Now().Add(lifetime).Unix()); err != nil {
		return "", err
	}
	return token, tx.Commit()
}

// SessionAccount returns the key of the account that a session belongs to.
func (d *DB) SessionAccount(token string) (string, error) {
	var key string
	err := d.db.QueryRow(`SELECT username_key FROM finly_sessions WHERE token_hash = ? AND expires_at > ?`, hashToken(token), time.Now().Unix()).Scan(&key)
	return key, notFound(err)
}

func (d *DB) DeleteSession(token string) error {
	_, err := d.db.Exec(`DELETE FROM finly_sessions WHERE token_hash = ?`, hashToken(token))
	return err
}

func notFound(err error) error {
	if errors.Is(err, sql.ErrNoRows) {
		return ErrNotFound
	}
	return err
}
