package web

import (
	"net/http"

	"finly/backend/domain"
	"github.com/comhendrik/appkit/ui"
	"github.com/gin-gonic/gin"
)

// saveAppearance changes only the submitted values, so that two devices do not
// overwrite each other's choice.
func (s *Server) saveAppearance(c *gin.Context) {
	merged, ok := ui.Appearance(currentAccount(c).State.Appearance).Merge(ui.Appearance{Theme: c.PostForm("theme"), Accent: c.PostForm("accent")})
	if !ok {
		c.String(http.StatusBadRequest, "invalid appearance")
		return
	}
	err := s.change(c, func(state *domain.Store) error {
		state.Appearance = domain.Appearance(merged)
		return nil
	})
	if err != nil {
		c.String(http.StatusInternalServerError, "could not save appearance")
		return
	}
	c.Status(http.StatusNoContent)
}
