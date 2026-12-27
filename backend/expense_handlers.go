package backend

import (
	"errors"
	"math"
	"slices"
	"strings"
	"time"

	"github.com/gin-gonic/gin"
)

func (a *App) addBudgetExpense(c *gin.Context) {
	name := strings.TrimSpace(c.PostForm("name"))
	amount := parseAmount(c.PostForm("amount"))
	category := strings.TrimSpace(c.PostForm("category"))
	if name == "" || amount <= 0 {
		a.redirectAfterSave(c)
		return
	}
	_, _, err := a.CreateExpense(CreateExpenseInput{Month: c.PostForm("month"), BudgetID: c.Param("id"), Name: name, Amount: amount, Date: strings.TrimSpace(c.PostForm("date")), Category: category})
	if err != nil && !errors.Is(err, errBudgetNotFound) && !errors.Is(err, errInvalidExpense) {
		c.String(500, "Ausgabe konnte nicht gespeichert werden.")
		return
	}
	a.redirectAfterSave(c)
}

func (a *App) deleteBudgetExpense(c *gin.Context) {
	a.mu.Lock()
	monthKey, month := a.monthDataLocked(a.data.ActiveMonth)

	for i := range month.Budgets {
		budget := &month.Budgets[i]
		if budget.ID != c.Param("id") {
			continue
		}
		budget.Expenses = withoutExpense(budget.Expenses, c.Param("expenseID"))
		break
	}

	a.saveMonthAndRedirect(c, monthKey, month)
}

func (a *App) addStandardExpense(c *gin.Context) {
	name := strings.TrimSpace(c.PostForm("name"))
	amount := parseAmount(c.PostForm("amount"))
	category := strings.TrimSpace(c.PostForm("category"))
	if name == "" || amount <= 0 {
		a.redirectAfterSave(c)
		return
	}

	_, _, err := a.CreateExpense(CreateExpenseInput{Month: c.PostForm("month"), Name: name, Amount: amount, Date: strings.TrimSpace(c.PostForm("date")), Category: category})
	if err != nil && !errors.Is(err, errInvalidExpense) {
		c.String(500, "Ausgabe konnte nicht gespeichert werden.")
		return
	}
	a.redirectAfterSave(c)
}

func (a *App) deleteStandardExpense(c *gin.Context) {
	a.mu.Lock()
	monthKey, month := a.monthDataLocked(a.data.ActiveMonth)
	month.StandardExpenses = withoutExpense(month.StandardExpenses, c.Param("id"))

	a.saveMonthAndRedirect(c, monthKey, month)
}

func (a *App) deleteExpense(c *gin.Context) {
	a.mu.Lock()
	monthKey, month := a.monthDataLocked(a.data.ActiveMonth)
	id := c.Param("id")
	for i := range month.Budgets {
		month.Budgets[i].Expenses = withoutExpense(month.Budgets[i].Expenses, id)
	}
	month.StandardExpenses = withoutExpense(month.StandardExpenses, id)
	a.saveMonthAndRedirect(c, monthKey, month)
}

// updateExpense changes an expense of the active month and moves it when its
// category changed.
func (a *App) updateExpense(c *gin.Context) {
	name := strings.TrimSpace(c.PostForm("name"))
	amount := parseAmount(c.PostForm("amount"))
	date := strings.TrimSpace(c.PostForm("date"))
	if _, err := time.Parse("2006-01-02", date); err != nil || name == "" || !(amount > 0) || math.IsInf(amount, 0) {
		c.String(400, "Bitte gib eine Bezeichnung, einen positiven Betrag und ein gültiges Datum an.")
		return
	}

	a.mu.Lock()
	monthKey, month := a.monthDataLocked(a.data.ActiveMonth)
	source := findExpense(&month, c.Param("id"))
	if source == nil {
		a.mu.Unlock()
		c.String(404, "Ausgabe nicht gefunden.")
		return
	}
	target, category, ok := findCategory(&month, strings.TrimSpace(c.PostForm("category")))
	if !ok {
		a.mu.Unlock()
		c.String(400, "Diese Kategorie gibt es im aktiven Monat nicht.")
		return
	}

	expense := Expense{ID: c.Param("id"), Name: name, Amount: amount, Date: date, Category: category}
	if source == target {
		for i := range *source {
			if (*source)[i].ID == expense.ID {
				(*source)[i] = expense
			}
		}
	} else {
		*source = withoutExpense(*source, expense.ID)
		*target = append(*target, expense)
	}
	a.saveMonthAndRedirect(c, monthKey, month)
}

// findExpense returns the list that contains the expense, or nil.
func findExpense(month *MonthData, id string) *[]Expense {
	contains := func(expenses []Expense) bool {
		return slices.ContainsFunc(expenses, func(expense Expense) bool { return expense.ID == id })
	}
	for i := range month.Budgets {
		if contains(month.Budgets[i].Expenses) {
			return &month.Budgets[i].Expenses
		}
	}
	if contains(month.StandardExpenses) {
		return &month.StandardExpenses
	}
	return nil
}

// findCategory returns the list for new expenses of a category and the
// category's exact name. Standard expenses may carry a category without a budget.
func findCategory(month *MonthData, category string) (*[]Expense, string, bool) {
	if category == "" {
		return &month.StandardExpenses, "", true
	}
	for i := range month.Budgets {
		if name := categoryOr(month.Budgets[i].Category, month.Budgets[i].Name); strings.EqualFold(name, category) {
			return &month.Budgets[i].Expenses, name, true
		}
	}
	for _, expense := range month.StandardExpenses {
		if name := strings.TrimSpace(expense.Category); strings.EqualFold(name, category) {
			return &month.StandardExpenses, name, true
		}
	}
	return nil, "", false
}

func withoutExpense(expenses []Expense, id string) []Expense {
	remaining := make([]Expense, 0, len(expenses))
	for _, expense := range expenses {
		if expense.ID != id {
			remaining = append(remaining, expense)
		}
	}
	return remaining
}

// saveMonthAndRedirect expects the caller to hold a.mu.
func (a *App) saveMonthAndRedirect(c *gin.Context, key string, month MonthData) {
	a.data.Months[key] = month
	err := a.saveLocked()
	a.mu.Unlock()
	if err != nil {
		c.String(500, err.Error())
		return
	}
	a.redirectAfterSave(c)
}
