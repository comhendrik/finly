package services

import (
	"errors"
	"strings"

	"finly/backend/domain"
)

var (
	ErrClosingRequired = errors.New("active month has to be closed first")
	ErrNotClosable     = errors.New("month cannot be closed")
	ErrBalanceChanged  = errors.New("balance has changed")
	ErrInvalidAction   = errors.New("invalid closing action")
)

// What happens to the money that is left when a month is closed.
const (
	ClosingCarry  = "carry"
	ClosingSave   = "save"
	ClosingIgnore = "none"
)

// ClosingChoices returns the possible actions for a remaining amount. A deficit
// cannot be saved, and nothing has to be decided about zero.
func ClosingChoices(remaining float64) []Choice {
	switch {
	case remaining > 0:
		return []Choice{{ClosingCarry, "In den neuen Monat übertragen"}, {ClosingSave, "Als gespart zurücklegen"}, {ClosingIgnore, "Nicht weiter berücksichtigen"}}
	case remaining < 0:
		return []Choice{{ClosingCarry, "Vom neuen Monat abziehen"}, {ClosingIgnore, "Nicht weiter berücksichtigen"}}
	default:
		return []Choice{{ClosingIgnore, "Nichts zu übertragen"}}
	}
}

// Carryover adds up what closed months passed on to a month.
func Carryover(state *domain.Store, monthKey string) float64 {
	var total float64
	for _, month := range state.Months {
		if month.Closing != nil && month.Closing.Action == ClosingCarry && month.Closing.NextMonth == monthKey {
			total += month.Closing.Amount
		}
	}
	return Cents(total)
}

// Remaining is what is left of a month, including what was carried over to it.
func Remaining(data domain.MonthData, carryover float64) float64 {
	fixed, spent := MonthTotals(data)
	return Cents(data.Income + carryover - fixed - spent)
}

// NeedsClosing reports whether a month has figures that no closing covers yet.
func NeedsClosing(data domain.MonthData, carryover float64) bool {
	if !hasActivity(data) && carryover == 0 {
		return false
	}
	return data.Closing == nil || data.Closing.Amount != Remaining(data, carryover)
}

func validClosing(monthKey string, closing *domain.MonthClosing) bool {
	if closing == nil {
		return true
	}
	return ValidChoice(ClosingChoices(closing.Amount), closing.Action) && IsMonthKey(closing.NextMonth) && closing.NextMonth > monthKey
}

// ClosingSummary shows the balance of the active month before the next one starts.
type ClosingSummary struct {
	NextKey       string
	Remaining     float64
	Budgets       []BudgetStat
	Uncategorized []domain.Expense
	Choices       []Choice
	Selected      string
}

// BuildClosingSummary returns nil if the active month cannot be closed in
// favour of next.
func BuildClosingSummary(state *domain.Store, next string) *ClosingSummary {
	key := state.ActiveMonth
	if !IsMonthKey(next) || next <= key {
		return nil
	}
	month := Month(state, key)
	summary := &ClosingSummary{NextKey: next, Remaining: Remaining(month, Carryover(state, key)), Budgets: BudgetStats(month)}
	for _, expense := range month.StandardExpenses {
		if strings.TrimSpace(expense.Category) == "" {
			summary.Uncategorized = append(summary.Uncategorized, expense)
		}
	}
	summary.Choices = ClosingChoices(summary.Remaining)
	summary.Selected = summary.Choices[0].Value
	if month.Closing != nil && ValidChoice(summary.Choices, month.Closing.Action) {
		summary.Selected = month.Closing.Action
	}
	return summary
}

// ClosingInput is a submitted closing. Month and Remaining are the values the
// user saw; Categories assigns categories to expense IDs.
type ClosingInput struct {
	Month, Next string
	Remaining   float64
	Action      string
	Categories  []ExpenseCategory
}

type ExpenseCategory struct{ ExpenseID, Category string }

// CloseMonth assigns the submitted categories, records what happens to the
// remaining money and activates the next month.
func CloseMonth(state *domain.Store, input ClosingInput) error {
	key := state.ActiveMonth
	if !IsMonthKey(input.Next) || input.Next <= key || input.Month != key {
		return ErrNotClosable
	}
	month := Month(state, key)
	remaining := Remaining(month, Carryover(state, key))
	if input.Remaining != remaining {
		return ErrBalanceChanged
	}
	if !ValidChoice(ClosingChoices(remaining), input.Action) {
		return ErrInvalidAction
	}
	for _, assignment := range input.Categories {
		source := findExpense(&month, assignment.ExpenseID)
		target, category, ok := findCategory(&month, assignment.Category)
		if source == nil || !ok || category == "" || source == target {
			continue
		}
		expense := (*source)[expenseIndex(*source, assignment.ExpenseID)]
		expense.Category = category
		*source = withoutExpense(*source, expense.ID)
		*target = append(*target, expense)
	}
	month.Closing = &domain.MonthClosing{Amount: remaining, Action: input.Action, NextMonth: input.Next}
	state.Months[key] = month
	activateMonth(state, input.Next)
	return nil
}
