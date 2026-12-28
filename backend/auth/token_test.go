package auth

import (
	"strings"
	"testing"
	"time"
)

func TestAPITokens(t *testing.T) {
	config := NewConfig()
	create := func(created time.Time) string {
		t.Helper()
		token, hash, err := CreateToken("anna", config, created)
		if err != nil {
			t.Fatal(err)
		}
		config.APIKeyHash = hash
		return token
	}
	old := create(time.Now())
	token := create(time.Now())
	if !ValidToken(token, "anna", config) || TokenUsername(token) != "anna" {
		t.Fatal("current token rejected")
	}
	header, rest, _ := strings.Cut(token, ".")
	for name, valid := range map[string]bool{
		"replaced token":    ValidToken(old, "anna", config),
		"other account":     ValidToken(token, "ben", config),
		"other secret":      ValidToken(token, "anna", NewConfig()),
		"changed signature": ValidToken(header+"."+rest+"AAAA", "anna", config),
		"empty token":       ValidToken("", "anna", config),
		"expired token":     ValidToken(create(time.Now().AddDate(-1, 0, -1)), "anna", config),
	} {
		if valid {
			t.Errorf("%s accepted", name)
		}
	}
}
