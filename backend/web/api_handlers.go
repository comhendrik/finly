package web

import (
	"encoding/json"
	"errors"
	"io"
	"net/http"
	"strings"
	"time"

	"finly/backend/auth"
	"finly/backend/domain"
	"finly/backend/services"
	"github.com/comhendrik/appkit/ui"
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

func (s *Server) apiCreateExpense(c *gin.Context) {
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
	var expense domain.Expense
	var month string
	err := s.change(c, func(state *domain.Store) (err error) {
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

func (s *Server) createAPIKey(c *gin.Context) {
	current := currentAccount(c)
	token, hash, err := auth.CreateToken(current.Username, current.State.Auth, time.Now())
	if err != nil {
		c.String(http.StatusInternalServerError, "API-Key konnte nicht erstellt werden.")
		return
	}
	createdAt := time.Now().UTC().Format(time.RFC3339)
	if err := s.storeAPIKey(c, hash, createdAt); err != nil {
		c.String(http.StatusInternalServerError, "API-Key konnte nicht gespeichert werden.")
		return
	}
	c.Header("Cache-Control", "no-store, private")
	c.Header("Pragma", "no-cache")
	c.Header("Referrer-Policy", "no-referrer")
	appearance := ui.Appearance(current.State.Appearance).OrDefault()
	c.HTML(http.StatusOK, "api_key_created.html", gin.H{"Appearance": appearance, "Token": token, "ExpiresAt": time.Now().AddDate(1, 0, 0).UTC().Format(time.RFC3339)})
}

func (s *Server) revokeAPIKey(c *gin.Context) {
	if err := s.storeAPIKey(c, "", ""); err != nil {
		c.String(http.StatusInternalServerError, "API-Key konnte nicht entfernt werden.")
		return
	}
	c.Redirect(http.StatusSeeOther, "/?tab=settings&saved=API-Key+entfernt")
}

func (s *Server) storeAPIKey(c *gin.Context, hash, createdAt string) error {
	return s.change(c, func(state *domain.Store) error {
		state.Auth.APIKeyHash, state.Auth.APIKeyCreatedAt = hash, createdAt
		return nil
	})
}
