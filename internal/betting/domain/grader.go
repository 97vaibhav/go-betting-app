package domain

// MarketGrader knows how to grade a single bet leg for a specific market type.
// To add a new market type, implement this interface and register it in the GraderRegistry.
type MarketGrader interface {
	// Grade determines whether a selection won, lost, or was voided given the match scores.
	// selectionName is the name used at bet placement time (e.g. "Home", "Over 2.5", "Yes").
	Grade(selectionName string, homeScore, awayScore int32) LegResult
}

// GraderRegistry maps market_type strings to their grader implementations.
type GraderRegistry map[string]MarketGrader
