package backend

import (
	"net/http"

	"finly/backend/services"
	"github.com/gin-gonic/gin"
)

// saveAppearance changes only the submitted values, so that two devices do not
// overwrite each other's choice.
func (a *App) saveAppearance(c *gin.Context) {
	theme, hasTheme := c.GetPostForm("theme")
	accent, hasAccent := c.GetPostForm("accent")
	if !hasTheme && !hasAccent ||
		hasTheme && !services.ValidChoice(services.Themes, theme) ||
		hasAccent && !services.ValidChoice(services.Accents, accent) {
		c.String(http.StatusBadRequest, "invalid appearance")
		return
	}
	a.mu.Lock()
	defer a.mu.Unlock()
	previous := a.data.Appearance
	if hasTheme {
		a.data.Appearance.Theme = theme
	}
	if hasAccent {
		a.data.Appearance.Accent = accent
	}
	if err := a.saveLocked(); err != nil {
		a.data.Appearance = previous
		c.String(http.StatusInternalServerError, "could not save appearance")
		return
	}
	c.Status(http.StatusNoContent)
}
