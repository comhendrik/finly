package web

import (
	"errors"
	"net/http"
	"net/url"

	"finly/backend/domain"
	"finly/backend/services"
	"github.com/gin-gonic/gin"
)

func (s *Server) closeMonth(c *gin.Context) {
	month, next := c.PostForm("month"), c.PostForm("next")
	input := services.ClosingInput{Month: month, Next: next, Remaining: parseAmount(c.PostForm("remaining")), Action: c.PostForm("action")}
	categories := c.PostFormArray("expense_category")
	for i, id := range c.PostFormArray("expense_id") {
		if i < len(categories) {
			input.Categories = append(input.Categories, services.ExpenseCategory{ExpenseID: id, Category: categories[i]})
		}
	}
	err := s.change(c, func(state *domain.Store) error { return services.CloseMonth(state, input) })
	switch {
	case errors.Is(err, services.ErrNotClosable):
		// Probably sent twice: the month is already closed.
		c.Redirect(http.StatusSeeOther, "/")
	case errors.Is(err, services.ErrBalanceChanged):
		// An expense arrived in the meantime, for example through the API.
		c.Redirect(http.StatusSeeOther, "/?tab=closing&next="+next+"&saved="+url.QueryEscape("Der Monat hat sich inzwischen geändert. Bitte prüfe die neue Bilanz."))
	case errors.Is(err, services.ErrInvalidAction):
		c.String(http.StatusBadRequest, "Bitte wähle, was mit dem Rest passieren soll.")
	case err != nil:
		c.String(http.StatusInternalServerError, "Der Monat konnte nicht abgeschlossen werden.")
	default:
		message := periodLabel(month) + " ist abgeschlossen. Aktiver Monat ist jetzt " + periodLabel(next) + "."
		c.Redirect(http.StatusSeeOther, "/?saved="+url.QueryEscape(message))
	}
}
