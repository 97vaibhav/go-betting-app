package grpc

import (
	"context"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"

	walletv1 "github.com/97vaibhav/go-betting-app/gen/go/wallet/v1"
	"github.com/97vaibhav/go-betting-app/internal/wallet/domain"
	"github.com/97vaibhav/go-betting-app/internal/wallet/usecase"
	apperr "github.com/97vaibhav/go-betting-app/pkg/errors"
)

type mockWalletUseCase struct {
	getBalanceFn   func(ctx context.Context, userID string) (*domain.Wallet, error)
	debitFundsFn   func(ctx context.Context, p usecase.DebitFundsParams) (*domain.WalletTransaction, error)
	creditFundsFn  func(ctx context.Context, p usecase.CreditFundsParams) (*domain.WalletTransaction, error)
	reserveFundsFn func(ctx context.Context, p usecase.ReserveFundsParams) (*domain.WalletTransaction, error)
}

func (m *mockWalletUseCase) GetBalance(ctx context.Context, userID string) (*domain.Wallet, error) {
	if m.getBalanceFn != nil {
		return m.getBalanceFn(ctx, userID)
	}
	return nil, apperr.Internal("mock", nil)
}

func (m *mockWalletUseCase) DebitFunds(ctx context.Context, p usecase.DebitFundsParams) (*domain.WalletTransaction, error) {
	if m.debitFundsFn != nil {
		return m.debitFundsFn(ctx, p)
	}
	return nil, apperr.Internal("mock", nil)
}

func (m *mockWalletUseCase) CreditFunds(ctx context.Context, p usecase.CreditFundsParams) (*domain.WalletTransaction, error) {
	if m.creditFundsFn != nil {
		return m.creditFundsFn(ctx, p)
	}
	return nil, apperr.Internal("mock", nil)
}

func (m *mockWalletUseCase) ReserveFunds(ctx context.Context, p usecase.ReserveFundsParams) (*domain.WalletTransaction, error) {
	if m.reserveFundsFn != nil {
		return m.reserveFundsFn(ctx, p)
	}
	return nil, apperr.Internal("mock", nil)
}

func TestServer_GetBalance(t *testing.T) {
	t.Parallel()

	t.Run("success", func(t *testing.T) {
		t.Parallel()

		now := time.Now().UTC().Truncate(time.Second)
		mock := &mockWalletUseCase{
			getBalanceFn: func(_ context.Context, userID string) (*domain.Wallet, error) {
				assert.Equal(t, "user-1", userID)
				return &domain.Wallet{
					ID:                "wallet-1",
					UserID:            userID,
					Currency:          "USD",
					RealBalanceCents:  500,
					BonusBalanceCents: 0,
					Version:           2,
					CreatedAt:         now,
					UpdatedAt:         now,
				}, nil
			},
		}

		srv := NewServer(mock)
		resp, err := srv.GetBalance(context.Background(), &walletv1.GetBalanceRequest{UserId: "user-1"})
		require.NoError(t, err)
		require.NotNil(t, resp)
		require.NotNil(t, resp.Wallet)
		assert.Equal(t, "wallet-1", resp.Wallet.WalletId)
		assert.Equal(t, "user-1", resp.Wallet.UserId)
		assert.Equal(t, int64(500), resp.Wallet.RealBalanceCents)
		assert.Equal(t, int32(2), resp.Wallet.Version)
		assert.Equal(t, now.Unix(), resp.Wallet.CreatedAt.AsTime().Unix())
	})

	t.Run("validation error maps to invalid argument", func(t *testing.T) {
		t.Parallel()

		mock := &mockWalletUseCase{
			getBalanceFn: func(_ context.Context, _ string) (*domain.Wallet, error) {
				return nil, apperr.Validation("wallet.GetBalance", "user_id is required")
			},
		}

		srv := NewServer(mock)
		resp, err := srv.GetBalance(context.Background(), &walletv1.GetBalanceRequest{})
		require.Error(t, err)
		assert.Nil(t, resp)
		st, ok := status.FromError(err)
		require.True(t, ok)
		assert.Equal(t, codes.InvalidArgument, st.Code())
	})
}

