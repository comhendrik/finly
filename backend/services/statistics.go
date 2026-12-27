package services

import (
	"cmp"
	"math"
	"slices"
	"strings"
	"time"

	"finly/backend/domain"
)

const (
	FixedCostsCategory = "Fixkosten"
	NoCategory         = "Ohne Kategorie"
	otherCategories    = "Weitere"

	maxCategorySeries   = 6
	maxLargestExpenses  = 8
	maxMonthlyBuckets   = 36
	recentMonths        = 12
	monthLayout         = "2006-01"
	statisticsDayLayout = "2006-01-02"
)

// StatPoint sums up one month, or one year when the period is very long.
type StatPoint struct {
	Key      string  `json:"key"`
	Income   float64 `json:"income"`
	Expenses float64 `json:"expenses"`
	Surplus  float64 `json:"surplus"`
}

// StatSeries is one category over time. Slot is its fixed colour; 0 is the
// neutral colour for everything that has none.
type StatSeries struct {
	Name   string    `json:"name"`
	Slot   int       `json:"slot"`
	Values []float64 `json:"values"`
}

type CategoryStat struct {
	Name                      string
	Amount, Percent, Relative float64
	Average                   float64
}

type ExpenseStat struct {
	Name, Date, Category string
	Amount               float64
}

// BudgetStat compares the expenses of a category with its limit.
type BudgetStat struct {
	Name                 string
	Spent, Limit, Differ float64
	Over                 bool
}

// DailyStat holds the running total of expenses for each day of a month.
type DailyStat struct {
	Current  []float64 `json:"current"`
	Previous []float64 `json:"previous"`
}

// Days returns the longer of both months for the table below the chart.
func (d DailyStat) Days() []float64 {
	if len(d.Previous) > len(d.Current) {
		return d.Previous
	}
	return d.Current
}

// Statistics describes a period. Income and Surplus leave out amounts carried
// over from earlier months, so that nothing counts twice.
type Statistics struct {
	MonthCount                             int
	Income, Expenses, Surplus, SavingsRate float64
	Saved, AverageExpenses                 float64
	HasPrevious                            bool
	PreviousKey                            string
	ExpenseChange                          float64
	Points                                 []StatPoint
	Series                                 []StatSeries
	Categories                             []CategoryStat
	Largest                                []ExpenseStat
	Budgets                                []BudgetStat
	Daily                                  *DailyStat
}

// ChartData is the part of the statistics that the charts in the browser need.
type ChartData struct {
	Points []StatPoint  `json:"points"`
	Series []StatSeries `json:"series"`
	Daily  *DailyStat   `json:"daily"`
	Month  string       `json:"month"`
}

func Cents(value float64) float64 {
	rounded := math.Round(value*100) / 100
	if rounded == 0 {
		return 0 // no negative zero
	}
	return rounded
}

// eachExpense visits all expenses of a month except the fixed costs.
func eachExpense(data domain.MonthData, visit func(expense domain.Expense, category string)) {
	for _, budget := range data.Budgets {
		for _, expense := range budget.Expenses {
			visit(expense, strings.TrimSpace(categoryOr(budget.Category, budget.Name)))
		}
	}
	for _, expense := range data.StandardExpenses {
		visit(expense, strings.TrimSpace(categoryOr(expense.Category, NoCategory)))
	}
}

// MonthTotals returns the fixed costs and all other expenses of a month.
func MonthTotals(data domain.MonthData) (fixed, spent float64) {
	for _, cost := range data.FixedCosts {
		fixed += cost.Amount
	}
	eachExpense(data, func(expense domain.Expense, _ string) { spent += expense.Amount })
	return Cents(fixed), Cents(spent)
}

func hasActivity(data domain.MonthData) bool {
	fixed, spent := MonthTotals(data)
	return data.Income != 0 || fixed != 0 || spent != 0
}

// BudgetStats lists the categories with a limit, the most used first.
func BudgetStats(data domain.MonthData) []BudgetStat {
	spent := make(map[string]float64)
	eachExpense(data, func(expense domain.Expense, category string) { spent[strings.ToLower(category)] += expense.Amount })
	var stats []BudgetStat
	for _, budget := range data.Budgets {
		if budget.Amount <= 0 {
			continue
		}
		name := strings.TrimSpace(categoryOr(budget.Category, budget.Name))
		stat := BudgetStat{Name: name, Spent: Cents(spent[strings.ToLower(name)]), Limit: budget.Amount}
		stat.Differ = Cents(math.Abs(stat.Limit - stat.Spent))
		stat.Over = stat.Spent > stat.Limit
		stats = append(stats, stat)
	}
	slices.SortStableFunc(stats, func(a, b BudgetStat) int { return cmp.Compare(b.Spent/b.Limit, a.Spent/a.Limit) })
	return stats
}

