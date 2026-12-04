package backend

import (
	"regexp"
	"strings"

	expenseservice "finly/backend/services"
)

var errBudgetNotFound = expenseservice.ErrBudgetNotFound
var errInvalidExpense = expenseservice.ErrInvalidExpense

type CreateExpenseInput = expenseservice.CreateExpenseInput

// CreateExpense is shared by browser forms and the authenticated API. The
// business rules live in backend/services; this method handles locking and
// persistence for the active tenant.
func (a *App) CreateExpense(input CreateExpenseInput) (Expense, string, error) {
	a.mu.Lock()
	input.Month = normalizeActiveMonth(a.data.ActiveMonth)
	if input.ApplyAPIMapping {
		// API expenses are categorized only by an explicit name mapping. If no
		// mapping resolves to a category available this month, keep the expense
		// uncategorized even when the request includes category fields.
		input.Category = ""
		input.BudgetID = ""
		mappedCategory := ""
		for _, mapping := range a.data.APIMappings {
			matched := false
			for _, pattern := range mapping.Names {
				matcher, err := regexp.Compile("(?i)" + strings.TrimSpace(pattern))
				if err == nil && matcher.MatchString(strings.TrimSpace(input.Name)) {
					matched = true
					break
				}
			}
			if !matched {
				continue
			}
			mappedCategory = mapping.Category
			break
		}
		if mappedCategory != "" {
			_, monthData := a.monthDataLocked(input.Month)
			for _, budget := range monthData.Budgets {
				category := categoryOr(budget.Category, budget.Name)
				if strings.EqualFold(strings.TrimSpace(category), strings.TrimSpace(mappedCategory)) {
					input.Category = category
					break
				}
			}
		}
	}
	monthKey := parseMonth(input.Month).Format("2006-01")
	previous, existed := a.data.Months[monthKey]
	expense, monthKey, err := expenseservice.CreateExpense(&a.data, input, a.monthDataLocked, newID)
	if err != nil {
		a.mu.Unlock()
		return Expense{}, "", err
	}
	if err := a.saveLocked(); err != nil {
		if existed {
			a.data.Months[monthKey] = previous
		} else {
			delete(a.data.Months, monthKey)
		}
		a.mu.Unlock()
		return Expense{}, "", err
	}
	a.mu.Unlock()
	return expense, monthKey, nil
}
