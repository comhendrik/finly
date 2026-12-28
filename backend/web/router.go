package web

import (
	"fmt"
	"html/template"
	"math"
	"net/http"
	"strings"

	"finly/backend/domain"
	"github.com/comhendrik/appkit/web"
	"github.com/gin-gonic/gin"
)

func (s *Server) Router() (*gin.Engine, error) {
	router := gin.New()
	isAPI := func(r *http.Request) bool { return strings.HasPrefix(r.URL.Path, "/api/") }
	router.Use(web.Logger(), gin.Recovery(), web.Protect(web.Options{
		MaxBodyByPath: map[string]int64{"/account/import": maxAccountImportBody}, AllowForeign: isAPI,
	}))
	funcs := template.FuncMap{
		"money":       germanMoney,
		"germanDate":  germanDate,
		"periodLabel": periodLabel,
		"abs":         math.Abs,
		"add1":        func(index int) int { return index + 1 },
		"percentText": func(value float64) string { return strings.Replace(fmt.Sprintf("%.1f", value), ".", ",", 1) },
		// Number inputs need a decimal point and no separators.
		"inputAmount": func(value float64) string { return fmt.Sprintf("%.2f", value) },
		"expenseForm": func(expense domain.Expense, category string, budgets []domain.Budget) expenseForm {
			return expenseForm{expense, category, budgets}
		},
		"percent": func(spent, budget float64) int {
			if budget <= 0 {
				return 0
			}
			value := int(spent / budget * 100)
			if value > 100 {
				return 100
			}
			return value
		},
		"add": func(left, right float64) float64 {
			return left + right
		},
		"join": strings.Join,
	}

	if err := s.design.Install(router, funcs, "frontend/templates/*"); err != nil {
		return nil, err
	}
	router.Static("/static", "frontend/static")
	router.GET("/health", web.Health(s.db.Ping))
	s.login.Register(router)
	router.POST("/api/v1/expenses", s.tokenAccount(), apiAuthMiddleware(), s.apiCreateExpense)
	private := router.Group("/", s.login.Require(), s.sessionAccount())
	private.POST("/settings/api-key", s.createAPIKey)
	private.POST("/settings/api-key/revoke", s.revokeAPIKey)
	private.POST("/account/delete", s.deleteAccount)
	private.GET("/account/export", s.exportAccountData)
	private.POST("/account/import", s.importAccountData)

	private.GET("/", s.home)
	private.POST("/settings", s.saveSettings)
	private.POST("/settings/appearance", s.saveAppearance)
	private.POST("/settings/active-month", s.setActiveMonth)
	private.POST("/month/close", s.closeMonth)
	private.POST("/settings/month/delete", s.deleteMonthData)

	private.POST("/standard-expenses", s.addExpense)
	private.POST("/expenses/:id/delete", s.deleteExpense)
	private.POST("/expenses/:id", s.updateExpense)

	return router, nil
}
