package backend

import (
	"database/sql"
	"sync"
	"time"

	"finly/backend/domain"
	"finly/backend/services"
)

type FixedCost = domain.FixedCost
type Expense = domain.Expense
type Budget = domain.Budget
type APIMapping = domain.APIMapping
type MonthData = domain.MonthData
type MonthClosing = domain.MonthClosing
type Store = domain.Store
type AuthConfig = domain.AuthConfig

type Page struct {
	Month                                                          time.Time
	MonthKey, MonthLabel, MonthShort, NextMonthLabel, Tab          string
	AnalyticsPeriod, AnalyticsLabel, AnalyticsMonth, AnalyticsYear string
	Income, FixedTotal, FreeTotal, BudgetTotal                     float64
	SpentTotal, StandardSpent, Remaining, Carryover                float64
	FixedCosts                                                     []FixedCost
	Budgets                                                        []Budget
	StandardExpenses                                               []Expense
	APIMappings                                                    []APIMapping
	Statistics                                                     services.Statistics
	Charts                                                         services.ChartData
	Closing                                                        *closingPage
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

// closingPage shows the balance of the active month before the next one starts.
type closingPage struct {
	NextKey       string
	Remaining     float64
	Budgets       []services.BudgetStat
	Uncategorized []Expense
	Choices       []services.Choice
	Selected      string
}

// expenseForm is the data of the template that edits one expense.
type expenseForm struct {
	Expense  Expense
	Category string
	Budgets  []Budget
}

type App struct {
	mu              sync.Mutex
	tenantRequestMu sync.Mutex
	authMu          sync.RWMutex
	db              *sql.DB
	data            Store
	currentTenant   string
	authUsername    string
	jwtSecret       []byte
	apiKeyHash      string
	apiKeyCreatedAt string
	secureCookie    bool
	oidc            *oidcClient
}

func NewApp(db *sql.DB) *App {
	return &App{
		db:   db,
		data: Store{Months: make(map[string]MonthData)},
	}
}
