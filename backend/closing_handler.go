package backend

import (
	"net/http"
	"net/url"
	"strings"
	"time"

	"finly/backend/services"
	"github.com/gin-gonic/gin"
)

// allMonths returns every month with its defaults filled in, including the
// active one if nothing was saved for it yet.
func (a *App) allMonths() map[string]MonthData {
	a.mu.Lock()
	defer a.mu.Unlock()
	months := make(map[string]MonthData, len(a.data.Months)+1)
	for key := range a.data.Months {
		if isMonthKey(key) {
			_, months[key] = a.monthDataLocked(key)
		}
	}
	active, data := a.monthDataLocked(normalizeActiveMonth(a.data.ActiveMonth))
	months[active] = data
	return months
}

func isMonthKey(raw string) bool {
	month, err := time.Parse("2006-01", raw)
	return err == nil && month.Format("2006-01") == raw
}

// closingPage returns nil if the active month cannot be closed in favour of next.
func (a *App) closingPage(next string) *closingPage {
	a.mu.Lock()
	defer a.mu.Unlock()
	key, month := a.monthDataLocked(normalizeActiveMonth(a.data.ActiveMonth))
	if !isMonthKey(next) || next <= key {
		return nil
	}
	page := &closingPage{NextKey: next, Budgets: services.BudgetStats(month)}
	for _, expense := range month.StandardExpenses {
		if strings.TrimSpace(expense.Category) == "" {
			page.Uncategorized = append(page.Uncategorized, expense)
		}
	}
	page.Remaining = services.Remaining(month, services.Carryover(a.data, key))
	page.Choices = services.ClosingChoices(page.Remaining)
	page.Selected = page.Choices[0].Value
	for _, choice := range page.Choices {
		if month.Closing != nil && month.Closing.Action == choice.Value {
			page.Selected = choice.Value
		}
	}
	return page
}

// closeMonth assigns the submitted categories, records what happens to the
// remaining money and activates the next month.
func (a *App) closeMonth(c *gin.Context) {
	next := c.PostForm("next")
	a.mu.Lock()
	defer a.mu.Unlock()
	key, month := a.monthDataLocked(normalizeActiveMonth(a.data.ActiveMonth))
	if !isMonthKey(next) || next <= key || c.PostForm("month") != key {
		// Probably sent twice: the month is already closed.
		c.Redirect(http.StatusSeeOther, "/")
		return
	}
	remaining := services.Remaining(month, services.Carryover(a.data, key))
	if parseAmount(c.PostForm("remaining")) != remaining {
		// An expense arrived in the meantime, for example through the API.
		c.Redirect(http.StatusSeeOther, "/?tab=closing&next="+next+"&saved="+url.QueryEscape("Der Monat hat sich inzwischen geändert. Bitte prüfe die neue Bilanz."))
		return
	}
	action := c.PostForm("action")
	if !services.ValidChoice(services.ClosingChoices(remaining), action) {
		c.String(http.StatusBadRequest, "Bitte wähle, was mit dem Rest passieren soll.")
		return
	}

	categories := c.PostFormArray("expense_category")
	for i, id := range c.PostFormArray("expense_id") {
		if i >= len(categories) || strings.TrimSpace(categories[i]) == "" {
			continue
		}
		source := findExpense(&month, id)
		target, category, ok := findCategory(&month, strings.TrimSpace(categories[i]))
		if source == nil || !ok || source == target {
			continue
		}
		for _, expense := range *source {
			if expense.ID == id {
				expense.Category = category
				*target = append(*target, expense)
				break
			}
		}
		*source = withoutExpense(*source, id)
	}

	month.Closing = &MonthClosing{Amount: remaining, Action: action, NextMonth: next}
	a.data.Months[key] = month
	a.activateMonthLocked(next)
	if err := a.saveLocked(); err != nil {
		c.String(http.StatusInternalServerError, "Der Monat konnte nicht abgeschlossen werden.")
		return
	}
	message := periodLabel(key) + " ist abgeschlossen. Aktiver Monat ist jetzt " + periodLabel(next) + "."
	c.Redirect(http.StatusSeeOther, "/?saved="+url.QueryEscape(message))
}
