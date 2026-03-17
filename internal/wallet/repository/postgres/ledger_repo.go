package postgres

import (
	"context"
	"errors"
	"fmt"
	"time"

	"go.uber.org/zap"
	"gorm.io/gorm"
	"gorm.io/gorm/clause"

	"github.com/97vaibhav/go-betting-app/internal/wallet/domain"
	apperr "github.com/97vaibhav/go-betting-app/pkg/errors"
	"github.com/97vaibhav/go-betting-app/pkg/id"
)

type LedgerRepository struct {
	db  *gorm.DB
	log *zap.Logger

	maxRetries int
}

func NewLedgerRepository(db *gorm.DB, log *zap.Logger) domain.LedgerRepository {
	return &LedgerRepository{
		db:         db,
		log:        log.Named("wallet.repo"),
		maxRetries: 5,
	}
}

func (r *LedgerRepository) Debit(
	ctx context.Context,
	userID string,
	amountCents int64,
	referenceType domain.ReferenceType,
	referenceID string,
	description string,
) (*domain.Wallet, *domain.WalletTransaction, error) {
	const op = "postgres.Debit"
	return r.apply(ctx, op, domain.TransactionTypeDebit, userID, amountCents, referenceType, referenceID, description)
}

func (r *LedgerRepository) Credit(
	ctx context.Context,
	userID string,
	amountCents int64,
	referenceType domain.ReferenceType,
	referenceID string,
	description string,
) (*domain.Wallet, *domain.WalletTransaction, error) {
	const op = "postgres.Credit"
	return r.apply(ctx, op, domain.TransactionTypeCredit, userID, amountCents, referenceType, referenceID, description)
}

func (r *LedgerRepository) apply(
	ctx context.Context,
	op string,
	txType domain.TransactionType,
	userID string,
	amountCents int64,
	referenceType domain.ReferenceType,
	referenceID string,
	description string,
) (*domain.Wallet, *domain.WalletTransaction, error) {
	var outWallet *domain.Wallet
	var outTx *domain.WalletTransaction

	for attempt := 0; attempt < r.maxRetries; attempt++ {
		err := r.db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
			// 1) Ensure wallet exists (lazy-create).
			w, err := getOrCreateWalletTx(ctx, tx, userID)
			if err != nil {
				return err
			}

			// 2) Idempotency check: if tx already exists for the reference, return it.
			existing, err := getTxByReferenceTx(ctx, tx, referenceType, referenceID, txType)
			if err == nil {
				outWallet = w
				outTx = existing
				return nil
			}
			if apperr.GetKind(err) != apperr.KindNotFound {
				return apperr.Wrap(op, err)
			}

			// 3) Compute new balance and validate (debit cannot go negative).
			newReal := w.RealBalanceCents
			switch txType {
			case domain.TransactionTypeDebit:
				if w.RealBalanceCents < amountCents {
					return apperr.Validation(op, "insufficient funds")
				}
				newReal = w.RealBalanceCents - amountCents
			case domain.TransactionTypeCredit:
				newReal = w.RealBalanceCents + amountCents
			default:
				return apperr.Validation(op, "invalid transaction type")
			}

			// 4) Optimistic update guarded by version.
			updated, err := updateWalletBalanceOptimisticTx(ctx, tx, w.ID, w.Version, newReal, w.BonusBalanceCents)
			if err != nil {
				return apperr.Wrap(op, err)
			}
			if !updated {
				// Let outer loop retry; rollback this tx.
				return errOptimisticConflict
			}

			// 5) Insert ledger row (unique index is last line of defense).
			now := time.Now().UTC()
			newTx := &domain.WalletTransaction{
				ID:                id.New(),
				WalletID:          w.ID,
				Type:              txType,
				AmountCents:       amountCents,
				BalanceAfterCents: newReal,
				ReferenceType:     referenceType,
				ReferenceID:       referenceID,
				Description:       description,
				CreatedAt:         now,
			}

			if err := tx.WithContext(ctx).Create(newTx).Error; err != nil {
				// If we hit a unique constraint due to concurrent identical request,
				// treat it as idempotent success and fetch the existing tx.
				if isPgUniqueViolation(err) {
					existing, gerr := getTxByReferenceTx(ctx, tx, referenceType, referenceID, txType)
					if gerr == nil {
						outWallet = w
						outTx = existing
						return nil
					}
					return apperr.Wrap(op, err)
				}
				r.log.Error("db insert wallet transaction failed", zap.String("op", op), zap.Error(err))
				return apperr.Internal(op, err)
			}

			// Refresh wallet view (version incremented).
			w2, err := getWalletByUserIDTx(ctx, tx, userID)
			if err != nil {
				return apperr.Wrap(op, err)
			}
			outWallet = w2
			outTx = newTx
			return nil
		})

		if err == nil {
			return outWallet, outTx, nil
		}
		if errors.Is(err, errOptimisticConflict) {
			continue
		}
		return nil, nil, apperr.Wrap(op, err)
	}

	r.log.Warn("optimistic conflicts exceeded retries",
		zap.String("op", op),
		zap.String("user_id", userID),
		zap.Int("max_retries", r.maxRetries),
	)
	return nil, nil, apperr.Conflict(op, fmt.Sprintf("optimistic conflicts exceeded %d retries", r.maxRetries))
}

