package backend

import (
	"database/sql"
	"sync"

	"finly/backend/domain"
	"finly/backend/services"
)

type Expense = domain.Expense
type Budget = domain.Budget
type APIMapping = domain.APIMapping
type MonthData = domain.MonthData
type Store = domain.Store
type AuthConfig = domain.AuthConfig

type Page struct {
	services.Overview
	MonthKey, MonthLabel, MonthShort, NextMonthLabel, Tab          string
	AnalyticsPeriod, AnalyticsLabel, AnalyticsMonth, AnalyticsYear string
	APIMappings                                                    []APIMapping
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
	Expense  Expense
	Category string
	Budgets  []Budget
}

type App struct {
	// requestMu serializes the requests of signed-in users. An account is loaded,
	// changed and saved as a whole, so parallel changes would overwrite each other.
	requestMu    sync.Mutex
	db           *sql.DB
	secureCookie bool
	oidc         *oidcClient
}

func NewApp(db *sql.DB) *App {
	return &App{db: db}
}
