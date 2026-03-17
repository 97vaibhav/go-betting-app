package usecase

import (
	"context"
	"testing"

	"github.com/stretchr/testify/require"
	"go.uber.org/zap"

	"github.com/97vaibhav/go-betting-app/internal/wallet/domain"
	apperr "github.com/97vaibhav/go-betting-app/pkg/errors"
)

type mockWalletRepo struct {
	getOrCreateFn func(ctx context.Context, userID string) (*domain.Wallet, error)
}

func (m *mockWalletRepo) GetOrCreateByUserID(ctx context.Context, userID string) (*domain.Wallet, error) {
	return m.getOrCreateFn(ctx, userID)
}

func (m *mockWalletRepo) GetByUserID(ctx context.Context, userID string) (*domain.Wallet, error) {
	return nil, apperr.Internal("mock", apperr.New("not implemented"))
}

func (m *mockWalletRepo) UpdateBalanceOptimistic(ctx context.Context, walletID string, expectedVersion int, newRealBalanceCents int64, newBonusBalanceCents int64) (bool, error) {
	return false, apperr.Internal("mock", apperr.New("not implemented"))
}

type mockLedgerRepo struct {
	debitFn  func(ctx context.Context, userID string, amountCents int64, referenceType domain.ReferenceType, referenceID string, description string) (*domain.Wallet, *domain.WalletTransaction, error)
	creditFn func(ctx context.Context, userID string, amountCents int64, referenceType domain.ReferenceType, referenceID string, description string) (*domain.Wallet, *domain.WalletTransaction, error)
}

func (m *mockLedgerRepo) Debit(ctx context.Context, userID string, amountCents int64, referenceType domain.ReferenceType, referenceID string, description string) (*domain.Wallet, *domain.WalletTransaction, error) {
	return m.debitFn(ctx, userID, amountCents, referenceType, referenceID, description)
}

func (m *mockLedgerRepo) Credit(ctx context.Context, userID string, amountCents int64, referenceType domain.ReferenceType, referenceID string, description string) (*domain.Wallet, *domain.WalletTransaction, error) {
	return m.creditFn(ctx, userID, amountCents, referenceType, referenceID, description)
}

func TestGetBalance_Validation(t *testing.T) {
	uc := New(&mockWalletRepo{
		getOrCreateFn: func(ctx context.Context, userID string) (*domain.Wallet, error) {
			t.Fatalf("repo should not be called")
			return nil, nil
		},
	}, &mockLedgerRepo{}, zap.NewNop())

	_, err := uc.GetBalance(context.Background(), "")
	require.Error(t, err)
	require.Equal(t, apperr.KindValidation, apperr.GetKind(err))
}

func TestGetBalance_LazyCreate(t *testing.T) {
	want := &domain.Wallet{ID: "w1", UserID: "u1", RealBalanceCents: 0, BonusBalanceCents: 0, Version: 1}

	uc := New(&mockWalletRepo{
		getOrCreateFn: func(ctx context.Context, userID string) (*domain.Wallet, error) {
			require.Equal(t, "u1", userID)
			return want, nil
		},
	}, &mockLedgerRepo{}, zap.NewNop())

	got, err := uc.GetBalance(context.Background(), "u1")
	require.NoError(t, err)
	require.Equal(t, want, got)
}

func TestDebitFunds_Validation(t *testing.T) {
	uc := New(&mockWalletRepo{getOrCreateFn: func(ctx context.Context, userID string) (*domain.Wallet, error) { return nil, nil }}, &mockLedgerRepo{
		debitFn: func(ctx context.Context, userID string, amountCents int64, referenceType domain.ReferenceType, referenceID string, description string) (*domain.Wallet, *domain.WalletTransaction, error) {
			t.Fatalf("repo should not be called")
			return nil, nil, nil
		},
	}, zap.NewNop())

	_, err := uc.DebitFunds(context.Background(), DebitFundsParams{
		UserID:        "u1",
		AmountCents:   -1,
		ReferenceType: domain.ReferenceTypeBet,
		ReferenceID:   "r1",
	})
	require.Error(t, err)
	require.Equal(t, apperr.KindValidation, apperr.GetKind(err))
}

