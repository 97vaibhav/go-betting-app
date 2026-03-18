package usecase

import (
	"context"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"go.uber.org/zap/zaptest"

	"github.com/97vaibhav/go-betting-app/internal/odds/domain"
	apperr "github.com/97vaibhav/go-betting-app/pkg/errors"
)

// Mocks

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

// Tests

func TestGetEvents(t *testing.T) {
	t.Parallel()

	t.Run("invalid cursor format", func(t *testing.T) {
		uc := NewOddsUseCase(nil, nil, nil, zaptest.NewLogger(t))
		
		res, err := uc.GetEvents(context.Background(), nil, nil, 10, "invalid-base64")
		require.Error(t, err)
		assert.Nil(t, res)
		
		var appErr *apperr.Error
		require.ErrorAs(t, err, &appErr)
		assert.Equal(t, apperr.KindValidation, appErr.Kind)
	})

	t.Run("fetches first page successfully", func(t *testing.T) {
		t.Parallel()

		events := []domain.FootballEvent{
			{ID: "e1", KickOffTime: time.Now()},
			{ID: "e2", KickOffTime: time.Now().Add(time.Hour)},
		}

		mockRepo := &mockEventRepo{
			getEventsFunc: func(ctx context.Context, status *domain.EventStatus, competition *string, limit int, cursorKickOff *time.Time, cursorID *string) ([]domain.FootballEvent, error) {
				assert.Equal(t, 21, limit) // 20 (default) + 1
				return events, nil
			},
		}

		uc := NewOddsUseCase(mockRepo, nil, nil, zaptest.NewLogger(t))
		
		res, err := uc.GetEvents(context.Background(), nil, nil, 20, "")
		require.NoError(t, err)
		assert.NotNil(t, res)
		assert.Len(t, res.Events, 2)
		assert.Empty(t, res.NextPageToken)
	})

	t.Run("handles next page token", func(t *testing.T) {
		t.Parallel()

		// Generate 3 events, we only ask for 2. The 3rd tells us there's a next page.
		events := []domain.FootballEvent{
			{ID: "e1", KickOffTime: time.Now()},
			{ID: "e2", KickOffTime: time.Now().Add(time.Hour)},
			{ID: "e3", KickOffTime: time.Now().Add(2 * time.Hour)},
		}

		mockRepo := &mockEventRepo{
			getEventsFunc: func(ctx context.Context, status *domain.EventStatus, competition *string, limit int, cursorKickOff *time.Time, cursorID *string) ([]domain.FootballEvent, error) {
				assert.Equal(t, 3, limit) // 2 + 1
				return events, nil
			},
		}

		uc := NewOddsUseCase(mockRepo, nil, nil, zaptest.NewLogger(t))
		
		res, err := uc.GetEvents(context.Background(), nil, nil, 2, "")
		require.NoError(t, err)
		assert.NotNil(t, res)
		assert.Len(t, res.Events, 2)
		assert.NotEmpty(t, res.NextPageToken)

		// Next token should match the last returned event (e2)
		expectedToken := encodeCursor(events[1].KickOffTime, events[1].ID)
		assert.Equal(t, expectedToken, res.NextPageToken)
	})
	
	t.Run("handles paginated fetch with valid token", func(t *testing.T) {
		t.Parallel()

		kickOff := time.Now()
		token := encodeCursor(kickOff, "e3")

		events := []domain.FootballEvent{
			{ID: "e4", KickOffTime: kickOff.Add(time.Hour)},
		}

		mockRepo := &mockEventRepo{
			getEventsFunc: func(ctx context.Context, status *domain.EventStatus, competition *string, limit int, cursorKickOff *time.Time, cursorID *string) ([]domain.FootballEvent, error) {
				assert.Equal(t, 21, limit) // 20 + 1
				assert.NotNil(t, cursorKickOff)
				assert.NotNil(t, cursorID)
				assert.Equal(t, kickOff.UnixNano(), cursorKickOff.UnixNano())
				assert.Equal(t, "e3", *cursorID)
				return events, nil
			},
		}

		uc := NewOddsUseCase(mockRepo, nil, nil, zaptest.NewLogger(t))
		
		res, err := uc.GetEvents(context.Background(), nil, nil, 0, token) // 0 should use default 20
		require.NoError(t, err)
		assert.Len(t, res.Events, 1)
		assert.Empty(t, res.NextPageToken)
	})
}

func TestGetMarkets(t *testing.T) {
	t.Parallel()

	t.Run("empty event id", func(t *testing.T) {
		uc := NewOddsUseCase(nil, nil, nil, zaptest.NewLogger(t))
		
		res, err := uc.GetMarkets(context.Background(), "")
		require.Error(t, err)
		assert.Nil(t, res)
	})

	t.Run("success", func(t *testing.T) {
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

		uc := NewOddsUseCase(nil, mockRepo, nil, zaptest.NewLogger(t))
		
		res, err := uc.GetMarkets(context.Background(), "e1")
		require.NoError(t, err)
		assert.Len(t, res, 1)
		assert.Equal(t, "m1", res[0].ID)
	})
}

func TestGetSelection(t *testing.T) {
	t.Parallel()

	t.Run("empty selection id", func(t *testing.T) {
		uc := NewOddsUseCase(nil, nil, nil, zaptest.NewLogger(t))
		
		res, err := uc.GetSelection(context.Background(), "")
		require.Error(t, err)
		assert.Nil(t, res)
	})

	t.Run("success", func(t *testing.T) {
		t.Parallel()

		selection := &domain.Selection{ID: "s1", OddsDecimal: 1.50}

		mockRepo := &mockMarketRepo{
			getSelectionFunc: func(ctx context.Context, selectionID string) (*domain.Selection, error) {
				assert.Equal(t, "s1", selectionID)
				return selection, nil
			},
		}

		uc := NewOddsUseCase(nil, mockRepo, nil, zaptest.NewLogger(t))
		
		res, err := uc.GetSelection(context.Background(), "s1")
		require.NoError(t, err)
		assert.NotNil(t, res)
		assert.Equal(t, "s1", res.ID)
		assert.Equal(t, 1.50, res.OddsDecimal)
	})
}