// BuildStatistics evaluates the months of a period: "month" (selected), "year",
// "all" or the twelve months up to the active one.
func BuildStatistics(months map[string]domain.MonthData, period string, selected time.Time, year int, active, now time.Time) Statistics {
	var known []string
	for key, data := range months {
		if _, err := time.Parse(monthLayout, key); err == nil && hasActivity(data) {
			known = append(known, key)
		}
	}
	slices.Sort(known)

	first, last := "", "9999-12"
	switch period {
	case "month":
		first = selected.Format(monthLayout)
		last = first
	case "year":
		first, last = time.Date(year, 1, 1, 0, 0, 0, 0, time.UTC).Format(monthLayout), time.Date(year, 12, 1, 0, 0, 0, 0, time.UTC).Format(monthLayout)
	case "all":
	default:
		first, last = firstOfMonth(active).AddDate(0, 1-recentMonths, 0).Format(monthLayout), active.Format(monthLayout)
	}
	var keys []string
	for _, key := range known {
		if key >= first && key <= last {
			keys = append(keys, key)
		}
	}
	var stats Statistics
	if len(keys) == 0 {
		return stats
	}

	bucketOf, buckets := timeline(keys[0], keys[len(keys)-1])
	stats.MonthCount = len(keys)
	stats.Points = make([]StatPoint, len(buckets))
	for i, key := range buckets {
		stats.Points[i].Key = key
	}

	slots, names := categorySlots(months, known)
	values := make([][]float64, maxCategorySeries+1)
	for i := range values {
		values[i] = make([]float64, len(buckets))
	}
	totals := make(map[string]float64)
	for _, key := range keys {
		data := months[key]
		bucket := slices.Index(buckets, bucketOf(key))
		fixed, spent := MonthTotals(data)
		point := &stats.Points[bucket]
		point.Income = Cents(point.Income + data.Income)
		point.Expenses = Cents(point.Expenses + fixed + spent)
		add := func(category string, amount float64) {
			category = strings.ToLower(category)
			totals[category] += amount
			values[slots[category]][bucket] += amount
		}
		if fixed > 0 {
			add(FixedCostsCategory, fixed)
		}
		eachExpense(data, func(expense domain.Expense, category string) {
			add(category, expense.Amount)
			stats.Largest = append(stats.Largest, ExpenseStat{Name: expense.Name, Date: expense.Date, Category: category, Amount: expense.Amount})
		})
		if data.Closing != nil && data.Closing.Action == ClosingSave {
			stats.Saved = Cents(stats.Saved + data.Closing.Amount)
		}
		stats.Income += data.Income
		stats.Expenses += fixed + spent
	}
	for i := range stats.Points {
		stats.Points[i].Surplus = Cents(stats.Points[i].Income - stats.Points[i].Expenses)
	}
	stats.Income, stats.Expenses = Cents(stats.Income), Cents(stats.Expenses)
	stats.Surplus = Cents(stats.Income - stats.Expenses)
	stats.AverageExpenses = Cents(stats.Expenses / float64(len(keys)))
	if stats.Income > 0 {
		stats.SavingsRate = stats.Surplus / stats.Income * 100
	}

	stats.Series = categorySeries(values, slots, names)
	for category, amount := range totals {
		stats.Categories = append(stats.Categories, CategoryStat{
			Name: names[category], Amount: Cents(amount), Percent: amount / stats.Expenses * 100, Average: Cents(amount / float64(len(keys))),
		})
	}
	slices.SortFunc(stats.Categories, func(a, b CategoryStat) int {
		return cmp.Or(cmp.Compare(b.Amount, a.Amount), cmp.Compare(a.Name, b.Name))
	})
	for i := range stats.Categories {
		stats.Categories[i].Relative = stats.Categories[i].Amount / stats.Categories[0].Amount * 100
	}
	slices.SortStableFunc(stats.Largest, func(a, b ExpenseStat) int { return cmp.Compare(b.Amount, a.Amount) })
	stats.Largest = stats.Largest[:min(len(stats.Largest), maxLargestExpenses)]

	if period == "month" {
		addMonthDetails(&stats, months, firstOfMonth(selected), now)
	}
	return stats
}

