package services

import (
	"errors"
	"strings"

	"finly/backend/domain"
)

var ErrInvalidPattern = errors.New("invalid pattern")

// AmountEdit is a submitted fixed cost or category.
type AmountEdit struct {
	Name   string
	Amount float64
}

// MappingEdit is a submitted API mapping.
type MappingEdit struct {
	Category, Pattern string
}

// Edits describes changes to a list by ID. Entries that are neither changed nor
// deleted stay as they are.
type Edits[T any] struct {
	Changed map[string]T
	Deleted map[string]bool
	New     []T
}

type SettingsInput struct {
	Income     float64
	FixedCosts Edits[AmountEdit]
	Budgets    Edits[AmountEdit]
	Mappings   Edits[MappingEdit]
}

// UpdateSettings changes the active month and the API mappings. Invalid amounts
// and empty names are ignored, an invalid pattern rejects all changes.
func UpdateSettings(state *domain.Store, input SettingsInput) error {
	mappings, err := editMappings(state.APIMappings, input.Mappings)
	if err != nil {
		return err
	}
	month := Month(state, state.ActiveMonth)
	month.Income = input.Income
	month.FixedCosts = applyEdits(month.FixedCosts, input.FixedCosts, func(cost domain.FixedCost) string { return cost.ID },
		func(cost *domain.FixedCost, edit AmountEdit) bool {
			if edit.Name = strings.TrimSpace(edit.Name); edit.Name == "" || edit.Amount <= 0 {
				return false
			}
			cost.Name, cost.Amount = edit.Name, edit.Amount
			return true
		},
		func() domain.FixedCost { return domain.FixedCost{ID: newID()} })
	month.Budgets = applyEdits(month.Budgets, input.Budgets, func(budget domain.Budget) string { return budget.ID },
		func(budget *domain.Budget, edit AmountEdit) bool {
			if edit.Name = strings.TrimSpace(edit.Name); edit.Name == "" || edit.Amount < 0 {
				return false
			}
			budget.Name, budget.Category, budget.Amount = edit.Name, edit.Name, edit.Amount
			return true
		},
		func() domain.Budget { return domain.Budget{ID: newID(), Expenses: []domain.Expense{}} })
	state.APIMappings = mappings
	state.Months[state.ActiveMonth] = month
	return nil
}

func editMappings(current []domain.APIMapping, edits Edits[MappingEdit]) ([]domain.APIMapping, error) {
	var invalid error
	mappings := applyEdits(current, edits, func(mapping domain.APIMapping) string { return mapping.ID },
		func(mapping *domain.APIMapping, edit MappingEdit) bool {
			if _, err := compilePattern(edit.Pattern); err != nil {
				invalid = ErrInvalidPattern
			}
			mapping.Category, mapping.Names = edit.Category, []string{edit.Pattern}
			return true
		},
		func() domain.APIMapping { return domain.APIMapping{ID: newID()} })
	return mergeMappings(mappings), invalid
}

// applyEdits returns a changed copy of a list. change reports whether an edit
// is valid; an invalid one leaves the item alone or adds nothing.
func applyEdits[T, E any](current []T, edits Edits[E], id func(T) string, change func(*T, E) bool, create func() T) []T {
	updated := make([]T, 0, len(current)+len(edits.New))
	for _, item := range current {
		if edits.Deleted[id(item)] {
			continue
		}
		if edit, ok := edits.Changed[id(item)]; ok {
			change(&item, edit)
		}
		updated = append(updated, item)
	}
	for _, edit := range edits.New {
		if item := create(); change(&item, edit) {
			updated = append(updated, item)
		}
	}
	return updated
}
