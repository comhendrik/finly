package services

import (
	"slices"
	"strings"

	"finly/backend/domain"
)

// Overview holds the figures of the active month.
type Overview struct {
	Income, FixedTotal, FreeTotal, BudgetTotal      float64
	SpentTotal, StandardSpent, Remaining, Carryover float64
	FixedCosts                                      []domain.FixedCost
	Budgets                                         []domain.Budget
	StandardExpenses                                []domain.Expense
}

// BuildOverview evaluates the active month. Its lists are copies.
func BuildOverview(state *domain.Store) Overview {
	month := groupByCategory(Month(state, state.ActiveMonth))
	overview := Overview{
		Income: month.Income, Carryover: Carryover(state, state.ActiveMonth),
		FixedCosts: slices.Clone(month.FixedCosts), Budgets: month.Budgets, StandardExpenses: month.StandardExpenses,
	}
	for _, cost := range month.FixedCosts {
		overview.FixedTotal += cost.Amount
	}
	for _, budget := range month.Budgets {
		overview.BudgetTotal += budget.Amount
		for _, expense := range budget.Expenses {
			overview.SpentTotal += expense.Amount
		}
	}
	for _, expense := range month.StandardExpenses {
		overview.StandardSpent += expense.Amount
	}
	overview.SpentTotal += overview.StandardSpent
	overview.FreeTotal = overview.Income + overview.Carryover - overview.FixedTotal
	overview.Remaining = Cents(overview.FreeTotal - overview.SpentTotal)
	return overview
}

// groupByCategory moves standard expenses with a category to its budget and
// adds a budget without a limit where there is none.
func groupByCategory(month domain.MonthData) domain.MonthData {
	month.Budgets = slices.Clone(month.Budgets)
	for i := range month.Budgets {
		month.Budgets[i].Expenses = slices.Clone(month.Budgets[i].Expenses)
	}
	uncategorized := []domain.Expense{}
	for _, expense := range month.StandardExpenses {
		category := strings.TrimSpace(expense.Category)
		if category == "" {
			uncategorized = append(uncategorized, expense)
			continue
		}
		index := slices.IndexFunc(month.Budgets, func(budget domain.Budget) bool { return strings.EqualFold(categoryName(budget), category) })
		if index < 0 {
			index = len(month.Budgets)
			month.Budgets = append(month.Budgets, domain.Budget{Name: category, Category: category})
		}
		month.Budgets[index].Expenses = append(month.Budgets[index].Expenses, expense)
	}
	month.StandardExpenses = uncategorized
	return month
}
