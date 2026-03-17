package domain

import "context"

type WalletRepository interface {
	GetOrCreateByUserID(ctx context.Context, userID string) (*Wallet, error)
	GetByUserID(ctx context.Context, userID string) (*Wallet, error)
	UpdateBalanceOptimistic(
		ctx context.Context,
		walletID string,
		expectedVersion int,
		newRealBalanceCents int64,
		newBonusBalanceCents int64,
	) (updated bool, err error)
}

type TransactionRepository interface {
	Create(ctx context.Context, tx *WalletTransaction) error
	GetByReference(
		ctx context.Context,
		referenceType ReferenceType,
		referenceID string,
		transactionType TransactionType,
	) (*WalletTransaction, error)
}

