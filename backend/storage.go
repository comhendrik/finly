package backend

import (
	"crypto/rand"
	"database/sql"
	"encoding/base64"
	"encoding/json"
	"errors"
	"fmt"
	"net/url"
	"os"
	"path/filepath"
	"strings"
	"time"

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
	activeMonth := normalizeActiveMonth(state.ActiveMonth)
	needsMigration := state.ActiveMonth != activeMonth
	state.ActiveMonth = activeMonth
	state.APIMappings, needsMigration = normalizeAPIMappings(state.APIMappings, needsMigration)
	if state.FixedCosts == nil {
		state.FixedCosts = []FixedCost{}
	}
	jwtSecret, jwtErr := base64.RawStdEncoding.DecodeString(state.Auth.JWTSecret)
	if state.Auth.JWTSecret == "" {
		jwtSecret = make([]byte, 32)
		if _, err := rand.Read(jwtSecret); err != nil {
			return err
		}
		state.Auth.JWTSecret = base64.RawStdEncoding.EncodeToString(jwtSecret)
	} else if jwtErr != nil || len(jwtSecret) != 32 {
		return errors.New("invalid API token key")
	}
	a.data, a.currentTenant = state, strings.ToLower(canonical)
	a.authMu.Lock()
	a.authUsername, a.jwtSecret = canonical, jwtSecret
	a.apiKeyHash, a.apiKeyCreatedAt = state.Auth.APIKeyHash, state.Auth.APIKeyCreatedAt
	a.authMu.Unlock()
	if state.Auth.JWTSecret != "" && jwtErr == nil && !needsMigration {
		return nil
	}
	return a.saveLocked()
}

func normalizeActiveMonth(raw string) string {
	if month, err := time.Parse("2006-01", raw); err == nil && month.Format("2006-01") == raw {
		return raw
	}
	return time.Now().Format("2006-01")
}

func normalizeAPIMappings(raw []APIMapping, changed bool) ([]APIMapping, bool) {
	if raw == nil {
		return raw, changed
	}
	mappings := make([]APIMapping, 0, len(raw))
	categoryIndexes := make(map[string]int)
	seenNames := make(map[string]bool)
	for _, mapping := range raw {
		names := append([]string{}, mapping.Names...)
		if mapping.LegacyName != "" {
			names = append(names, mapping.LegacyName)
			changed = true
		}
		category := strings.TrimSpace(mapping.Category)
		if category != mapping.Category {
			changed = true
		}
		if category == "" {
			changed = true
			continue
		}
		key := strings.ToLower(category)
		index, exists := categoryIndexes[key]
		if exists {
			changed = true
		} else {
			mapping.Category = category
			mapping.Names = []string{}
			mapping.LegacyName = ""
			index = len(mappings)
			categoryIndexes[key] = index
			mappings = append(mappings, mapping)
		}
		for _, name := range names {
			trimmedName := strings.TrimSpace(name)
			if trimmedName != name {
				changed = true
			}
			name = trimmedName
			nameKey := strings.ToLower(name)
			if name == "" || seenNames[nameKey] {
				changed = true
				continue
			}
			seenNames[nameKey] = true
			mappings[index].Names = append(mappings[index].Names, name)
		}
	}
	return mappings, changed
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

// defaultsForMonthLocked uses the nearest saved month as a starting point.
// The caller must hold a.mu.
func (a *App) defaultsForMonthLocked(monthKey string) (float64, []FixedCost) {
	target := parseMonth(monthKey)
	var previous, following MonthData
	var previousDate, followingDate time.Time
	var hasPrevious, hasFollowing bool
	for key, month := range a.data.Months {
		if !month.Initialized {
			continue
		}
		date, err := time.Parse("2006-01", key)
		if err != nil {
			continue
		}
		if !date.After(target) && (!hasPrevious || date.After(previousDate)) {
			previous, previousDate, hasPrevious = month, date, true
		}
		if date.After(target) && (!hasFollowing || date.Before(followingDate)) {
			following, followingDate, hasFollowing = month, date, true
		}
	}
	if hasPrevious {
		return previous.Income, append([]FixedCost{}, previous.FixedCosts...)
	}
	if hasFollowing {
		return following.Income, append([]FixedCost{}, following.FixedCosts...)
	}
	return a.data.Income, append([]FixedCost{}, a.data.FixedCosts...)
}

// monthDataLocked returns a writable month snapshot. The caller must hold a.mu.
func (a *App) monthDataLocked(rawMonth string) (string, MonthData) {
	if strings.TrimSpace(rawMonth) == "" {
		rawMonth = a.data.ActiveMonth
	}
	key := parseMonth(rawMonth).Format("2006-01")
	month := a.data.Months[key]
	if !month.Initialized {
		month.Income, month.FixedCosts = a.defaultsForMonthLocked(key)
		month.Initialized = true
	}
	if month.Budgets == nil {
		month.Budgets = []Budget{}
	}
	if month.StandardExpenses == nil {
		month.StandardExpenses = []Expense{}
	}
	return key, month
}
