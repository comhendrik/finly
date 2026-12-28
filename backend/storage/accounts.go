package storage

import (
	"database/sql"
	"encoding/json"
	"errors"
	"fmt"
	"strings"

	"finly/backend/domain"
	"github.com/comhendrik/appkit/auth"
)

// Account is an account with all of its data.
type Account struct {
	Key, Username string
	State         domain.Store
}

func (d *DB) LoadAccount(username string) (*Account, error) {
	account := &Account{Key: strings.ToLower(username)}
	var contents []byte
	err := d.db.QueryRow(`SELECT u.username, s.payload FROM finly_users u JOIN finly_tenant_state s USING (username_key) WHERE u.username_key = ?`, account.Key).Scan(&account.Username, &contents)
	if err != nil {
		return nil, notFound(err)
	}
	if err := json.Unmarshal(contents, &account.State); err != nil {
		return nil, fmt.Errorf("decode account data: %w", err)
	}
	if account.State.Auth == nil {
		return nil, errors.New("account has no authentication data")
	}
	if account.State.Months == nil {
		account.State.Months = make(map[string]domain.MonthData)
	}
	return account, nil
}

func (d *DB) SaveAccount(account *Account) error {
	contents, err := json.Marshal(account.State)
	if err != nil {
		return err
	}
	if _, err := d.db.Exec(`UPDATE finly_tenant_state SET payload = ? WHERE username_key = ?`, string(contents), account.Key); err != nil {
		return fmt.Errorf("write account data: %w", err)
	}
	return nil
}

// DeleteAccount removes an account with its data and sessions.
func (d *DB) DeleteAccount(key string) error {
	_, err := d.db.Exec(`DELETE FROM finly_users WHERE username_key = ?`, key)
	return err
}

// createAccount adds an account named after the Pocket ID user. A numeric
// suffix resolves names already taken by another account.
func createAccount(tx *sql.Tx, identity auth.Identity, state domain.Store) (string, error) {
	contents, err := json.Marshal(state)
	if err != nil {
		return "", err
	}
	for attempt := 1; attempt <= 100; attempt++ {
		username := identity.Username
		if attempt > 1 {
			username = fmt.Sprintf("%s-%d", identity.Username, attempt)
		}
		key := strings.ToLower(username)
		result, err := tx.Exec(`INSERT INTO finly_users (username_key, username, issuer, subject) VALUES (?, ?, ?, ?) ON CONFLICT (username_key) DO NOTHING`, key, username, identity.Issuer, identity.Subject)
		if err != nil {
			return "", err
		}
		rows, err := result.RowsAffected()
		if err != nil {
			return "", err
		}
		if rows == 0 {
			continue
		}
		_, err = tx.Exec(`INSERT INTO finly_tenant_state (username_key, payload) VALUES (?, ?)`, key, string(contents))
		return key, err
	}
	return "", errors.New("no free username found")
}
