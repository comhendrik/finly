package backend

import (
	"database/sql"
	"encoding/base64"
	"encoding/json"
	"errors"
	"fmt"
	"net/url"
	"os"
	"path/filepath"
	"strings"

	_ "modernc.org/sqlite"
)

// expires_at columns hold Unix seconds.
const schema = `
CREATE TABLE IF NOT EXISTS finly_users (
	username_key TEXT PRIMARY KEY,
	username TEXT NOT NULL,
	issuer TEXT NOT NULL,
	subject TEXT NOT NULL
) STRICT;
CREATE UNIQUE INDEX IF NOT EXISTS finly_users_identity ON finly_users (issuer, subject);
CREATE TABLE IF NOT EXISTS finly_tenant_state (
	username_key TEXT PRIMARY KEY REFERENCES finly_users(username_key) ON DELETE CASCADE,
	payload TEXT NOT NULL
) STRICT;
CREATE TABLE IF NOT EXISTS finly_sessions (
	token_hash TEXT PRIMARY KEY,
	username_key TEXT NOT NULL REFERENCES finly_users(username_key) ON DELETE CASCADE,
	expires_at INTEGER NOT NULL
) STRICT;
CREATE TABLE IF NOT EXISTS finly_oidc_transactions (
	token_hash TEXT PRIMARY KEY,
	state TEXT NOT NULL,
	nonce TEXT NOT NULL,
	code_verifier TEXT NOT NULL,
	expires_at INTEGER NOT NULL
) STRICT;`

// openDatabase opens the SQLite file and creates it if necessary.
func openDatabase(path string) (*sql.DB, error) {
	if err := os.MkdirAll(filepath.Dir(path), 0o700); err != nil {
		return nil, err
	}
	// Transactions take the write lock immediately, so a read followed by a
	// write inside one transaction cannot fail with SQLITE_BUSY.
	options := url.Values{
		"_txlock": {"immediate"},
		"_pragma": {"busy_timeout(5000)", "journal_mode(WAL)", "foreign_keys(1)", "synchronous(NORMAL)"},
	}
	db, err := sql.Open("sqlite", (&url.URL{Scheme: "file", Opaque: (&url.URL{Path: path}).EscapedPath(), RawQuery: options.Encode()}).String())
	if err != nil {
		return nil, err
	}
	db.SetMaxOpenConns(8)
	if err := db.Ping(); err != nil {
		db.Close()
		return nil, err
	}
	return db, nil
}

// load creates the tables.
func (a *App) load() error {
	if _, err := a.db.Exec(schema); err != nil {
		return fmt.Errorf("create tables: %w", err)
	}
	return nil
}

func (a *App) loadTenant(username string) error {
	var contents []byte
	var canonical string
	err := a.db.QueryRow(`SELECT u.username, s.payload FROM finly_users u JOIN finly_tenant_state s USING (username_key) WHERE u.username_key = ?`, strings.ToLower(username)).Scan(&canonical, &contents)
	if err != nil {
		return err
	}
	var state Store
	if err := json.Unmarshal(contents, &state); err != nil {
		return fmt.Errorf("decode tenant state: %w", err)
	}
	if state.Auth == nil {
		return errors.New("invalid tenant authentication data")
	}
	if state.Months == nil {
		state.Months = make(map[string]MonthData)
	}
	jwtSecret, err := base64.RawStdEncoding.DecodeString(state.Auth.JWTSecret)
	if err != nil || len(jwtSecret) != 32 {
		return errors.New("invalid API token key")
	}
	a.data, a.currentTenant = state, strings.ToLower(canonical)
	a.authMu.Lock()
	a.authUsername, a.jwtSecret = canonical, jwtSecret
	a.apiKeyHash, a.apiKeyCreatedAt = state.Auth.APIKeyHash, state.Auth.APIKeyCreatedAt
	a.authMu.Unlock()
	return nil
}

// change applies a change to the data of the current account and saves it. A
// failed change needs no rollback, because every request loads the data again.
func (a *App) change(apply func(*Store) error) error {
	a.mu.Lock()
	defer a.mu.Unlock()
	if err := apply(&a.data); err != nil {
		return err
	}
	return a.saveLocked()
}

// saveLocked persists the application state as a single JSON row. Callers
// serialize writes with a.mu.
func (a *App) saveLocked() error {
	if a.currentTenant == "" {
		return errors.New("no tenant is selected")
	}
	contents, err := json.Marshal(a.data)
	if err != nil {
		return err
	}
	_, err = a.db.Exec(`UPDATE finly_tenant_state SET payload = ? WHERE username_key = ?`, string(contents), a.currentTenant)
	if err != nil {
		return fmt.Errorf("write state: %w", err)
	}
	return nil
}
