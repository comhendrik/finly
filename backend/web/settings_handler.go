package web

import (
	"errors"
	"net/http"

	"finly/backend/domain"
	"finly/backend/services"
	"github.com/gin-gonic/gin"
)

func (s *Server) saveSettings(c *gin.Context) {
	if err := c.Request.ParseForm(); err != nil {
		c.String(http.StatusBadRequest, "invalid form data")
		return
	}
	values := formLists(c.Request.PostForm)
	amount := func(prefix string) func(int) services.AmountEdit {
		return func(i int) services.AmountEdit {
			return services.AmountEdit{Name: values.at(prefix+"_name", i), Amount: parseAmount(values.at(prefix+"_amount", i))}
		}
	}
	mapping := func(prefix string) func(int) services.MappingEdit {
		return func(i int) services.MappingEdit {
			return services.MappingEdit{Category: values.at(prefix+"_category", i), Pattern: values.at(prefix+"_pattern", i)}
		}
	}
	input := services.SettingsInput{
		Income:     parseAmount(c.PostForm("income")),
		FixedCosts: readEdits(values, "fixed", "name", amount),
		Budgets:    readEdits(values, "budget", "name", amount),
		Mappings:   readEdits(values, "mapping", "category", mapping),
	}
	err := s.change(c, func(state *domain.Store) error { return services.UpdateSettings(state, input) })
	switch {
	case errors.Is(err, services.ErrInvalidPattern):
		c.String(http.StatusBadRequest, "Ungültiges Regex-Muster im API-Mapping.")
	case err != nil:
		c.String(http.StatusInternalServerError, "could not save settings")
	default:
		redirectAfterSave(c)
	}
}

// formLists holds form fields that are repeated for every row.
type formLists map[string][]string

func (f formLists) at(key string, index int) string {
	if index >= len(f[key]) {
		return ""
	}
	return f[key][index]
}

// readEdits reads the rows of a settings list. The fields of existing entries
// start with kind, those of new ones with "new_" and kind; field is one that
// every new row has.
func readEdits[T any](values formLists, kind, field string, row func(prefix string) func(int) T) services.Edits[T] {
	edits := services.Edits[T]{Changed: make(map[string]T), Deleted: make(map[string]bool)}
	for i, id := range values[kind+"_id"] {
		edits.Changed[id] = row(kind)(i)
	}
	for _, id := range values["delete_"+kind+"_id"] {
		edits.Deleted[id] = true
	}
	for i := range values["new_"+kind+"_"+field] {
		edits.New = append(edits.New, row("new_"+kind)(i))
	}
	return edits
}

func (s *Server) setActiveMonth(c *gin.Context) {
	month := c.PostForm("active_month")
	err := s.change(c, func(state *domain.Store) error {
		return services.ChangeActiveMonth(state, month, c.PostForm("skip_closing") == "yes")
	})
	switch {
	case errors.Is(err, services.ErrInvalidMonth):
		c.String(http.StatusBadRequest, "invalid month")
	case errors.Is(err, services.ErrClosingRequired):
		c.Redirect(http.StatusSeeOther, "/?tab=closing&next="+month)
	case err != nil:
		c.String(http.StatusInternalServerError, "could not save active month")
	default:
		c.Redirect(http.StatusSeeOther, "/?tab=settings&saved=Aktiver+Monat+geändert")
	}
}

func (s *Server) deleteMonthData(c *gin.Context) {
	err := s.change(c, func(state *domain.Store) error { return services.DeleteMonth(state, c.PostForm("month")) })
	switch {
	case errors.Is(err, services.ErrInvalidMonth):
		c.String(http.StatusBadRequest, "invalid month")
	case err != nil:
		c.String(http.StatusInternalServerError, "could not delete month data")
	default:
		c.Redirect(http.StatusSeeOther, "/?tab=settings&saved=Monatsdaten+gelöscht")
	}
}
