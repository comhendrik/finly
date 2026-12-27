package services

import (
	"slices"

	"finly/backend/domain"
)

// Choice is one value of a setting with its label.
type Choice struct{ Value, Label string }

// The colours themselves are defined in frontend/static/app.css.
var (
	Themes  = []Choice{{"light", "Hell"}, {"dark", "Dunkel"}, {"system", "Wie das Gerät"}}
	Accents = []Choice{
		{"green", "Petrol"}, {"blue", "Blau"}, {"cyan", "Türkis"}, {"indigo", "Indigo"},
		{"violet", "Violett"}, {"pink", "Pink"}, {"orange", "Orange"}, {"slate", "Grau"},
	}
)

func ValidChoice(choices []Choice, value string) bool {
	return slices.ContainsFunc(choices, func(choice Choice) bool { return choice.Value == value })
}

// ReadAppearance fills the gaps in the stored appearance with defaults.
func ReadAppearance(stored domain.Appearance) domain.Appearance {
	if !ValidChoice(Themes, stored.Theme) {
		stored.Theme = "system"
	}
	if !ValidChoice(Accents, stored.Accent) {
		stored.Accent = "green"
	}
	return stored
}
