package backend

import (
	"fmt"
	"html/template"
	"math"
	"strings"

	"github.com/gin-gonic/gin"
)

func (a *App) router() *gin.Engine {
	router := gin.New()
	router.Use(gin.Logger(), gin.Recovery(), a.authMiddleware())
	router.SetFuncMap(template.FuncMap{
		"money":       germanMoney,
		"germanDate":  germanDate,
		"periodLabel": periodLabel,
		"abs":         math.Abs,
		"add1":        func(index int) int { return index + 1 },
		"percentText": func(value float64) string { return strings.Replace(fmt.Sprintf("%.1f", value), ".", ",", 1) },
		// Number inputs need a decimal point and no separators.
		"inputAmount": func(value float64) string { return fmt.Sprintf("%.2f", value) },
		"expenseForm": func(expense Expense, category string, budgets []Budget) expenseForm {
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
	router.GET("/health", a.health)
	router.GET("/login", a.loginPage)
	router.GET("/auth/login", a.startLogin)
	router.GET("/auth/callback", a.finishLogin)
	router.POST("/logout", a.logout)
	router.POST("/settings/api-key", a.createAPIKey)
	router.POST("/settings/api-key/revoke", a.revokeAPIKey)
	router.POST("/account/delete", a.deleteAccount)
	router.GET("/account/export", a.exportAccountData)
	router.POST("/account/import", a.importAccountData)
	router.POST("/api/v1/expenses", a.apiAuthMiddleware(), a.apiCreateExpense)

	router.GET("/", a.home)
	router.POST("/month", a.changeMonth)
	router.POST("/settings", a.saveSettings)
	router.POST("/settings/appearance", a.saveAppearance)
	router.POST("/settings/active-month", a.setActiveMonth)
	router.POST("/month/close", a.closeMonth)
	router.POST("/settings/month/delete", a.deleteMonthData)

	router.POST("/budget/:id/expense", a.addBudgetExpense)
	router.POST("/budget/:id/expense/:expenseID/delete", a.deleteBudgetExpense)
	router.POST("/standard-expenses", a.addStandardExpense)
	router.POST("/expenses/:id/delete", a.deleteExpense)
	router.POST("/expenses/:id", a.updateExpense)
	router.POST("/standard-expenses/:id/delete", a.deleteStandardExpense)

	return router
}
