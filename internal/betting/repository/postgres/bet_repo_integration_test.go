//go:build integration

package postgres

import (
	"context"
	"fmt"
	"testing"

	"github.com/google/uuid"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"go.uber.org/zap"
	"gorm.io/driver/postgres"
	"gorm.io/gorm"
	gormlogger "gorm.io/gorm/logger"

	"github.com/97vaibhav/go-betting-app/internal/betting/domain"
	tcpostgres "github.com/testcontainers/testcontainers-go/modules/postgres"
)

func startTestPostgres(t *testing.T) (dsn string, cleanup func()) {
	t.Helper()

	ctx := context.Background()
	pgContainer, err := tcpostgres.Run(ctx, "postgres:16-alpine",
		tcpostgres.WithDatabase("betting_test"),
		tcpostgres.WithUsername("betting"),
		tcpostgres.WithPassword("secret"),
		tcpostgres.BasicWaitStrategies(),
	)
	require.NoError(t, err)

	port, err := pgContainer.MappedPort(ctx, "5432")
	require.NoError(t, err)
	dsn = fmt.Sprintf("postgres://betting:secret@127.0.0.1:%s/betting_test?sslmode=disable", port.Port())

	cleanup = func() {
		_ = pgContainer.Terminate(ctx)
	}
	return dsn, cleanup
}

func setupDB(t *testing.T, dsn string) (*gorm.DB, *zap.Logger) {
	log := zap.NewNop()
	db, err := gorm.Open(postgres.Open(dsn), &gorm.Config{
		Logger: gormlogger.Default.LogMode(gormlogger.Silent),
	})
	require.NoError(t, err)

	require.NoError(t, db.AutoMigrate(&domain.BetSlip{}, &domain.BetLeg{}))
	return db, log
}

func TestBetRepository_Integration(t *testing.T) {
	dsn, cleanup := startTestPostgres(t)
	defer cleanup()

	db, log := setupDB(t, dsn)
	repo := NewBetRepository(db, log)
	ctx := context.Background()

	userID := uuid.New().String()
	slipID := uuid.New().String()
	idemKey := "idem-123"

	slip := &domain.BetSlip{
		ID:                   slipID,
		UserID:               userID,
		BetType:              domain.BetTypeSingle,
		TotalStakeCents:      1000,
		PotentialPayoutCents: 1500,
		Status:               domain.BetStatusPending,
		IdempotencyKey:       &idemKey,
		Legs: []domain.BetLeg{
			{
				ID:              uuid.New().String(),
				SlipID:          slipID,
				SelectionID:     uuid.New().String(),
				EventID:         uuid.New().String(),
				MarketType:      "1X2",
				SelectionName:   "Home Team",
				OddsAtPlacement: 1.5,
				StakeCents:      1000,
				Result:          domain.LegResultPending,
			},
		},
	}

	t.Run("place bet successful", func(t *testing.T) {
		err := repo.PlaceBet(ctx, slip)
		require.NoError(t, err)
	})

	t.Run("idempotency check works", func(t *testing.T) {
		used, existingSlip, err := repo.IsIdempotencyKeyUsed(ctx, idemKey)
		require.NoError(t, err)
		assert.True(t, used)
		require.NotNil(t, existingSlip)
		assert.Equal(t, slipID, existingSlip.ID)
	})

	t.Run("get bet by id includes legs", func(t *testing.T) {
		fetched, err := repo.GetBetByID(ctx, slipID)
		require.NoError(t, err)
		require.NotNil(t, fetched)
		assert.Equal(t, slipID, fetched.ID)
		assert.Len(t, fetched.Legs, 1)
		assert.Equal(t, "1.5", fmt.Sprintf("%.1f", fetched.Legs[0].OddsAtPlacement))
	})

	t.Run("get bet history", func(t *testing.T) {
		slips, nextToken, err := repo.GetBetHistory(ctx, userID, nil, 10, "")
		require.NoError(t, err)
		assert.Empty(t, nextToken) // Not implemented full cursor yet
		assert.Len(t, slips, 1)
		assert.Equal(t, slipID, slips[0].ID)
		assert.Len(t, slips[0].Legs, 1)
	})
	
	t.Run("place bet throws conflict on duplicate slip ID", func(t *testing.T) {
		err := repo.PlaceBet(ctx, slip)
		require.Error(t, err)
	})
}
