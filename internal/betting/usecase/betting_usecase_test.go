package usecase

import (
	"context"
	"testing"

	"github.com/google/uuid"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"go.uber.org/zap/zaptest"

	"github.com/97vaibhav/go-betting-app/internal/betting/domain"
	apperr "github.com/97vaibhav/go-betting-app/pkg/errors"
)

type mockBetRepo struct {
	placeBetFunc             func(ctx context.Context, slip *domain.BetSlip) error
	getBetByIDFunc           func(ctx context.Context, slipID string) (*domain.BetSlip, error)
	getBetHistoryFunc        func(ctx context.Context, userID string, status *domain.BetStatus, limit int, pageToken string) ([]domain.BetSlip, string, error)
	isIdempotencyKeyUsedFunc func(ctx context.Context, key string) (bool, *domain.BetSlip, error)
}

func (m *mockBetRepo) PlaceBet(ctx context.Context, slip *domain.BetSlip) error {
	if m.placeBetFunc != nil {
		return m.placeBetFunc(ctx, slip)
	}
	return nil
}
func (m *mockBetRepo) GetBetByID(ctx context.Context, slipID string) (*domain.BetSlip, error) {
	if m.getBetByIDFunc != nil {
		return m.getBetByIDFunc(ctx, slipID)
	}
	return nil, nil
}
func (m *mockBetRepo) GetBetHistory(ctx context.Context, userID string, status *domain.BetStatus, limit int, pageToken string) ([]domain.BetSlip, string, error) {
	if m.getBetHistoryFunc != nil {
		return m.getBetHistoryFunc(ctx, userID, status, limit, pageToken)
	}
	return nil, "", nil
}
func (m *mockBetRepo) IsIdempotencyKeyUsed(ctx context.Context, key string) (bool, *domain.BetSlip, error) {
	if m.isIdempotencyKeyUsedFunc != nil {
		return m.isIdempotencyKeyUsedFunc(ctx, key)
	}
	return false, nil, nil
}

type mockOddsGateway struct {
	verifySelectionFunc func(ctx context.Context, selectionID string, eventID string) (*domain.OddsSelectionInfo, error)
}

func (m *mockOddsGateway) VerifySelection(ctx context.Context, selectionID string, eventID string) (*domain.OddsSelectionInfo, error) {
	if m.verifySelectionFunc != nil {
		return m.verifySelectionFunc(ctx, selectionID, eventID)
	}
	return nil, nil
}

type mockWalletGateway struct {
	reserveFundsFunc func(ctx context.Context, userID string, amountCents int64, referenceID string, description string) error
	creditFundsFunc  func(ctx context.Context, userID string, amountCents int64, referenceID string, description string) error
}

func (m *mockWalletGateway) ReserveFunds(ctx context.Context, userID string, amountCents int64, referenceID string, description string) error {
	if m.reserveFundsFunc != nil {
		return m.reserveFundsFunc(ctx, userID, amountCents, referenceID, description)
	}
	return nil
}
func (m *mockWalletGateway) CreditFunds(ctx context.Context, userID string, amountCents int64, referenceID string, description string) error {
	if m.creditFundsFunc != nil {
		return m.creditFundsFunc(ctx, userID, amountCents, referenceID, description)
	}
	return nil
}

