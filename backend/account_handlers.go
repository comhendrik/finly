package backend

import (
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"strings"

	"finly/backend/services"
	"github.com/gin-gonic/gin"
)

func (a *App) deleteAccount(c *gin.Context) {
	current := currentAccount(c)
	if !strings.EqualFold(strings.TrimSpace(c.PostForm("confirm_username")), current.Username) {
		redirectAccountError(c, "confirm-delete")
		return
	}
	if _, err := a.db.Exec(`DELETE FROM finly_users WHERE username_key = ?`, current.Key); err != nil {
		c.String(http.StatusInternalServerError, "Konto konnte nicht gelöscht werden.")
		return
	}
	a.clearCookie(c, sessionCookie, "/")
	c.Redirect(http.StatusSeeOther, "/login?deleted=1")
}

func (a *App) exportAccountData(c *gin.Context) {
	export, err := services.ExportData(&currentAccount(c).State, c.Query("from_month"), c.Query("to_month"))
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
	export, err := services.DecodeDataExport(io.LimitReader(file, maxAccountImportBody))
	if err != nil {
		redirectAccountError(c, "invalid-import-file")
		return
	}

	err = a.change(c, func(state *Store) error {
		services.ApplyDataExport(state, export)
		return nil
	})
	if err != nil {
		c.String(http.StatusInternalServerError, "Daten konnten nicht importiert werden.")
		return
	}
	c.Redirect(http.StatusSeeOther, "/?tab=account&account_notice=imported")
}

func redirectAccountError(c *gin.Context, code string) {
	c.Redirect(http.StatusSeeOther, "/?tab=account&account_error="+code)
}
