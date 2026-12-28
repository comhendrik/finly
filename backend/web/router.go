package web

import (
	"fmt"
	"html/template"
	"math"
	"strings"

	"finly/backend/domain"
	"github.com/gin-gonic/gin"
)

func (s *Server) Router() *gin.Engine {
	router := gin.New()
	router.Use(gin.Logger(), gin.Recovery(), s.authMiddleware())
	router.SetFuncMap(template.FuncMap{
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
	})

	router.LoadHTMLGlob("frontend/templates/*")
	router.Static("/static", "frontend/static")
	router.GET("/health", s.health)
	router.GET("/login", s.loginPage)
	router.GET("/auth/login", s.startLogin)
	router.GET("/auth/callback", s.finishLogin)
	router.POST("/logout", s.logout)
	router.POST("/settings/api-key", s.createAPIKey)
	router.POST("/settings/api-key/revoke", s.revokeAPIKey)
	router.POST("/account/delete", s.deleteAccount)
	router.GET("/account/export", s.exportAccountData)
	router.POST("/account/import", s.importAccountData)
	router.POST("/api/v1/expenses", apiAuthMiddleware(), s.apiCreateExpense)

	router.GET("/", s.home)
	router.POST("/settings", s.saveSettings)
	router.POST("/settings/appearance", s.saveAppearance)
	router.POST("/settings/active-month", s.setActiveMonth)
	router.POST("/month/close", s.closeMonth)
	router.POST("/settings/month/delete", s.deleteMonthData)

	router.POST("/standard-expenses", s.addExpense)
	router.POST("/expenses/:id/delete", s.deleteExpense)
	router.POST("/expenses/:id", s.updateExpense)

	return router
}
