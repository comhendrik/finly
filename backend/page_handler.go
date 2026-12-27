package backend

import (
	"net/http"
	"strconv"
	"strings"
	"time"

	"finly/backend/services"
	"github.com/gin-gonic/gin"
)

func (a *App) home(c *gin.Context) {
	a.mu.Lock()
	monthKey := normalizeActiveMonth(a.data.ActiveMonth)
	a.data.ActiveMonth = monthKey
	month := parseMonth(monthKey)
	monthData, exists := a.data.Months[monthKey]
	if !exists {
		monthData = MonthData{Budgets: []Budget{}, StandardExpenses: []Expense{}}
	}

	income := a.data.Income
	fixedCosts := append([]FixedCost{}, a.data.FixedCosts...)
	if monthData.Initialized {
		income = monthData.Income
		fixedCosts = append([]FixedCost{}, monthData.FixedCosts...)
	} else {
		income, fixedCosts = a.defaultsForMonthLocked(monthKey)
	}

	monthData.Budgets = cloneBudgets(monthData.Budgets)
	uncategorized := make([]Expense, 0, len(monthData.StandardExpenses))
	for _, expense := range monthData.StandardExpenses {
		category := strings.TrimSpace(expense.Category)
		if category == "" {
			uncategorized = append(uncategorized, expense)
			continue
		}
		matched := false
		for i := range monthData.Budgets {
			if strings.EqualFold(categoryOr(monthData.Budgets[i].Category, monthData.Budgets[i].Name), category) {
				monthData.Budgets[i].Expenses = append(monthData.Budgets[i].Expenses, expense)
				matched = true
				break
			}
		}
		if !matched {
			monthData.Budgets = append(monthData.Budgets, Budget{Name: category, Category: category, Expenses: []Expense{expense}})
		}
	}
	monthData.StandardExpenses = uncategorized
	appearance := services.ReadAppearance(a.data.Appearance)
	carryover := services.Carryover(a.data, monthKey)
	apiMappings := append([]APIMapping{}, a.data.APIMappings...)
	a.mu.Unlock()

	page := buildPage(month, monthKey, monthData, income, carryover, fixedCosts, c.Query("tab"), c.Query("saved"))
	page.APIMappings = apiMappings
	page.Today = time.Now().Format("2006-01-02")
	page.Appearance, page.Themes, page.Accents = appearance, services.Themes, services.Accents
	a.authMu.RLock()
	page.APIKeyConfigured = a.apiKeyHash != ""
	page.APIKeyCreatedAt = a.apiKeyCreatedAt
	page.AccountUsername = a.authUsername
	a.authMu.RUnlock()
	page.AccountError = c.Query("account_error")
	page.AccountNotice = c.Query("account_notice")
	page.AnalyticsPeriod = analyticsPeriod(c.Query("analytics_period"))
	page.AnalyticsMonth = parseSelectedMonth(c.Query("analytics_month"), month).Format("2006-01")
	page.AnalyticsYear = selectedYear(c.Query("analytics_year"), month.Year())
	page.AnalyticsLabel = analyticsLabel(page.AnalyticsPeriod, page.AnalyticsMonth, page.AnalyticsYear)

	switch page.Tab {
	case "analytics":
		selectedMonth := parseMonth(page.AnalyticsMonth)
		selectedYear, _ := strconv.Atoi(page.AnalyticsYear)
		page.Statistics = services.BuildStatistics(a.allMonths(), page.AnalyticsPeriod, selectedMonth, selectedYear, month, time.Now())
		page.Charts = services.ChartData{Points: page.Statistics.Points, Series: page.Statistics.Series, Daily: page.Statistics.Daily}
		if page.Charts.Daily != nil {
			page.Charts.Month = page.AnalyticsMonth
		}
	case "closing":
		page.Closing = a.closingPage(c.Query("next"))
		if page.Closing == nil {
			c.Redirect(http.StatusSeeOther, "/?tab=settings")
			return
		}
	}

	c.HTML(http.StatusOK, "index.html", page)
}

func buildPage(month time.Time, monthKey string, monthData MonthData, income, carryover float64, fixedCosts []FixedCost, tab, flash string) Page {
	tab = normalizeTab(tab)
	var fixedTotal, budgetTotal, budgetExpenses, standardSpent float64

	for _, fixed := range fixedCosts {
		fixedTotal += fixed.Amount
	}
	for _, budget := range monthData.Budgets {
		budgetTotal += budget.Amount
		for _, expense := range budget.Expenses {
			budgetExpenses += expense.Amount
		}
	}
	for _, expense := range monthData.StandardExpenses {
		standardSpent += expense.Amount
	}

	freeAfterFixed := income + carryover - fixedTotal
	spentTotal := budgetExpenses + standardSpent

	return Page{
		Month:            month,
		MonthKey:         monthKey,
		MonthLabel:       monthLabel(month),
		MonthShort:       monthShort(month),
		NextMonthLabel:   monthLabel(month.AddDate(0, 1, 0)),
		Tab:              tab,
		Income:           income,
		FixedTotal:       fixedTotal,
		FreeTotal:        freeAfterFixed,
		BudgetTotal:      budgetTotal,
		SpentTotal:       spentTotal,
		StandardSpent:    standardSpent,
		Carryover:        carryover,
		Remaining:        services.Cents(freeAfterFixed - spentTotal),
		FixedCosts:       fixedCosts,
		Budgets:          monthData.Budgets,
		StandardExpenses: monthData.StandardExpenses,
		Flash:            flash,
	}
}

func cloneBudgets(budgets []Budget) []Budget {
	cloned := make([]Budget, len(budgets))
	copy(cloned, budgets)
	for i := range cloned {
		cloned[i].Expenses = append([]Expense{}, budgets[i].Expenses...)
	}
	return cloned
}

func normalizeTab(tab string) string {
	switch tab {
	case "settings", "analytics", "account", "closing":
		return tab
	default:
		return "overview"
	}
}

func (a *App) changeMonth(c *gin.Context) {
	tab := normalizeTab(c.PostForm("tab"))
	c.Redirect(http.StatusSeeOther, "/?tab="+tab)
}

func (a *App) redirectAfterSave(c *gin.Context) {
	a.mu.Lock()
	month := parseMonth(normalizeActiveMonth(a.data.ActiveMonth))
	a.mu.Unlock()
	tab := normalizeTab(c.PostForm("tab"))
	url := "/?month=" + month.Format("2006-01") + "&tab=" + tab + "&saved=Änderungen+gespeichert"
	c.Redirect(http.StatusSeeOther, url)
}

func analyticsPeriod(raw string) string {
	switch raw {
	case "month", "year", "all":
		return raw
	default:
		return "recent"
	}
}

func parseSelectedMonth(raw string, fallback time.Time) time.Time {
	if strings.TrimSpace(raw) == "" {
		return fallback
	}
	return parseMonth(raw)
}

func selectedYear(raw string, fallback int) string {
	year, err := strconv.Atoi(raw)
	if err != nil || year < 1 {
		year = fallback
	}
	return strconv.Itoa(year)
}

func analyticsLabel(period, month, year string) string {
	switch period {
	case "year":
		return year
	case "all":
		return "Gesamter Zeitraum"
	case "month":
		return monthLabel(parseMonth(month))
	default:
		return "Letzte 12 Monate"
	}
}

func categoryOr(category, fallback string) string {
	if strings.TrimSpace(category) != "" {
		return strings.TrimSpace(category)
	}
	return fallback
}
