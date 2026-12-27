package services

import (
	"slices"
	"testing"
	"time"

	"finly/backend/domain"
)

func date(raw string) time.Time {
	parsed, _ := time.Parse("2006-01-02", raw)
	return parsed
}

func sampleMonth(income, rent float64, expenses ...domain.Expense) domain.MonthData {
	return domain.MonthData{
		Income: income, Initialized: true,
		FixedCosts: []domain.FixedCost{{ID: "f", Name: "Miete", Amount: rent}},
		Budgets:    []domain.Budget{{ID: "b", Name: "Essen", Category: "Essen", Amount: 100, Expenses: expenses}},
	}
}

func TestMonthStatistics(t *testing.T) {
	months := map[string]domain.MonthData{
		"2026-01": sampleMonth(1000, 500, domain.Expense{Name: "a", Amount: 40, Date: "2026-01-31"}),
		// One old category name and two dates outside the month.
		"2026-02": sampleMonth(1000, 500,
			domain.Expense{Name: "b", Amount: 100, Date: "2026-02-03", Category: "Alter Name"},
			domain.Expense{Name: "c", Amount: 20, Date: "2025-12-24"},
			domain.Expense{Name: "d", Amount: 30, Date: "2026-03-09"}),
	}
	stats := BuildStatistics(months, "month", date("2026-02-01"), 0, date("2026-02-01"), date("2026-05-01"))
	if stats.Expenses != 650 || stats.Surplus != 350 || stats.SavingsRate != 35 || stats.ExpenseChange != 110 || stats.PreviousKey != "2026-01" {
		t.Fatalf("wrong totals: %+v", stats)
	}
	if len(stats.Categories) != 2 || stats.Categories[1].Name != "Essen" || stats.Categories[1].Amount != 150 {
		t.Fatalf("wrong categories: %+v", stats.Categories)
	}
	if !stats.Budgets[0].Over || stats.Budgets[0].Differ != 50 {
		t.Fatalf("wrong budget: %+v", stats.Budgets)
	}
	current := stats.Daily.Current
	if len(current) != 28 || current[0] != 20 || current[2] != 120 || current[27] != 150 || len(stats.Daily.Previous) != 31 || stats.Daily.Previous[30] != 40 {
		t.Fatalf("wrong daily totals: %+v", stats.Daily)
	}

	// The running month ends today, unless expenses are dated later.
	running := BuildStatistics(months, "month", date("2026-01-01"), 0, date("2026-01-01"), date("2026-01-10"))
	if len(running.Daily.Current) != 31 || running.HasPrevious {
		t.Fatalf("later expense is missing: %+v", running.Daily)
	}
	months["2026-01"].Budgets[0].Expenses[0].Date = "2026-01-05"
	if running = BuildStatistics(months, "month", date("2026-01-01"), 0, date("2026-01-01"), date("2026-01-10")); len(running.Daily.Current) != 10 {
		t.Fatalf("running month shows %d days", len(running.Daily.Current))
	}
}

func TestPeriods(t *testing.T) {
	months := map[string]domain.MonthData{
		"2022-06": sampleMonth(900, 100), "2025-11": sampleMonth(1000, 500), "2026-02": sampleMonth(1000, 1200), "2026-03": {Initialized: true},
	}
	keys := func(period string) []string {
		var result []string
		for _, point := range BuildStatistics(months, period, date("2026-02-01"), 2026, date("2026-03-01"), date("2026-03-01")).Points {
			result = append(result, point.Key)
		}
		return result
	}
	for period, want := range map[string][]string{
		"recent": {"2025-11", "2025-12", "2026-01", "2026-02"},
		"year":   {"2026-02"},
		"all":    {"2022", "2023", "2024", "2025", "2026"},
	} {
		if got := keys(period); !slices.Equal(got, want) {
			t.Errorf("%s: got %v, want %v", period, got, want)
		}
	}
	recent := BuildStatistics(months, "recent", time.Time{}, 0, date("2026-03-01"), date("2026-03-01"))
	if recent.MonthCount != 2 || recent.AverageExpenses != 850 || recent.Points[3].Surplus != -200 {
		t.Fatalf("wrong totals: %+v", recent)
	}
	if empty := BuildStatistics(months, "year", time.Time{}, 2020, date("2026-03-01"), date("2026-03-01")); empty.MonthCount != 0 {
		t.Fatalf("expected no data: %+v", empty)
	}
}

func TestCategoryColoursAreStable(t *testing.T) {
	month := func(amounts map[string]float64) domain.MonthData {
		data := domain.MonthData{Income: 1, Initialized: true}
		for name, amount := range amounts {
			data.StandardExpenses = append(data.StandardExpenses, domain.Expense{Name: name, Category: name, Amount: amount, Date: "2026-01-01"})
		}
		return data
	}
	months := map[string]domain.MonthData{
		"2025-01": month(map[string]float64{"A": 900, "B": 800, "C": 700, "D": 600, "E": 500, "F": 400}),
		"2026-01": month(map[string]float64{"B": 5, "F": 50, "G": 30, "H": 20}),
	}
	series := BuildStatistics(months, "year", time.Time{}, 2026, date("2026-01-01"), date("2026-01-01")).Series
	if len(series) != 3 || series[0].Name != "B" || series[0].Slot != 2 || series[1].Slot != 6 || series[2].Name != "Weitere" || series[2].Slot != 0 || series[2].Values[0] != 50 {
		t.Fatalf("wrong series: %+v", series)
	}
}
