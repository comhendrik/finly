package services

import (
	"regexp"
	"strings"

	"finly/backend/domain"
)

func compilePattern(pattern string) (*regexp.Regexp, error) {
	return regexp.Compile("(?i)" + strings.TrimSpace(pattern))
}

// MappedCategory returns the category whose pattern matches the name of an API
// expense. It is empty if none matches or the active month lacks the category.
func MappedCategory(state *domain.Store, name string) string {
	name = strings.TrimSpace(name)
	for _, mapping := range state.APIMappings {
		for _, pattern := range mapping.Names {
			if matcher, err := compilePattern(pattern); err == nil && matcher.MatchString(name) {
				month := Month(state, state.ActiveMonth)
				_, category, _ := findCategory(&month, mapping.Category)
				return category
			}
		}
	}
	return ""
}

// mergeMappings combines mappings of the same category and drops empty and
// repeated patterns.
func mergeMappings(mappings []domain.APIMapping) []domain.APIMapping {
	merged := make([]domain.APIMapping, 0, len(mappings))
	indexes := make(map[string]int)
	seen := make(map[string]bool)
	for _, mapping := range mappings {
		category := strings.TrimSpace(mapping.Category)
		if category == "" {
			continue
		}
		for _, pattern := range mapping.Names {
			pattern = strings.TrimSpace(pattern)
			if pattern == "" || seen[strings.ToLower(pattern)] {
				continue
			}
			seen[strings.ToLower(pattern)] = true
			index, exists := indexes[strings.ToLower(category)]
			if !exists {
				index = len(merged)
				indexes[strings.ToLower(category)] = index
				merged = append(merged, domain.APIMapping{ID: mapping.ID, Category: category})
			}
			merged[index].Names = append(merged[index].Names, pattern)
		}
	}
	return merged
}
