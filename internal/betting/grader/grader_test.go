package grader

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/97vaibhav/go-betting-app/internal/betting/domain"
)

func TestGraders(t *testing.T) {
	t.Parallel()

	t.Run("MatchWinnerGrader", func(t *testing.T) {
		g := MatchWinnerGrader{}
		
		// Home Win
		assert.Equal(t, domain.LegResultWon, g.Grade("Home", 2, 1))
		assert.Equal(t, domain.LegResultLost, g.Grade("Home", 1, 2))
		assert.Equal(t, domain.LegResultLost, g.Grade("Home", 1, 1))

		// Draw
		assert.Equal(t, domain.LegResultWon, g.Grade("Draw", 1, 1))
		assert.Equal(t, domain.LegResultLost, g.Grade("Draw", 2, 1))

		// Away Win
		assert.Equal(t, domain.LegResultWon, g.Grade("Away", 0, 3))
		assert.Equal(t, domain.LegResultLost, g.Grade("Away", 1, 1))

		// Invalid Selection
		assert.Equal(t, domain.LegResultVoid, g.Grade("Unknown", 1, 0))
	})

	t.Run("OverUnderGrader", func(t *testing.T) {
		g := OverUnderGrader{}

		// Over 2.5
		assert.Equal(t, domain.LegResultWon, g.Grade("Over 2.5", 2, 1))  // 3 goals
		assert.Equal(t, domain.LegResultLost, g.Grade("Over 2.5", 1, 1)) // 2 goals
		assert.Equal(t, domain.LegResultWon, g.Grade("over", 3, 0))     // check prefix/case

		// Under 2.5
		assert.Equal(t, domain.LegResultWon, g.Grade("Under 2.5", 1, 1)) // 2 goals
		assert.Equal(t, domain.LegResultLost, g.Grade("Under 2.5", 2, 1)) // 3 goals
		assert.Equal(t, domain.LegResultWon, g.Grade("under", 0, 0))

		// Invalid
		assert.Equal(t, domain.LegResultVoid, g.Grade("Exactly 2", 1, 1))
	})

	t.Run("BTTSGrader", func(t *testing.T) {
		g := BTTSGrader{}

		// Yes
		assert.Equal(t, domain.LegResultWon, g.Grade("Yes", 1, 1))
		assert.Equal(t, domain.LegResultLost, g.Grade("Yes", 1, 0))
		assert.Equal(t, domain.LegResultLost, g.Grade("Yes", 0, 1))
		assert.Equal(t, domain.LegResultLost, g.Grade("Yes", 0, 0))

		// No
		assert.Equal(t, domain.LegResultWon, g.Grade("No", 1, 0))
		assert.Equal(t, domain.LegResultWon, g.Grade("No", 0, 0))
		assert.Equal(t, domain.LegResultLost, g.Grade("No", 1, 1))

		// Case insensitive
		assert.Equal(t, domain.LegResultWon, g.Grade("yes", 1, 2))
	})
}
