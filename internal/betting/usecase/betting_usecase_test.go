package usecase

import (
	"context"
	"testing"
	"time"

	"github.com/google/uuid"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"go.uber.org/zap/zaptest"

	"github.com/97vaibhav/go-betting-app/internal/betting/domain"
	"github.com/97vaibhav/go-betting-app/internal/betting/grader"
	apperr "github.com/97vaibhav/go-betting-app/pkg/errors"
)

type mockBetRepo struct {
	placeBetFunc             func(ctx context.Context, slip *domain.BetSlip) error
	getBetByIDFunc           func(ctx context.Context, slipID string) (*domain.BetSlip, error)
	getBetHistoryFunc        func(ctx context.Context, userID string, status *domain.BetStatus, limit int, pageToken string) ([]domain.BetSlip, string, error)
	isIdempotencyKeyUsedFunc   func(ctx context.Context, key string) (bool, *domain.BetSlip, error)
	getPendingLegsFunc       func(ctx context.Context, eventID string) ([]domain.BetLeg, error)
	settleLegFunc            func(ctx context.Context, legID string, result domain.LegResult) error
	settleSlipFunc           func(ctx context.Context, slipID string, status domain.BetStatus, settledAt time.Time) error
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

func (m *mockBetRepo) GetPendingLegsByEventID(ctx context.Context, eventID string) ([]domain.BetLeg, error) {
	if m.getPendingLegsFunc != nil {
		return m.getPendingLegsFunc(ctx, eventID)
	}
	return nil, nil
}
func (m *mockBetRepo) SettleLeg(ctx context.Context, legID string, result domain.LegResult) error {
	if m.settleLegFunc != nil {
		return m.settleLegFunc(ctx, legID, result)
	}
	return nil
}
func (m *mockBetRepo) SettleSlip(ctx context.Context, slipID string, status domain.BetStatus, settledAt time.Time) error {
	if m.settleSlipFunc != nil {
		return m.settleSlipFunc(ctx, slipID, status, settledAt)
	}
	return nil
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

type mockBetPublisher struct {
	publishBetPlacedFunc  func(ctx context.Context, slip *domain.BetSlip) error
	publishBetSettledFunc func(ctx context.Context, slip *domain.BetSlip) error
}

func (m *mockBetPublisher) PublishBetPlaced(ctx context.Context, slip *domain.BetSlip) error {
	if m.publishBetPlacedFunc != nil {
		return m.publishBetPlacedFunc(ctx, slip)
	}
	return nil
}

func (m *mockBetPublisher) PublishBetSettled(ctx context.Context, slip *domain.BetSlip) error {
	if m.publishBetSettledFunc != nil {
		return m.publishBetSettledFunc(ctx, slip)
	}
	return nil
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

		uc := NewBettingUseCase(repo, odds, wallet, &mockBetPublisher{}, grader.NewDefaultRegistry(), zaptest.NewLogger(t))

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
		uc := NewBettingUseCase(&mockBetRepo{}, &mockOddsGateway{}, &mockWalletGateway{}, &mockBetPublisher{}, grader.NewDefaultRegistry(), zaptest.NewLogger(t))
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

		uc := NewBettingUseCase(&mockBetRepo{}, odds, wallet, &mockBetPublisher{}, grader.NewDefaultRegistry(), zaptest.NewLogger(t))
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

		uc := NewBettingUseCase(&mockBetRepo{}, odds, &mockWalletGateway{}, &mockBetPublisher{}, grader.NewDefaultRegistry(), zaptest.NewLogger(t))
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

func TestSettleBets(t *testing.T) {
	t.Parallel()

	eventID := "e1"
	slipID := "slip1"
	userID := "u1"

	t.Run("settle winning single bet", func(t *testing.T) {
		repo := &mockBetRepo{
			getPendingLegsFunc: func(ctx context.Context, eID string) ([]domain.BetLeg, error) {
				return []domain.BetLeg{
					{ID: "leg1", SlipID: slipID, MarketType: "1X2", SelectionName: "Home"},
				}, nil
			},
			settleLegFunc: func(ctx context.Context, legID string, result domain.LegResult) error {
				assert.Equal(t, domain.LegResultWon, result)
				return nil
			},
			getBetByIDFunc: func(ctx context.Context, sID string) (*domain.BetSlip, error) {
				return &domain.BetSlip{
					ID:                   slipID,
					UserID:               userID,
					Status:               domain.BetStatusPending,
					PotentialPayoutCents: 1500,
					Legs: []domain.BetLeg{
						{ID: "leg1", Result: domain.LegResultWon}, // Already updated in evaluateSlip
					},
				}, nil
			},
			settleSlipFunc: func(ctx context.Context, sID string, status domain.BetStatus, settledAt time.Time) error {
				assert.Equal(t, domain.BetStatusWon, status)
				return nil
			},
		}

		walletCalled := false
		wallet := &mockWalletGateway{
			creditFundsFunc: func(ctx context.Context, uID string, amt int64, ref string, desc string) error {
				assert.Equal(t, userID, uID)
				assert.Equal(t, int64(1500), amt)
				walletCalled = true
				return nil
			},
		}

		pubCalled := false
		pub := &mockBetPublisher{
			publishBetSettledFunc: func(ctx context.Context, slip *domain.BetSlip) error {
				assert.Equal(t, slipID, slip.ID)
				assert.Equal(t, domain.BetStatusWon, slip.Status)
				pubCalled = true
				return nil
			},
		}

		uc := NewBettingUseCase(repo, nil, wallet, pub, grader.NewDefaultRegistry(), zaptest.NewLogger(t))

		err := uc.SettleBets(context.Background(), eventID, 2, 1) // Home Win
		require.NoError(t, err)
		assert.True(t, walletCalled)
		assert.True(t, pubCalled)
	})
}
