package grader

import "github.com/97vaibhav/go-betting-app/internal/betting/domain"

// NewDefaultRegistry builds the default GraderRegistry with all supported market types.
// To add a new market, create a new grader file, implement MarketGrader, and register it here.
func NewDefaultRegistry() domain.GraderRegistry {
	return domain.GraderRegistry{
		"1X2":        MatchWinnerGrader{},
		"OVER_UNDER": OverUnderGrader{},
		"BTTS":       BTTSGrader{},
	}
}
