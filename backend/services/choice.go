package services

import "slices"

// Choice is one value of a setting with its label.
type Choice struct{ Value, Label string }

func ValidChoice(choices []Choice, value string) bool {
	return slices.ContainsFunc(choices, func(choice Choice) bool { return choice.Value == value })
}