func firstOfMonth(date time.Time) time.Time {
	return time.Date(date.Year(), date.Month(), 1, 0, 0, 0, 0, time.UTC)
}

// timeline lists all months between two months, including those without data,
// and falls back to years when there are too many columns.
func timeline(from, to string) (bucketOf func(string) string, buckets []string) {
	start, _ := time.Parse(monthLayout, from)
	end, _ := time.Parse(monthLayout, to)
	bucketOf = func(key string) string { return key }
	if (end.Year()-start.Year())*12+int(end.Month()-start.Month())+1 > maxMonthlyBuckets {
		bucketOf = func(key string) string { return key[:4] }
	}
	for month := start; !month.After(end); month = month.AddDate(0, 1, 0) {
		if bucket := bucketOf(month.Format(monthLayout)); len(buckets) == 0 || buckets[len(buckets)-1] != bucket {
			buckets = append(buckets, bucket)
		}
	}
	return bucketOf, buckets
}

// categorySlots ranks the categories over all known months rather than over
// the period, so that a category keeps its colour when the filter changes.
func categorySlots(months map[string]domain.MonthData, known []string) (slots map[string]int, names map[string]string) {
	totals := make(map[string]float64)
	names = make(map[string]string)
	add := func(category string, amount float64) {
		key := strings.ToLower(category)
		totals[key] += amount
		names[key] = category
	}
	for _, month := range known {
		fixed, _ := MonthTotals(months[month])
		if fixed > 0 {
			add(FixedCostsCategory, fixed)
		}
		eachExpense(months[month], func(expense domain.Expense, category string) { add(category, expense.Amount) })
	}
	ranked := make([]string, 0, len(totals))
	for key := range totals {
		ranked = append(ranked, key)
	}
	slices.SortFunc(ranked, func(a, b string) int { return cmp.Or(cmp.Compare(totals[b], totals[a]), cmp.Compare(a, b)) })
	slots = make(map[string]int)
	for i, key := range ranked {
		if i < maxCategorySeries {
			slots[key] = i + 1
		} else {
			slots[key] = 0
		}
	}
	return slots, names
}

func categorySeries(values [][]float64, slots map[string]int, names map[string]string) []StatSeries {
	bySlot := make([]string, len(values))
	bySlot[0] = otherCategories
	for key, slot := range slots {
		if slot > 0 {
			bySlot[slot] = names[key]
		}
	}
	var series []StatSeries
	for i := range values {
		slot := (i + 1) % len(values) // the neutral remainder comes last
		used := false
		for j, value := range values[slot] {
			values[slot][j] = Cents(value)
			used = used || value > 0
		}
		if used {
			series = append(series, StatSeries{Name: bySlot[slot], Slot: slot, Values: values[slot]})
		}
	}
	return series
}

func addMonthDetails(stats *Statistics, months map[string]domain.MonthData, month, now time.Time) {
	key := month.Format(monthLayout)
	stats.Budgets = BudgetStats(months[key])
	stats.Daily = &DailyStat{Current: runningTotal(months[key], month)}
	if key == now.Format(monthLayout) {
		// Days that are still to come have no total, unless something is dated then.
		current := stats.Daily.Current
		end := now.Day()
		for end < len(current) && current[len(current)-1] != current[end-1] {
			end++
		}
		stats.Daily.Current = current[:end]
	}
	previousMonth := month.AddDate(0, -1, 0)
	previous, exists := months[previousMonth.Format(monthLayout)]
	if !exists || !hasActivity(previous) {
		return
	}
	stats.HasPrevious = true
	stats.PreviousKey = previousMonth.Format(monthLayout)
	fixed, spent := MonthTotals(previous)
	stats.ExpenseChange = Cents(stats.Expenses - fixed - spent)
	stats.Daily.Previous = runningTotal(previous, previousMonth)
}

// runningTotal adds up the expenses day by day. Expenses dated outside the
// month count on its first or last day, because they still belong to it.
func runningTotal(data domain.MonthData, month time.Time) []float64 {
	days := make([]float64, month.AddDate(0, 1, -1).Day())
	eachExpense(data, func(expense domain.Expense, _ string) {
		day := 0
		if date, err := time.Parse(statisticsDayLayout, expense.Date); err == nil && !date.Before(month) {
			day = min(int(date.Sub(month).Hours()/24), len(days)-1)
		}
		days[day] += expense.Amount
	})
	total := 0.0
	for i, amount := range days {
		total += amount
		days[i] = Cents(total)
	}
	return days
}
