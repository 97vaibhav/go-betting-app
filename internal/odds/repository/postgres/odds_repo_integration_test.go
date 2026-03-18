//go:build integration

package postgres

import (
	"context"
	"fmt"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"go.uber.org/zap"
	"gorm.io/driver/postgres"
	"gorm.io/gorm"
	gormlogger "gorm.io/gorm/logger"

	"github.com/97vaibhav/go-betting-app/internal/odds/domain"
	tcpostgres "github.com/testcontainers/testcontainers-go/modules/postgres"
)

func startTestPostgres(t *testing.T) (dsn string, cleanup func()) {
	t.Helper()

	ctx := context.Background()
	pgContainer, err := tcpostgres.Run(ctx, "postgres:16-alpine",
		tcpostgres.WithDatabase("odds_test"),
		tcpostgres.WithUsername("betting"),
		tcpostgres.WithPassword("betting_secret"),
		tcpostgres.BasicWaitStrategies(),
	)
	require.NoError(t, err)

	port, err := pgContainer.MappedPort(ctx, "5432")
	require.NoError(t, err)
	dsn = fmt.Sprintf("postgres://betting:betting_secret@127.0.0.1:%s/odds_test?sslmode=disable", port.Port())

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

	require.NoError(t, db.AutoMigrate(&domain.FootballEvent{}, &domain.Market{}, &domain.Selection{}))
	return db, log
}

func TestEventRepository_GetEvents(t *testing.T) {
	dsn, cleanup := startTestPostgres(t)
	defer cleanup()

	db, log := setupDB(t, dsn)
	repo := NewEventRepository(db, log)
	ctx := context.Background()

	var events = []domain.FootballEvent{
		{
			ID:          "11111111-1111-1111-1111-111111111111",
			HomeTeam:    "Arsenal",
			AwayTeam:    "Chelsea",
			Competition: "Premier League",
			KickOffTime: time.Now().Add(time.Hour).UTC(),
			Status:      domain.EventStatusUpcoming,
		},
		{
			ID:          "22222222-2222-2222-2222-222222222222",
			HomeTeam:    "Man City",
			AwayTeam:    "Liverpool",
			Competition: "Premier League",
			KickOffTime: time.Now().Add(2 * time.Hour).UTC(),
			Status:      domain.EventStatusUpcoming,
		},
		{
			ID:          "33333333-3333-3333-3333-333333333333",
			HomeTeam:    "Real Madrid",
			AwayTeam:    "Barcelona",
			Competition: "La Liga",
			KickOffTime: time.Now().Add(-time.Hour).UTC(),
			Status:      domain.EventStatusLive,
		},
	}

	for _, e := range events {
		require.NoError(t, db.Create(&e).Error)
	}

	t.Run("fetch all with limit", func(t *testing.T) {
		got, err := repo.GetEvents(ctx, nil, nil, 10, nil, nil)
		require.NoError(t, err)
		assert.Len(t, got, 3)
	})

	t.Run("filter by status", func(t *testing.T) {
		status := domain.EventStatusLive
		got, err := repo.GetEvents(ctx, &status, nil, 10, nil, nil)
		require.NoError(t, err)
		assert.Len(t, got, 1)
		assert.Equal(t, "33333333-3333-3333-3333-333333333333", got[0].ID)
	})

	t.Run("filter by competition", func(t *testing.T) {
		comp := "La Liga"
		got, err := repo.GetEvents(ctx, nil, &comp, 10, nil, nil)
		require.NoError(t, err)
		assert.Len(t, got, 1)
		assert.Equal(t, "33333333-3333-3333-3333-333333333333", got[0].ID)
	})

	t.Run("cursor pagination", func(t *testing.T) {
		// First fetch ordered by kickoff time
		got, err := repo.GetEvents(ctx, nil, nil, 2, nil, nil)
		require.NoError(t, err)
		assert.Len(t, got, 2)
		// Assuming 33333333-3333-3333-3333-333333333333 is first (kick off 1 hour ago)
		assert.Equal(t, "33333333-3333-3333-3333-333333333333", got[0].ID)
		assert.Equal(t, "11111111-1111-1111-1111-111111111111", got[1].ID)

		// Fetch next page
		cursorKO := got[1].KickOffTime
		cursorID := got[1].ID
		
		gotNext, err := repo.GetEvents(ctx, nil, nil, 2, &cursorKO, &cursorID)
		require.NoError(t, err)
		assert.Len(t, gotNext, 1)
		assert.Equal(t, "22222222-2222-2222-2222-222222222222", gotNext[0].ID)
	})
}

