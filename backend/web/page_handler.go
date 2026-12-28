package web

import (
	"net/http"
	"strconv"
	"strings"
	"time"

	"finly/backend/domain"
	"finly/backend/services"
	"github.com/gin-gonic/gin"
)

type Page struct {
	services.Overview
	MonthKey, MonthLabel, MonthShort, NextMonthLabel, Tab          string
	AnalyticsPeriod, AnalyticsLabel, AnalyticsMonth, AnalyticsYear string
	APIMappings                                                    []domain.APIMapping
	Statistics                                                     services.Statistics
	Charts                                                         services.ChartData
	Closing                                                        *services.ClosingSummary
	Flash                                                          string
	APIKeyConfigured                                               bool
	APIKeyCreatedAt                                                string
	AccountUsername                                                string
	AccountError                                                   string
	AccountNotice                                                  string
	Appearance                                                     domain.Appearance
	Today                                                          string
	Themes, Accents                                                []services.Choice
}

// expenseForm is the data of the template that edits one expense.
type expenseForm struct {
	Expense  domain.Expense
	Category string
	Budgets  []domain.Budget
}

func (s *Server) home(c *gin.Context) {
	current := currentAccount(c)
	state := &current.State
	month := parseMonth(state.ActiveMonth)
	page := Page{
		Overview:         services.BuildOverview(state),
		MonthKey:         state.ActiveMonth,
		MonthLabel:       monthLabel(month),
		MonthShort:       monthShort(month),
		NextMonthLabel:   monthLabel(month.AddDate(0, 1, 0)),
		Tab:              normalizeTab(c.Query("tab")),
		Flash:            c.Query("saved"),
		APIMappings:      state.APIMappings,
		Today:            time.Now().Format("2006-01-02"),
		Appearance:       services.ReadAppearance(state.Appearance),
		Themes:           services.Themes,
		Accents:          services.Accents,
		APIKeyConfigured: state.Auth.APIKeyHash != "",
		APIKeyCreatedAt:  state.Auth.APIKeyCreatedAt,
		AccountUsername:  current.Username,
		AccountError:     c.Query("account_error"),
		AccountNotice:    c.Query("account_notice"),
	}
	page.AnalyticsPeriod = analyticsPeriod(c.Query("analytics_period"))
	page.AnalyticsMonth = parseSelectedMonth(c.Query("analytics_month"), month).Format("2006-01")
	page.AnalyticsYear = selectedYear(c.Query("analytics_year"), month.Year())
	page.AnalyticsLabel = analyticsLabel(page.AnalyticsPeriod, page.AnalyticsMonth, page.AnalyticsYear)

	switch page.Tab {
	case "analytics":
		selectedMonth := parseMonth(page.AnalyticsMonth)
		selectedYear, _ := strconv.Atoi(page.AnalyticsYear)
		page.Statistics = services.BuildStatistics(services.AllMonths(state), page.AnalyticsPeriod, selectedMonth, selectedYear, month, time.Now())
		page.Charts = services.ChartData{Points: page.Statistics.Points, Series: page.Statistics.Series, Daily: page.Statistics.Daily}
		if page.Charts.Daily != nil {
			page.Charts.Month = page.AnalyticsMonth
		}
	case "closing":
		page.Closing = services.BuildClosingSummary(state, c.Query("next"))
		if page.Closing == nil {
			c.Redirect(http.StatusSeeOther, "/?tab=settings")
			return
		}
	}

	c.HTML(http.StatusOK, "index.html", page)
}

func normalizeTab(tab string) string {
	switch tab {
	case "settings", "analytics", "account", "closing":
		return tab
	default:
		return "overview"
	}
}

func redirectAfterSave(c *gin.Context) {
	c.Redirect(http.StatusSeeOther, "/?tab="+normalizeTab(c.PostForm("tab"))+"&saved=Änderungen+gespeichert")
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