func TestPlaceBet(t *testing.T) {
	t.Parallel()

	userID := uuid.New().String()
	eventID := uuid.New().String()
	selectionID := uuid.New().String()

	t.Run("success single bet", func(t *testing.T) {
		repo := &mockBetRepo{
			isIdempotencyKeyUsedFunc: func(ctx context.Context, key string) (bool, *domain.BetSlip, error) {
				return false, nil, nil
			},
			placeBetFunc: func(ctx context.Context, slip *domain.BetSlip) error {
				assert.Equal(t, int64(1000), slip.TotalStakeCents)
				assert.Equal(t, int64(1500), slip.PotentialPayoutCents)
				assert.Len(t, slip.Legs, 1)
				return nil
			},
		}
		odds := &mockOddsGateway{
			verifySelectionFunc: func(ctx context.Context, sID string, eID string) (*domain.OddsSelectionInfo, error) {
				return &domain.OddsSelectionInfo{
					SelectionID:  selectionID,
					EventID:      eventID,
					MarketType:   "1X2",
					Name:         "Home",
					OddsDecimal:  1.5,
					MarketStatus: "MARKET_STATUS_OPEN",
				}, nil
			},
		}
		wallet := &mockWalletGateway{
			reserveFundsFunc: func(ctx context.Context, uID string, amt int64, ref string, desc string) error {
				assert.Equal(t, userID, uID)
				assert.Equal(t, int64(1000), amt)
				return nil
			},
		}

		uc := NewBettingUseCase(repo, odds, wallet, zaptest.NewLogger(t))

		params := PlaceBetParams{
			UserID:          userID,
			BetType:         domain.BetTypeSingle,
			TotalStakeCents: 1000,
			IdempotencyKey:  "key1",
			Legs: []PlaceBetLegParam{
				{SelectionID: selectionID, EventID: eventID, MarketType: "1X2", StakeCents: 1000},
			},
		}

		slip, err := uc.PlaceBet(context.Background(), params)
		require.NoError(t, err)
		assert.NotNil(t, slip)
	})

	t.Run("accumulator requires 2 legs", func(t *testing.T) {
		uc := NewBettingUseCase(&mockBetRepo{}, &mockOddsGateway{}, &mockWalletGateway{}, zaptest.NewLogger(t))
		params := PlaceBetParams{
			UserID:          userID,
			BetType:         domain.BetTypeAccumulator,
			TotalStakeCents: 1000,
			Legs: []PlaceBetLegParam{
				{SelectionID: selectionID, EventID: eventID, MarketType: "1X2", StakeCents: 1000},
			},
		}
		_, err := uc.PlaceBet(context.Background(), params)
		require.Error(t, err)
		assert.Contains(t, err.Error(), "accumulator bets require at least 2 legs")
	})

	t.Run("insufficient funds", func(t *testing.T) {
		wallet := &mockWalletGateway{
			reserveFundsFunc: func(ctx context.Context, uID string, amt int64, ref string, desc string) error {
				return apperr.Validation("wallet", "insufficient funds")
			},
		}
		odds := &mockOddsGateway{
			verifySelectionFunc: func(ctx context.Context, sID string, eID string) (*domain.OddsSelectionInfo, error) {
				return &domain.OddsSelectionInfo{
					OddsDecimal:  2.0,
					MarketStatus: "MARKET_STATUS_OPEN",
				}, nil
			},
		}

		uc := NewBettingUseCase(&mockBetRepo{}, odds, wallet, zaptest.NewLogger(t))
		params := PlaceBetParams{
			UserID:          userID,
			BetType:         domain.BetTypeSingle,
			TotalStakeCents: 1000,
			Legs: []PlaceBetLegParam{
				{SelectionID: selectionID, EventID: eventID, MarketType: "1X2", StakeCents: 1000},
			},
		}
		_, err := uc.PlaceBet(context.Background(), params)
		require.Error(t, err)
		assert.Contains(t, err.Error(), "insufficient funds")
	})
	
	t.Run("market not open", func(t *testing.T) {
		odds := &mockOddsGateway{
			verifySelectionFunc: func(ctx context.Context, sID string, eID string) (*domain.OddsSelectionInfo, error) {
				return &domain.OddsSelectionInfo{
					OddsDecimal:  2.0,
					MarketStatus: "MARKET_STATUS_SUSPENDED",
				}, nil
			},
		}

		uc := NewBettingUseCase(&mockBetRepo{}, odds, &mockWalletGateway{}, zaptest.NewLogger(t))
		params := PlaceBetParams{
			UserID:          userID,
			BetType:         domain.BetTypeSingle,
			TotalStakeCents: 1000,
			Legs: []PlaceBetLegParam{
				{SelectionID: selectionID, EventID: eventID, MarketType: "1X2", StakeCents: 1000},
			},
		}
		_, err := uc.PlaceBet(context.Background(), params)
		require.Error(t, err)
		assert.Contains(t, err.Error(), "not open")
	})
}
