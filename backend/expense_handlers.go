package backend

import (
	"errors"
	"strings"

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
	_, _, err := a.CreateExpense(CreateExpenseInput{Month: c.PostForm("month"), BudgetID: c.Param("id"), Name: name, Amount: amount, Category: category})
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

	_, _, err := a.CreateExpense(CreateExpenseInput{Month: c.PostForm("month"), Name: name, Amount: amount, Category: category})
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

func (a *App) updateExpenseCategory(c *gin.Context) {
	category := strings.TrimSpace(c.PostForm("category"))
	a.mu.Lock()
	monthKey, month := a.monthDataLocked(a.data.ActiveMonth)
	validCategory := category == ""
	targetBudget := -1
	for _, budget := range month.Budgets {
		if strings.EqualFold(categoryOr(budget.Category, budget.Name), category) {
			category = categoryOr(budget.Category, budget.Name)
			validCategory = true
			targetBudget = indexBudget(month.Budgets, budget.ID)
			break
		}
	}
	if !validCategory {
		for _, expense := range month.StandardExpenses {
			if strings.EqualFold(strings.TrimSpace(expense.Category), category) {
				category = strings.TrimSpace(expense.Category)
				validCategory = true
				break
			}
		}
	}
	if !validCategory {
		a.mu.Unlock()
		a.redirectAfterSave(c)
		return
	}
	var expense Expense
	found := false
	for i := range month.Budgets {
		for _, existing := range month.Budgets[i].Expenses {
			if existing.ID == c.Param("id") {
				expense = existing
				found = true
				break
			}
		}
		if found {
			month.Budgets[i].Expenses = withoutExpense(month.Budgets[i].Expenses, c.Param("id"))
			break
		}
	}
	if !found {
		for i := range month.StandardExpenses {
			if month.StandardExpenses[i].ID == c.Param("id") {
				expense = month.StandardExpenses[i]
				month.StandardExpenses = withoutExpense(month.StandardExpenses, c.Param("id"))
				found = true
				break
			}
		}
	}
	if !found {
		a.mu.Unlock()
		c.String(404, "expense not found")
		return
	}
	expense.Category = category
	if category == "" {
		month.StandardExpenses = append(month.StandardExpenses, expense)
	} else if targetBudget >= 0 {
		month.Budgets[targetBudget].Expenses = append(month.Budgets[targetBudget].Expenses, expense)
	} else {
		month.StandardExpenses = append(month.StandardExpenses, expense)
	}
	a.saveMonthAndRedirect(c, monthKey, month)
}

func indexBudget(budgets []Budget, id string) int {
	for i := range budgets {
		if budgets[i].ID == id {
			return i
		}
	}
	return -1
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
