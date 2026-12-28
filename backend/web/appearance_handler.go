package web

import (
	"net/http"

	"finly/backend/domain"
	"finly/backend/services"
	"github.com/gin-gonic/gin"
)

// saveAppearance changes only the submitted values, so that two devices do not
// overwrite each other's choice.
func (s *Server) saveAppearance(c *gin.Context) {
	theme, hasTheme := c.GetPostForm("theme")
	accent, hasAccent := c.GetPostForm("accent")
	if !hasTheme && !hasAccent ||
		hasTheme && !services.ValidChoice(services.Themes, theme) ||
		hasAccent && !services.ValidChoice(services.Accents, accent) {
		c.String(http.StatusBadRequest, "invalid appearance")
		return
	}
	err := s.change(c, func(state *domain.Store) error {
		if hasTheme {
			state.Appearance.Theme = theme
		}
		if hasAccent {
			state.Appearance.Accent = accent
		}
		return nil
	})
	if err != nil {
		c.String(http.StatusInternalServerError, "could not save appearance")
		return
	}
	c.Status(http.StatusNoContent)
}
