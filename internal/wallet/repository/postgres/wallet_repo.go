package postgres

import (
	"context"
	"errors"
	"time"

	"github.com/jackc/pgx/v5/pgconn"
	"go.uber.org/zap"
	"gorm.io/gorm"
	"gorm.io/gorm/clause"

	"github.com/97vaibhav/go-betting-app/internal/wallet/domain"
	apperr "github.com/97vaibhav/go-betting-app/pkg/errors"
	"github.com/97vaibhav/go-betting-app/pkg/id"
)

type WalletRepository struct {
	db  *gorm.DB
	log *zap.Logger
}

func NewWalletRepository(db *gorm.DB, log *zap.Logger) domain.WalletRepository {
	return &WalletRepository{db: db, log: log.Named("wallet.repo")}
}

func (r *WalletRepository) GetOrCreateByUserID(ctx context.Context, userID string) (*domain.Wallet, error) {
	const op = "postgres.GetOrCreateByUserID"

	w, err := r.GetByUserID(ctx, userID)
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

	if err := r.db.WithContext(ctx).
		Clauses(clause.OnConflict{DoNothing: true}).
		Create(newWallet).Error; err != nil {
		var pgErr *pgconn.PgError
		if errors.As(err, &pgErr) {
			r.log.Error("db insert failed",
				zap.String("op", op),
				zap.String("user_id", userID),
				zap.String("constraint", pgErr.ConstraintName),
				zap.Error(err),
			)
			return nil, apperr.Internal(op, err)
		}

		r.log.Error("db insert failed", zap.String("op", op), zap.String("user_id", userID), zap.Error(err))
		return nil, apperr.Internal(op, err)
	}

	// Whether we inserted or raced with another creator, fetch the canonical row.
	w, err = r.GetByUserID(ctx, userID)
	if err != nil {
		r.log.Error("db fetch after create failed", zap.String("op", op), zap.String("user_id", userID), zap.Error(err))
		return nil, apperr.Wrap(op, err)
	}
	return w, nil
}

func (r *WalletRepository) GetByUserID(ctx context.Context, userID string) (*domain.Wallet, error) {
	const op = "postgres.GetByUserID"

	var w domain.Wallet
	if err := r.db.WithContext(ctx).Where("user_id = ?", userID).First(&w).Error; err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			r.log.Warn("wallet not found", zap.String("op", op), zap.String("user_id", userID))
			return nil, apperr.NotFound(op, "wallet not found")
		}
		r.log.Error("db query failed", zap.String("op", op), zap.String("user_id", userID), zap.Error(err))
		return nil, apperr.Internal(op, err)
	}
	return &w, nil
}

func (r *WalletRepository) UpdateBalanceOptimistic(
	ctx context.Context,
	walletID string,
	expectedVersion int,
	newRealBalanceCents int64,
	newBonusBalanceCents int64,
) (updated bool, err error) {
	const op = "postgres.UpdateBalanceOptimistic"

	result := r.db.WithContext(ctx).
		Model(&domain.Wallet{}).
		Where("wallet_id = ? AND version = ?", walletID, expectedVersion).
		Updates(map[string]any{
			"real_balance_cents":  newRealBalanceCents,
			"bonus_balance_cents": newBonusBalanceCents,
			"version":             gorm.Expr("version + 1"),
			"updated_at":          time.Now().UTC(),
		})

	if result.Error != nil {
		r.log.Error("db optimistic update failed",
			zap.String("op", op),
			zap.String("wallet_id", walletID),
			zap.Int("expected_version", expectedVersion),
			zap.Error(result.Error),
		)
		return false, apperr.Internal(op, result.Error)
	}
	return result.RowsAffected > 0, nil
}