func TestDebitFunds_HappyPath(t *testing.T) {
	wantTx := &domain.WalletTransaction{ID: "t1"}

	uc := New(&mockWalletRepo{getOrCreateFn: func(ctx context.Context, userID string) (*domain.Wallet, error) { return nil, nil }}, &mockLedgerRepo{
		debitFn: func(ctx context.Context, userID string, amountCents int64, referenceType domain.ReferenceType, referenceID string, description string) (*domain.Wallet, *domain.WalletTransaction, error) {
			require.Equal(t, "u1", userID)
			require.Equal(t, int64(500), amountCents)
			require.Equal(t, domain.ReferenceTypeBet, referenceType)
			require.Equal(t, "bet-1", referenceID)
			require.Equal(t, "stake", description)
			return &domain.Wallet{ID: "w1"}, wantTx, nil
		},
	}, zap.NewNop())

	got, err := uc.DebitFunds(context.Background(), DebitFundsParams{
		UserID:        "u1",
		AmountCents:   500,
		ReferenceType: domain.ReferenceTypeBet,
		ReferenceID:   "bet-1",
		Description:   "stake",
	})
	require.NoError(t, err)
	require.Equal(t, wantTx, got)
}

func TestCreditFunds_Validation(t *testing.T) {
	uc := New(&mockWalletRepo{getOrCreateFn: func(ctx context.Context, userID string) (*domain.Wallet, error) { return nil, nil }}, &mockLedgerRepo{
		creditFn: func(ctx context.Context, userID string, amountCents int64, referenceType domain.ReferenceType, referenceID string, description string) (*domain.Wallet, *domain.WalletTransaction, error) {
			t.Fatalf("repo should not be called")
			return nil, nil, nil
		},
	}, zap.NewNop())

	_, err := uc.CreditFunds(context.Background(), CreditFundsParams{
		UserID:        "u1",
		AmountCents:   0,
		ReferenceType: domain.ReferenceTypeDeposit,
		ReferenceID:   "r1",
	})
	require.Error(t, err)
	require.Equal(t, apperr.KindValidation, apperr.GetKind(err))
}

func TestCreditFunds_HappyPath(t *testing.T) {
	wantTx := &domain.WalletTransaction{ID: "t2"}

	uc := New(&mockWalletRepo{getOrCreateFn: func(ctx context.Context, userID string) (*domain.Wallet, error) { return nil, nil }}, &mockLedgerRepo{
		creditFn: func(ctx context.Context, userID string, amountCents int64, referenceType domain.ReferenceType, referenceID string, description string) (*domain.Wallet, *domain.WalletTransaction, error) {
			require.Equal(t, "u1", userID)
			require.Equal(t, int64(250), amountCents)
			require.Equal(t, domain.ReferenceTypeDeposit, referenceType)
			require.Equal(t, "dep-1", referenceID)
			require.Equal(t, "deposit", description)
			return &domain.Wallet{ID: "w1"}, wantTx, nil
		},
	}, zap.NewNop())

	got, err := uc.CreditFunds(context.Background(), CreditFundsParams{
		UserID:        "u1",
		AmountCents:   250,
		ReferenceType: domain.ReferenceTypeDeposit,
		ReferenceID:   "dep-1",
		Description:   "deposit",
	})
	require.NoError(t, err)
	require.Equal(t, wantTx, got)
}

func TestReserveFunds_Unimplemented(t *testing.T) {
	uc := New(&mockWalletRepo{getOrCreateFn: func(ctx context.Context, userID string) (*domain.Wallet, error) { return nil, nil }}, &mockLedgerRepo{}, zap.NewNop())

	_, err := uc.ReserveFunds(context.Background(), ReserveFundsParams{
		UserID:        "u1",
		AmountCents:   1,
		ReferenceType: domain.ReferenceTypeBet,
		ReferenceID:   "r1",
	})
	require.Error(t, err)
	require.Equal(t, apperr.KindUnimplemented, apperr.GetKind(err))
}

