package services

import (
	"slices"

	"finly/backend/domain"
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
func Carryover(state domain.Store, monthKey string) float64 {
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
	valid := slices.ContainsFunc(ClosingChoices(closing.Amount), func(choice Choice) bool { return choice.Value == closing.Action })
	_, _, err := ParseMonthRange(closing.NextMonth, closing.NextMonth)
	return valid && err == nil && closing.NextMonth > monthKey
}
