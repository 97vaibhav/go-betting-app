package grpc

import (
	"context"
	"testing"
	"time"

	"github.com/google/uuid"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	bettingv1 "github.com/97vaibhav/go-betting-app/gen/go/betting/v1"
	"github.com/97vaibhav/go-betting-app/internal/betting/domain"
	"github.com/97vaibhav/go-betting-app/internal/betting/usecase"
	apperr "github.com/97vaibhav/go-betting-app/pkg/errors"
)

type mockBetUseCase struct {
	placeBetFunc      func(ctx context.Context, p usecase.PlaceBetParams) (*domain.BetSlip, error)
	getBetFunc        func(ctx context.Context, slipID string) (*domain.BetSlip, error)
	getBetHistoryFunc func(ctx context.Context, userID string, status *domain.BetStatus, limit int, pageToken string) ([]domain.BetSlip, string, error)
}

func (m *mockBetUseCase) PlaceBet(ctx context.Context, p usecase.PlaceBetParams) (*domain.BetSlip, error) {
	if m.placeBetFunc != nil {
		return m.placeBetFunc(ctx, p)
	}
	return nil, nil
}
func (m *mockBetUseCase) GetBet(ctx context.Context, slipID string) (*domain.BetSlip, error) {
	if m.getBetFunc != nil {
		return m.getBetFunc(ctx, slipID)
	}
	return nil, nil
}
func (m *mockBetUseCase) GetBetHistory(ctx context.Context, userID string, status *domain.BetStatus, limit int, pageToken string) ([]domain.BetSlip, string, error) {
	if m.getBetHistoryFunc != nil {
		return m.getBetHistoryFunc(ctx, userID, status, limit, pageToken)
	}
	return nil, "", nil
}

func TestPlaceBet_Handler(t *testing.T) {
	t.Parallel()

	userID := uuid.New().String()

	t.Run("success", func(t *testing.T) {
		uc := &mockBetUseCase{
			placeBetFunc: func(ctx context.Context, p usecase.PlaceBetParams) (*domain.BetSlip, error) {
				assert.Equal(t, userID, p.UserID)
				assert.Equal(t, int64(1000), p.TotalStakeCents)
				assert.Len(t, p.Legs, 1)

				return &domain.BetSlip{
					ID:              uuid.New().String(),
					UserID:          userID,
					BetType:         domain.BetTypeSingle,
					TotalStakeCents: 1000,
					Status:          domain.BetStatusPending,
					CreatedAt:       time.Now(),
				}, nil
			},
		}

		handler := NewServer(uc)
		req := &bettingv1.PlaceBetRequest{
			UserId:          userID,
			BetType:         bettingv1.BetType_BET_TYPE_SINGLE,
			TotalStakeCents: 1000,
			IdempotencyKey:  "test-idem-key",
			Legs: []*bettingv1.PlaceBetLeg{
				{
					SelectionId: uuid.New().String(),
					EventId:     uuid.New().String(),
					MarketType:  "1X2",
					StakeCents:  1000,
				},
			},
		}

		res, err := handler.PlaceBet(context.Background(), req)
		require.NoError(t, err)
		require.NotNil(t, res.BetSlip)
		assert.Equal(t, userID, res.BetSlip.UserId)
		assert.Equal(t, bettingv1.BetStatus_BET_STATUS_PENDING, res.BetSlip.Status)
	})

	t.Run("usecase error returns grpc error", func(t *testing.T) {
		uc := &mockBetUseCase{
			placeBetFunc: func(ctx context.Context, p usecase.PlaceBetParams) (*domain.BetSlip, error) {
				return nil, apperr.Validation("test", "invalid odds")
			},
		}

		handler := NewServer(uc)
		req := &bettingv1.PlaceBetRequest{
			UserId:  userID,
			BetType: bettingv1.BetType_BET_TYPE_SINGLE,
		}

		_, err := handler.PlaceBet(context.Background(), req)
		require.Error(t, err)
		// gRPC status translation check
		assert.Contains(t, err.Error(), "invalid odds")
	})
}
