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

// LedgerRepository applies balance mutations and records the corresponding
// wallet transaction atomically (i.e., within a single database transaction),
// while enforcing idempotency on (reference_type, reference_id, type).
type LedgerRepository interface {
	Debit(
		ctx context.Context,
		userID string,
		amountCents int64,
		referenceType ReferenceType,
		referenceID string,
		description string,
	) (wallet *Wallet, tx *WalletTransaction, err error)

	Credit(
		ctx context.Context,
		userID string,
		amountCents int64,
		referenceType ReferenceType,
		referenceID string,
		description string,
	) (wallet *Wallet, tx *WalletTransaction, err error)
}