func TestMarketRepository_Integration(t *testing.T) {
	dsn, cleanup := startTestPostgres(t)
	defer cleanup()

	db, log := setupDB(t, dsn)
	repo := NewMarketRepository(db, log)
	ctx := context.Background()

	// Need an event first
	event := domain.FootballEvent{
		ID:          "aaaaaaaa-aaaa-aaaa-aaaa-aaaaaaaaaaaa",
		HomeTeam:    "Team A",
		AwayTeam:    "Team B",
		Competition: "Test Comp",
		KickOffTime: time.Now().Add(time.Hour),
		Status:      domain.EventStatusUpcoming,
	}
	require.NoError(t, db.Create(&event).Error)

	market := domain.Market{
		ID:         "bbbbbbbb-bbbb-bbbb-bbbb-bbbbbbbbbbbb",
		EventID:    "aaaaaaaa-aaaa-aaaa-aaaa-aaaaaaaaaaaa",
		MarketType: "1X2",
		Status:     domain.MarketStatusOpen,
		Selections: []domain.Selection{
			{ID: "cccccccc-cccc-cccc-cccc-cccccccccccc", Name: "Team A", OddsDecimal: 1.5},
			{ID: "dddddddd-dddd-dddd-dddd-dddddddddddd", Name: "Draw", OddsDecimal: 3.5},
			{ID: "eeeeeeee-eeee-eeee-eeee-eeeeeeeeeeee", Name: "Team B", OddsDecimal: 6.0},
		},
	}
	require.NoError(t, db.Create(&market).Error)

	t.Run("get markets by event id", func(t *testing.T) {
		got, err := repo.GetMarketsByEventID(ctx, "aaaaaaaa-aaaa-aaaa-aaaa-aaaaaaaaaaaa")
		require.NoError(t, err)
		assert.Len(t, got, 1)
		assert.Equal(t, "bbbbbbbb-bbbb-bbbb-bbbb-bbbbbbbbbbbb", got[0].ID)
		assert.Len(t, got[0].Selections, 3)
	})

	t.Run("get multiple markets preloaded", func(t *testing.T) {
		m2 := domain.Market{
			ID:         "ffffffff-ffff-ffff-ffff-ffffffffffff",
			EventID:    "aaaaaaaa-aaaa-aaaa-aaaa-aaaaaaaaaaaa",
			MarketType: "OverUnder",
			Status:     domain.MarketStatusOpen,
			Selections: []domain.Selection{
				{ID: "11111111-2222-3333-4444-555555555555", Name: "Over 2.5", OddsDecimal: 1.8},
				{ID: "22222222-3333-4444-5555-666666666666", Name: "Under 2.5", OddsDecimal: 2.0},
			},
		}
		require.NoError(t, db.Create(&m2).Error)

		got, err := repo.GetMarketsByEventID(ctx, "aaaaaaaa-aaaa-aaaa-aaaa-aaaaaaaaaaaa")
		require.NoError(t, err)
		assert.Len(t, got, 2)
	})

	t.Run("get selection by id", func(t *testing.T) {
		got, err := repo.GetSelectionByID(ctx, "cccccccc-cccc-cccc-cccc-cccccccccccc")
		require.NoError(t, err)
		require.NotNil(t, got)
		assert.Equal(t, "cccccccc-cccc-cccc-cccc-cccccccccccc", got.ID)
		assert.Equal(t, 1.5, got.OddsDecimal)
	})

	t.Run("get selection not found", func(t *testing.T) {
		got, err := repo.GetSelectionByID(ctx, "00000000-0000-0000-0000-000000000000")
		require.Error(t, err)
		assert.Nil(t, got)
		assert.Contains(t, err.Error(), "not found")
	})
}
