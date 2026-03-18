package grpc

import (
	"context"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"go.uber.org/zap/zaptest"

	oddsv1 "github.com/97vaibhav/go-betting-app/gen/go/odds/v1"
	"github.com/97vaibhav/go-betting-app/internal/odds/domain"
	"github.com/97vaibhav/go-betting-app/internal/odds/usecase"
)

// To test the grpc handler, we can either mock OddsUseCase or just mock the repositories
// it wraps since OddsUseCase takes interfaces. Mocking the repos is easier inline.

type mockEventRepo struct {
	getEventsFunc func(ctx context.Context, status *domain.EventStatus, competition *string, limit int, cursorKickOff *time.Time, cursorID *string) ([]domain.FootballEvent, error)
}

func (m *mockEventRepo) GetEvents(ctx context.Context, status *domain.EventStatus, competition *string, limit int, cursorKickOff *time.Time, cursorID *string) ([]domain.FootballEvent, error) {
	if m.getEventsFunc != nil {
		return m.getEventsFunc(ctx, status, competition, limit, cursorKickOff, cursorID)
	}
	return nil, nil
}

func (m *mockEventRepo) UpdateEventResult(ctx context.Context, eventID string, homeScore, awayScore int32, status domain.EventStatus) (*domain.FootballEvent, error) {
	return nil, nil
}

type mockMarketRepo struct {
	getMarketsFunc   func(ctx context.Context, eventID string) ([]domain.Market, error)
	getSelectionFunc func(ctx context.Context, selectionID string) (*domain.Selection, error)
}

func (m *mockMarketRepo) GetMarketsByEventID(ctx context.Context, eventID string) ([]domain.Market, error) {
	if m.getMarketsFunc != nil {
		return m.getMarketsFunc(ctx, eventID)
	}
	return nil, nil
}

func (m *mockMarketRepo) GetSelectionByID(ctx context.Context, selectionID string) (*domain.Selection, error) {
	if m.getSelectionFunc != nil {
		return m.getSelectionFunc(ctx, selectionID)
	}
	return nil, nil
}

func TestServer_GetEvents(t *testing.T) {
	t.Parallel()

	events := []domain.FootballEvent{
		{ID: "e1", HomeTeam: "A", AwayTeam: "B", KickOffTime: time.Now()},
	}

	mockRepo := &mockEventRepo{
		getEventsFunc: func(ctx context.Context, status *domain.EventStatus, competition *string, limit int, cursorKickOff *time.Time, cursorID *string) ([]domain.FootballEvent, error) {
			return events, nil
		},
	}

	uc := usecase.NewOddsUseCase(mockRepo, nil, nil, zaptest.NewLogger(t))
	srv := NewServer(uc)

	req := &oddsv1.GetEventsRequest{
		PageSize: 10,
	}

	res, err := srv.GetEvents(context.Background(), req)
	require.NoError(t, err)
	assert.NotNil(t, res)
	assert.Len(t, res.Events, 1)
	assert.Equal(t, "e1", res.Events[0].EventId)
}

func TestServer_GetMarkets(t *testing.T) {
	t.Parallel()

	markets := []domain.Market{
		{ID: "m1", EventID: "e1", MarketType: "1X2"},
	}

	mockRepo := &mockMarketRepo{
		getMarketsFunc: func(ctx context.Context, eventID string) ([]domain.Market, error) {
			assert.Equal(t, "e1", eventID)
			return markets, nil
		},
	}

	uc := usecase.NewOddsUseCase(nil, mockRepo, nil, zaptest.NewLogger(t))
	srv := NewServer(uc)

	req := &oddsv1.GetMarketsRequest{
		EventId: "e1",
	}

	res, err := srv.GetMarkets(context.Background(), req)
	require.NoError(t, err)
	assert.NotNil(t, res)
	assert.Len(t, res.Markets, 1)
	assert.Equal(t, "m1", res.Markets[0].MarketId)
}

func TestServer_GetSelection(t *testing.T) {
	t.Parallel()

	selection := &domain.Selection{
		ID:          "s1",
		OddsDecimal: 1.5,
		Name:        "Home",
	}

	mockRepo := &mockMarketRepo{
		getSelectionFunc: func(ctx context.Context, selectionID string) (*domain.Selection, error) {
			assert.Equal(t, "s1", selectionID)
			return selection, nil
		},
	}

	uc := usecase.NewOddsUseCase(nil, mockRepo, nil, zaptest.NewLogger(t))
	srv := NewServer(uc)

	req := &oddsv1.GetSelectionRequest{
		SelectionId: "s1",
	}

	res, err := srv.GetSelection(context.Background(), req)
	require.NoError(t, err)
	assert.NotNil(t, res)
	assert.Equal(t, "s1", res.Selection.SelectionId)
	assert.Equal(t, "1.5000", res.Selection.OddsDecimal)
}
