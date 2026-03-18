package grader

import "github.com/97vaibhav/go-betting-app/internal/betting/domain"

// MatchWinnerGrader grades 1X2 (Match Winner) markets.
// Selections: "Home", "Draw", "Away".
type MatchWinnerGrader struct{}

func (g MatchWinnerGrader) Grade(selectionName string, homeScore, awayScore int32) domain.LegResult {
	switch selectionName {
	case "Home":
		if homeScore > awayScore {
			return domain.LegResultWon
		}
		return domain.LegResultLost
	case "Draw":
		if homeScore == awayScore {
			return domain.LegResultWon
		}
		return domain.LegResultLost
	case "Away":
		if awayScore > homeScore {
			return domain.LegResultWon
		}
		return domain.LegResultLost
	default:
		return domain.LegResultVoid
	}
}
