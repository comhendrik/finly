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

	"github.com/gin-gonic/gin"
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

// account is the signed-in account of a single request.
type account struct {
	Key, Username string
	State         Store
	jwtSecret     []byte
}

func (a *App) loadAccount(username string) (*account, error) {
	loaded := &account{Key: strings.ToLower(username)}
	var contents []byte
	err := a.db.QueryRow(`SELECT u.username, s.payload FROM finly_users u JOIN finly_tenant_state s USING (username_key) WHERE u.username_key = ?`, loaded.Key).Scan(&loaded.Username, &contents)
	if err != nil {
		return nil, err
	}
	if err := json.Unmarshal(contents, &loaded.State); err != nil {
		return nil, fmt.Errorf("decode account data: %w", err)
	}
	if loaded.State.Auth == nil {
		return nil, errors.New("account has no authentication data")
	}
	if loaded.State.Months == nil {
		loaded.State.Months = make(map[string]MonthData)
	}
	loaded.jwtSecret, err = base64.RawStdEncoding.DecodeString(loaded.State.Auth.JWTSecret)
	if err != nil || len(loaded.jwtSecret) != 32 {
		return nil, errors.New("invalid API token key")
	}
	return loaded, nil
}

func (a *App) saveAccount(changed *account) error {
	contents, err := json.Marshal(changed.State)
	if err != nil {
		return err
	}
	if _, err := a.db.Exec(`UPDATE finly_tenant_state SET payload = ? WHERE username_key = ?`, string(contents), changed.Key); err != nil {
		return fmt.Errorf("write account data: %w", err)
	}
	return nil
}

const accountContextKey = "account"

// currentAccount returns the account that authMiddleware loaded for the request.
func currentAccount(c *gin.Context) *account {
	return c.MustGet(accountContextKey).(*account)
}

// change applies a change to the account of the request and saves it. A failed
// change needs no rollback, because every request loads the account again.
func (a *App) change(c *gin.Context, apply func(*Store) error) error {
	current := currentAccount(c)
	if err := apply(&current.State); err != nil {
		return err
	}
	return a.saveAccount(current)
}
