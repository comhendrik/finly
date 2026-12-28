// Package storage keeps accounts, sessions and started logins in SQLite.
package storage

import (
	"context"
	"database/sql"
	"fmt"
	"net/url"
	"os"
	"path/filepath"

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

type DB struct {
	db *sql.DB
}

// Open opens the SQLite file and creates it and its tables if necessary.
func Open(path string) (*DB, error) {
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
	if _, err := db.Exec(schema); err != nil {
		db.Close()
		return nil, fmt.Errorf("create tables: %w", err)
	}
	return &DB{db: db}, nil
}

func (d *DB) Close() error { return d.db.Close() }

func (d *DB) Ping(ctx context.Context) error { return d.db.PingContext(ctx) }