var errOptimisticConflict = errors.New("optimistic conflict")

func getOrCreateWalletTx(ctx context.Context, tx *gorm.DB, userID string) (*domain.Wallet, error) {
	const op = "postgres.getOrCreateWalletTx"

	w, err := getWalletByUserIDTx(ctx, tx, userID)
	if err == nil {
		return w, nil
	}
	if apperr.GetKind(err) != apperr.KindNotFound {
		return nil, apperr.Wrap(op, err)
	}

	now := time.Now().UTC()
	newWallet := &domain.Wallet{
		ID:                id.New(),
		UserID:            userID,
		Currency:          "USD",
		RealBalanceCents:  0,
		BonusBalanceCents: 0,
		Version:           1,
		CreatedAt:         now,
		UpdatedAt:         now,
	}

	if err := tx.WithContext(ctx).
		Clauses(clause.OnConflict{DoNothing: true}).
		Create(newWallet).Error; err != nil {
		return nil, apperr.Internal(op, err)
	}

	return getWalletByUserIDTx(ctx, tx, userID)
}

func getWalletByUserIDTx(ctx context.Context, tx *gorm.DB, userID string) (*domain.Wallet, error) {
	const op = "postgres.getWalletByUserIDTx"
	var w domain.Wallet
	if err := tx.WithContext(ctx).Where("user_id = ?", userID).First(&w).Error; err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, apperr.NotFound(op, "wallet not found")
		}
		return nil, apperr.Internal(op, err)
	}
	return &w, nil
}

func updateWalletBalanceOptimisticTx(
	ctx context.Context,
	tx *gorm.DB,
	walletID string,
	expectedVersion int,
	newRealBalanceCents int64,
	newBonusBalanceCents int64,
) (updated bool, err error) {
	const op = "postgres.updateWalletBalanceOptimisticTx"

	result := tx.WithContext(ctx).
		Model(&domain.Wallet{}).
		Where("wallet_id = ? AND version = ?", walletID, expectedVersion).
		Updates(map[string]any{
			"real_balance_cents":  newRealBalanceCents,
			"bonus_balance_cents": newBonusBalanceCents,
			"version":             gorm.Expr("version + 1"),
			"updated_at":          time.Now().UTC(),
		})
	if result.Error != nil {
		return false, apperr.Internal(op, result.Error)
	}
	return result.RowsAffected > 0, nil
}

func getTxByReferenceTx(
	ctx context.Context,
	tx *gorm.DB,
	referenceType domain.ReferenceType,
	referenceID string,
	transactionType domain.TransactionType,
) (*domain.WalletTransaction, error) {
	const op = "postgres.getTxByReferenceTx"
	var t domain.WalletTransaction
	if err := tx.WithContext(ctx).
		Where("reference_type = ? AND reference_id = ? AND type = ?", referenceType, referenceID, transactionType).
		First(&t).Error; err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, apperr.NotFound(op, "transaction not found")
		}
		return nil, apperr.Internal(op, err)
	}
	return &t, nil
}

func isPgUniqueViolation(err error) bool {
	// gorm wraps the underlying driver error; keep this logic centralized.
	type pgErr interface{ SQLState() string }
	var pe pgErr
	if errors.As(err, &pe) {
		return pe.SQLState() == "23505"
	}
	return false
}

