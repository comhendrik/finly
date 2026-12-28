package backend

import (
	"encoding/json"
	"errors"
	"io"
	"net/http"
	"strings"
	"time"

	"finly/backend/services"
	"github.com/gin-gonic/gin"
)

// createExpenseRequest accepts a month, budget and category for compatibility
// with the documented format, but ignores them.
type createExpenseRequest struct {
	Month    string `json:"month"`
	BudgetID string `json:"budget_id,omitempty"`
	Name     string `json:"name"`
	Amount   string `json:"amount"`
	Date     string `json:"date,omitempty"`
	Category string `json:"category,omitempty"`
}

func filterAmountText(raw string) string {
	var filtered strings.Builder
	filtered.Grow(len(raw))
	for _, char := range raw {
		if (char >= '0' && char <= '9') || char == ',' {
			filtered.WriteRune(char)
		}
	}
	return filtered.String()
}

func (a *App) apiCreateExpense(c *gin.Context) {
	c.Header("Cache-Control", "no-store")
	decoder := json.NewDecoder(c.Request.Body)
	decoder.DisallowUnknownFields()
	var request createExpenseRequest
	if err := decoder.Decode(&request); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid JSON body"})
		return
	}
	if err := decoder.Decode(&struct{}{}); !errors.Is(err, io.EOF) {
		c.JSON(http.StatusBadRequest, gin.H{"error": "request must contain one JSON object"})
		return
	}
	request.Amount = filterAmountText(request.Amount)
	amount := parseAmount(request.Amount)
	if strings.TrimSpace(request.Name) == "" || amount <= 0 {
		c.JSON(http.StatusBadRequest, gin.H{"error": "name and a positive amount are required"})
		return
	}
	if request.Date != "" {
		date, err := time.Parse("2006-01-02", request.Date)
		if err != nil || date.Format("2006-01-02") != request.Date {
			c.JSON(http.StatusBadRequest, gin.H{"error": "date must use YYYY-MM-DD"})
			return
		}
	}
	var expense Expense
	var month string
	err := a.change(func(state *Store) (err error) {
		month = state.ActiveMonth
		expense, err = services.CreateExpense(state, services.ExpenseInput{
			Name: request.Name, Amount: amount, Date: request.Date, Category: services.MappedCategory(state, request.Name),
		})
		return err
	})
	if errors.Is(err, services.ErrInvalidExpense) {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid expense data"})
		return
	}
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "could not save expense"})
		return
	}
	typeName := "standard"
	if expense.Category != "" {
		typeName = "category"
	}
	c.JSON(http.StatusCreated, gin.H{"id": expense.ID, "month": month, "type": typeName, "expense": expense})
}

func (a *App) createAPIKey(c *gin.Context) {
	a.authMu.RLock()
	username := a.authUsername
	a.authMu.RUnlock()
	token, hash, err := a.signJWT(username, time.Now())
	if err != nil {
		c.String(http.StatusInternalServerError, "API-Key konnte nicht erstellt werden.")
		return
	}
	createdAt := time.Now().UTC().Format(time.RFC3339)
	if err := a.storeAPIKey(hash, createdAt); err != nil {
		c.String(http.StatusInternalServerError, "API-Key konnte nicht gespeichert werden.")
		return
	}
	c.Header("Cache-Control", "no-store, private")
	c.Header("Pragma", "no-cache")
	c.Header("Referrer-Policy", "no-referrer")
	a.mu.Lock()
	appearance := services.ReadAppearance(a.data.Appearance)
	a.mu.Unlock()
	c.HTML(http.StatusOK, "api_key_created.html", gin.H{"Appearance": appearance, "Token": token, "ExpiresAt": time.Now().AddDate(1, 0, 0).UTC().Format(time.RFC3339)})
}

func (a *App) revokeAPIKey(c *gin.Context) {
	if err := a.storeAPIKey("", ""); err != nil {
		c.String(http.StatusInternalServerError, "API-Key konnte nicht entfernt werden.")
		return
	}
	c.Redirect(http.StatusSeeOther, "/?tab=settings&saved=API-Key+entfernt")
}

func (a *App) storeAPIKey(hash, createdAt string) error {
	err := a.change(func(state *Store) error {
		state.Auth.APIKeyHash, state.Auth.APIKeyCreatedAt = hash, createdAt
		return nil
	})
	if err != nil {
		return err
	}
	a.authMu.Lock()
	defer a.authMu.Unlock()
	a.apiKeyHash, a.apiKeyCreatedAt = hash, createdAt
	return nil
}
