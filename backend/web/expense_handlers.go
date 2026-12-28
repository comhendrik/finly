package web

import (
	"errors"
	"net/http"
	"strings"

	"finly/backend/domain"
	"finly/backend/services"
	"github.com/gin-gonic/gin"
)

func expenseFromForm(c *gin.Context) services.ExpenseInput {
	return services.ExpenseInput{Name: c.PostForm("name"), Amount: parseAmount(c.PostForm("amount")), Date: c.PostForm("date"), Category: c.PostForm("category")}
}

func (s *Server) addExpense(c *gin.Context) {
	input := expenseFromForm(c)
	if strings.TrimSpace(input.Name) == "" || input.Amount <= 0 {
		redirectAfterSave(c)
		return
	}
	finishExpenseChange(c, s.change(c, func(state *domain.Store) error {
		_, err := services.CreateExpense(state, input)
		return err
	}))
}

func (s *Server) updateExpense(c *gin.Context) {
	finishExpenseChange(c, s.change(c, func(state *domain.Store) error {
		return services.UpdateExpense(state, c.Param("id"), expenseFromForm(c))
	}))
}

func (s *Server) deleteExpense(c *gin.Context) {
	finishExpenseChange(c, s.change(c, func(state *domain.Store) error {
		services.DeleteExpense(state, c.Param("id"))
		return nil
	}))
}

func finishExpenseChange(c *gin.Context, err error) {
	switch {
	case errors.Is(err, services.ErrInvalidExpense):
		c.String(http.StatusBadRequest, "Bitte gib eine Bezeichnung, einen positiven Betrag und ein gültiges Datum an.")
	case errors.Is(err, services.ErrExpenseNotFound):
		c.String(http.StatusNotFound, "Ausgabe nicht gefunden.")
	case errors.Is(err, services.ErrCategoryNotFound):
		c.String(http.StatusBadRequest, "Diese Kategorie gibt es im aktiven Monat nicht.")
	case err != nil:
		c.String(http.StatusInternalServerError, "Ausgabe konnte nicht gespeichert werden.")
	default:
		redirectAfterSave(c)
	}
}
