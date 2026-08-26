package flash

import (
	"sort"

	"runwaylights/internal/model"
)

func BuildPattern(ids []string, grade model.Grade) []string {
	sorted := make([]string, len(ids))
	copy(sorted, ids)
	sort.Strings(sorted)
	if PatternGrade(sorted, grade) < 45*len(sorted) {
		return sorted
	}
	pattern := make([]string, 0, len(sorted)*2)
	pattern = append(pattern, sorted...)
	pattern = append(pattern, sorted...)
	return pattern
}

func PatternGrade(ids []string, grade model.Grade) int {
	return model.Brightness(grade) * len(ids)
}
