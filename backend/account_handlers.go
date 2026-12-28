package backend

import (
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"strings"

	exportservice "finly/backend/services"
	"github.com/gin-gonic/gin"
)

func (a *App) deleteAccount(c *gin.Context) {
	a.authMu.RLock()
	username := a.authUsername
	a.authMu.RUnlock()
	if !strings.EqualFold(strings.TrimSpace(c.PostForm("confirm_username")), username) {
		redirectAccountError(c, "confirm-delete")
		return
	}
	tx, err := a.db.Begin()
	if err != nil {
		c.String(http.StatusInternalServerError, "Konto konnte nicht gelöscht werden.")
		return
	}
	defer tx.Rollback()
	if _, err := tx.Exec(`DELETE FROM finly_users WHERE username_key = ?`, a.currentTenant); err != nil {
		c.String(http.StatusInternalServerError, "Konto konnte nicht gelöscht werden.")
		return
	}
	if err := tx.Commit(); err != nil {
		c.String(http.StatusInternalServerError, "Konto konnte nicht gelöscht werden.")
		return
	}
	a.currentTenant = ""
	a.data = Store{Months: make(map[string]MonthData)}
	a.authMu.Lock()
	a.authUsername, a.jwtSecret = "", nil
	a.apiKeyHash, a.apiKeyCreatedAt = "", ""
	a.authMu.Unlock()
	a.clearCookie(c, sessionCookie, "/")
	c.Redirect(http.StatusSeeOther, "/login?deleted=1")
}

func (a *App) exportAccountData(c *gin.Context) {
	a.mu.Lock()
	export, err := exportservice.ExportData(a.data, c.Query("from_month"), c.Query("to_month"), a.defaultsForMonthLocked)
	a.mu.Unlock()
	if err != nil {
		redirectAccountError(c, "invalid-month-range")
		return
	}
	contents, err := json.MarshalIndent(export, "", "  ")
	if err != nil {
		c.String(http.StatusInternalServerError, "Export konnte nicht erstellt werden.")
		return
	}
	filename := fmt.Sprintf("finly-export-%s-to-%s.json", export.FromMonth, export.ToMonth)
	c.Header("Content-Type", "application/json; charset=utf-8")
	c.Header("Content-Disposition", `attachment; filename="`+filename+`"`)
	c.Header("Cache-Control", "no-store")
	c.Data(http.StatusOK, "application/json; charset=utf-8", contents)
}

func (a *App) importAccountData(c *gin.Context) {
	if c.PostForm("replace_months") != "yes" {
		redirectAccountError(c, "confirm-import")
		return
	}
	file, _, err := c.Request.FormFile("file")
	if err != nil {
		redirectAccountError(c, "invalid-import-file")
		return
	}
	defer file.Close()
	export, err := exportservice.DecodeDataExport(io.LimitReader(file, maxAccountImportBody))
	if err != nil {
		redirectAccountError(c, "invalid-import-file")
		return
	}

	a.mu.Lock()
	previous := make(map[string]MonthData, len(export.Months))
	existed := make(map[string]bool, len(export.Months))
	for key := range export.Months {
		previous[key], existed[key] = a.data.Months[key]
	}
	exportservice.ApplyDataExport(&a.data, export)
	if err := a.saveLocked(); err != nil {
		for key := range export.Months {
			if existed[key] {
				a.data.Months[key] = previous[key]
			} else {
				delete(a.data.Months, key)
			}
		}
		a.mu.Unlock()
		c.String(http.StatusInternalServerError, "Daten konnten nicht importiert werden.")
		return
	}
	a.mu.Unlock()
	c.Redirect(http.StatusSeeOther, "/?tab=account&account_notice=imported")
}

func redirectAccountError(c *gin.Context, code string) {
	c.Redirect(http.StatusSeeOther, "/?tab=account&account_error="+code)
}
