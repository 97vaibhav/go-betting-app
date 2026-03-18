package grader

import (
	"strings"

	"github.com/97vaibhav/go-betting-app/internal/betting/domain"
)

// OverUnderGrader grades Over/Under 2.5 Goals markets.
// Selections: "Over 2.5", "Under 2.5".
type OverUnderGrader struct{}

func (g OverUnderGrader) Grade(selectionName string, homeScore, awayScore int32) domain.LegResult {
	totalGoals := float64(homeScore + awayScore)

	name := strings.ToLower(selectionName)

	switch {
	case strings.HasPrefix(name, "over"):
		if totalGoals > 2.5 {
			return domain.LegResultWon
		}
		return domain.LegResultLost
	case strings.HasPrefix(name, "under"):
		if totalGoals < 2.5 {
			return domain.LegResultWon
		}
		return domain.LegResultLost
	default:
		return domain.LegResultVoid
	}
}