func TestServer_DebitFunds(t *testing.T) {
	t.Parallel()

	t.Run("success maps reference type", func(t *testing.T) {
		t.Parallel()

		now := time.Now().UTC().Truncate(time.Second)
		mock := &mockWalletUseCase{
			debitFundsFn: func(_ context.Context, p usecase.DebitFundsParams) (*domain.WalletTransaction, error) {
				assert.Equal(t, "u1", p.UserID)
				assert.Equal(t, int64(100), p.AmountCents)
				assert.Equal(t, domain.ReferenceTypeBet, p.ReferenceType)
				assert.Equal(t, "ref-1", p.ReferenceID)
				return &domain.WalletTransaction{
					ID:               "tx-1",
					WalletID:         "w-1",
					Type:             domain.TransactionTypeDebit,
					AmountCents:      100,
					BalanceAfterCents: 900,
					ReferenceType:    p.ReferenceType,
					ReferenceID:      p.ReferenceID,
					Description:      p.Description,
					CreatedAt:        now,
				}, nil
			},
		}

		srv := NewServer(mock)
		resp, err := srv.DebitFunds(context.Background(), &walletv1.DebitFundsRequest{
			UserId:        "u1",
			AmountCents:   100,
			ReferenceId:   "ref-1",
			ReferenceType: walletv1.ReferenceType_REFERENCE_TYPE_BET,
			Description:   "bet stake",
		})
		require.NoError(t, err)
		require.NotNil(t, resp)
		assert.True(t, resp.Success)
		require.NotNil(t, resp.Transaction)
		assert.Equal(t, walletv1.TransactionType_TRANSACTION_TYPE_DEBIT, resp.Transaction.Type)
		assert.Equal(t, walletv1.ReferenceType_REFERENCE_TYPE_BET, resp.Transaction.ReferenceType)
	})
}

func TestServer_CreditFunds(t *testing.T) {
	t.Parallel()

	t.Run("success maps reference type", func(t *testing.T) {
		t.Parallel()

		now := time.Now().UTC().Truncate(time.Second)
		mock := &mockWalletUseCase{
			creditFundsFn: func(_ context.Context, p usecase.CreditFundsParams) (*domain.WalletTransaction, error) {
				assert.Equal(t, "u2", p.UserID)
				assert.Equal(t, int64(250), p.AmountCents)
				assert.Equal(t, domain.ReferenceTypeDeposit, p.ReferenceType)
				assert.Equal(t, "dep-1", p.ReferenceID)
				return &domain.WalletTransaction{
					ID:               "tx-2",
					WalletID:         "w-2",
					Type:             domain.TransactionTypeCredit,
					AmountCents:      250,
					BalanceAfterCents: 1250,
					ReferenceType:    p.ReferenceType,
					ReferenceID:      p.ReferenceID,
					Description:      p.Description,
					CreatedAt:        now,
				}, nil
			},
		}

		srv := NewServer(mock)
		resp, err := srv.CreditFunds(context.Background(), &walletv1.CreditFundsRequest{
			UserId:        "u2",
			AmountCents:   250,
			ReferenceId:   "dep-1",
			ReferenceType: walletv1.ReferenceType_REFERENCE_TYPE_DEPOSIT,
			Description:   "deposit",
		})
		require.NoError(t, err)
		require.NotNil(t, resp)
		assert.True(t, resp.Success)
		require.NotNil(t, resp.Transaction)
		assert.Equal(t, walletv1.TransactionType_TRANSACTION_TYPE_CREDIT, resp.Transaction.Type)
		assert.Equal(t, walletv1.ReferenceType_REFERENCE_TYPE_DEPOSIT, resp.Transaction.ReferenceType)
	})
}

func TestServer_ReserveFunds(t *testing.T) {
	t.Parallel()

	t.Run("unimplemented maps to unimplemented", func(t *testing.T) {
		t.Parallel()

		mock := &mockWalletUseCase{
			reserveFundsFn: func(_ context.Context, p usecase.ReserveFundsParams) (*domain.WalletTransaction, error) {
				assert.Equal(t, domain.ReferenceTypeUnspecified, p.ReferenceType)
				return nil, apperr.Unimplemented("wallet.ReserveFunds", "not implemented")
			},
		}

		srv := NewServer(mock)
		resp, err := srv.ReserveFunds(context.Background(), &walletv1.ReserveFundsRequest{
			UserId:      "u1",
			AmountCents: 10,
			ReferenceId: "r1",
			Description: "reserve",
		})
		require.Error(t, err)
		assert.Nil(t, resp)
		st, _ := status.FromError(err)
		assert.Equal(t, codes.Unimplemented, st.Code())
	})
}

