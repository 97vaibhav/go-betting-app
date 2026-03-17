package usecase

import (
	"context"

	"go.uber.org/zap"

	"github.com/97vaibhav/go-betting-app/internal/wallet/domain"
)

// WalletUseCase defines the business operations for the wallet service.
// This interface enables handler unit tests to mock the use case.
type WalletUseCase interface {
	GetBalance(ctx context.Context, userID string) (*domain.Wallet, error)
	DebitFunds(ctx context.Context, p DebitFundsParams) (*domain.WalletTransaction, error)
	CreditFunds(ctx context.Context, p CreditFundsParams) (*domain.WalletTransaction, error)
	ReserveFunds(ctx context.Context, p ReserveFundsParams) (*domain.WalletTransaction, error)
}

type UseCase struct {
	walletRepo domain.WalletRepository
	ledgerRepo domain.LedgerRepository
	log        *zap.Logger
}

var _ WalletUseCase = (*UseCase)(nil)

func New(walletRepo domain.WalletRepository, ledgerRepo domain.LedgerRepository, log *zap.Logger) *UseCase {
	return &UseCase{
		walletRepo: walletRepo,
		ledgerRepo: ledgerRepo,
		log:        log.Named("wallet.usecase"),
	}
}

