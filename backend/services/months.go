package services

import (
	"errors"
	"slices"
	"time"

	"finly/backend/domain"
)

var ErrInvalidMonth = errors.New("invalid month")

// IsMonthKey reports whether a text names a month such as "2026-01".
func IsMonthKey(raw string) bool {
	month, err := time.Parse(monthLayout, raw)
	return err == nil && month.Format(monthLayout) == raw
}

// NewState returns the data of a new account.
func NewState(now time.Time) domain.Store {
	return domain.Store{ActiveMonth: now.Format(monthLayout), Months: make(map[string]domain.MonthData)}
}

// Month returns a month without changing the state. A month that was not used
// yet has the income and fixed costs of the nearest one.
func Month(state *domain.Store, key string) domain.MonthData {
	month := state.Months[key]
	if !month.Initialized {
		nearest := nearestMonth(state, key)
		month.Income, month.FixedCosts = nearest.Income, slices.Clone(nearest.FixedCosts)
		month.Initialized = true
	}
	if month.FixedCosts == nil {
		month.FixedCosts = []domain.FixedCost{}
	}
	if month.Budgets == nil {
		month.Budgets = []domain.Budget{}
	}
	if month.StandardExpenses == nil {
		month.StandardExpenses = []domain.Expense{}
	}
	return month
}

// nearestMonth prefers the latest month up to key over the first one after it.
func nearestMonth(state *domain.Store, key string) domain.MonthData {
	var previous, following string
	for candidate, month := range state.Months {
		switch {
		case !month.Initialized:
		case candidate <= key:
			previous = max(previous, candidate)
		case following == "" || candidate < following:
			following = candidate
		}
	}
	if previous != "" {
		return state.Months[previous]
	}
	return state.Months[following]
}

// AllMonths returns every month, including the active one if nothing was saved
// for it yet.
func AllMonths(state *domain.Store) map[string]domain.MonthData {
	months := map[string]domain.MonthData{state.ActiveMonth: Month(state, state.ActiveMonth)}
	for key := range state.Months {
		months[key] = Month(state, key)
	}
	return months
}

// ChangeActiveMonth switches to another month. Going forward needs the active
// month to be closed first, unless skipClosing is set.
func ChangeActiveMonth(state *domain.Store, key string, skipClosing bool) error {
	if !IsMonthKey(key) {
		return ErrInvalidMonth
	}
	current := state.ActiveMonth
	if key > current && !skipClosing && NeedsClosing(Month(state, current), Carryover(state, current)) {
		return ErrClosingRequired
	}
	activateMonth(state, key)
	return nil
}

// activateMonth switches the active month. A new month starts with the income,
// fixed costs and categories of the previous one.
func activateMonth(state *domain.Store, key string) {
	if !state.Months[key].Initialized && key != state.ActiveMonth {
		source, target := Month(state, state.ActiveMonth), Month(state, key)
		target.FixedCosts = slices.Clone(source.FixedCosts)
		if len(target.Budgets) == 0 {
			target.Budgets = slices.Clone(source.Budgets)
			for i := range target.Budgets {
				target.Budgets[i].Expenses = []domain.Expense{}
			}
		}
		state.Months[key] = target
	}
	state.ActiveMonth = key
}

// DeleteMonth removes the data of a month. The active month stays, but empty.
func DeleteMonth(state *domain.Store, key string) error {
	if !IsMonthKey(key) {
		return ErrInvalidMonth
	}
	delete(state.Months, key)
	if key == state.ActiveMonth {
		state.Months[key] = domain.MonthData{
			Budgets: []domain.Budget{}, StandardExpenses: []domain.Expense{}, FixedCosts: []domain.FixedCost{}, Initialized: true,
		}
	}
	return nil
}
