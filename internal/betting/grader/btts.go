package grader

import (
	"strings"

	"github.com/97vaibhav/go-betting-app/internal/betting/domain"
)

// BTTSGrader grades Both Teams To Score markets.
// Selections: "Yes", "No".
type BTTSGrader struct{}

func (g BTTSGrader) Grade(selectionName string, homeScore, awayScore int32) domain.LegResult {
	bothScored := homeScore > 0 && awayScore > 0

	name := strings.ToLower(selectionName)

	switch name {
	case "yes":
		if bothScored {
			return domain.LegResultWon
		}
		return domain.LegResultLost
	case "no":
		if !bothScored {
			return domain.LegResultWon
		}
		return domain.LegResultLost
	default:
		return domain.LegResultVoid
	}
}
