package storage

import (
	"database/sql"
	"errors"
	"time"

	"finly/backend/domain"
	"github.com/comhendrik/appkit/auth"
)

// ErrNotFound means that an account does not exist.
var ErrNotFound = errors.New("not found")

// Sessions returns the sessions of the accounts. newState creates the data of a new account.
func (d *DB) Sessions(newState func() domain.Store) *auth.Sessions {
	return &auth.Sessions{
		DB: d.db, LoginTable: "finly_oidc_transactions", SessionTable: "finly_sessions", AccountColumn: "username_key",
		Lifetime: 12 * time.Hour,
		Account: func(tx *sql.Tx, identity auth.Identity) (key string, err error) {
			err = tx.QueryRow(`SELECT username_key FROM finly_users WHERE issuer = ? AND subject = ?`, identity.Issuer, identity.Subject).Scan(&key)
			if errors.Is(err, sql.ErrNoRows) {
				return createAccount(tx, identity, newState())
			}
			return key, err
		},
	}
}

func notFound(err error) error {
	if errors.Is(err, sql.ErrNoRows) {
		return ErrNotFound
	}
	return err
}
