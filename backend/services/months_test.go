package services

import (
	"errors"
	"testing"

	"finly/backend/domain"
)

func TestUnusedMonthsUseTheNearestOne(t *testing.T) {
	state := &domain.Store{ActiveMonth: "2026-04", Months: map[string]domain.MonthData{
		"2026-03": sampleMonth(1000, 300), "2026-06": sampleMonth(2000, 600),
	}}
	for key, want := range map[string]float64{"2026-01": 1000, "2026-04": 1000, "2026-06": 2000, "2027-01": 2000} {
		month := Month(state, key)
		if month.Income != want || len(month.FixedCosts) != 1 {
			t.Errorf("%s: got %+v, want income %v", key, month, want)
		}
	}
	if len(state.Months) != 2 {
		t.Fatal("reading a month saved it")
	}
}

func TestImportedCategoriesWithoutBudget(t *testing.T) {
	month := sampleMonth(1000, 300)
	month.StandardExpenses = []domain.Expense{{ID: "1", Name: "Hotel", Amount: 80, Date: "2026-03-01", Category: "Urlaub"}}
	state := &domain.Store{ActiveMonth: "2026-03", Months: map[string]domain.MonthData{"2026-03": month}}

	expense, err := CreateExpense(state, ExpenseInput{Name: "Bahn", Amount: 20, Date: "2026-03-02", Category: "urlaub"})
	if err != nil || expense.Category != "Urlaub" {
		t.Fatalf("got %+v, %v", expense, err)
	}
	if _, err := CreateExpense(state, ExpenseInput{Name: "x", Amount: 1, Category: "Fehlt"}); !errors.Is(err, ErrCategoryNotFound) {
		t.Fatalf("unknown category returned %v", err)
	}
	overview := BuildOverview(state)
	last := overview.Budgets[len(overview.Budgets)-1]
	if last.Name != "Urlaub" || len(last.Expenses) != 2 || overview.SpentTotal != 100 || overview.Remaining != 600 {
		t.Fatalf("wrong overview: %+v", overview)
	}
}
