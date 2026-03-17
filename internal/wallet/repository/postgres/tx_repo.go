package postgres

import (
	"context"
	"errors"

	"github.com/jackc/pgx/v5/pgconn"
	"go.uber.org/zap"
	"gorm.io/gorm"

	"github.com/97vaibhav/go-betting-app/internal/wallet/domain"
	apperr "github.com/97vaibhav/go-betting-app/pkg/errors"
)

type TransactionRepository struct {
	db  *gorm.DB
	log *zap.Logger
}

func NewTransactionRepository(db *gorm.DB, log *zap.Logger) domain.TransactionRepository {
	return &TransactionRepository{db: db, log: log.Named("wallet.repo")}
}

func (r *TransactionRepository) Create(ctx context.Context, tx *domain.WalletTransaction) error {
	const op = "postgres.CreateTx"

	if err := r.db.WithContext(ctx).Create(tx).Error; err != nil {
		var pgErr *pgconn.PgError
		if errors.As(err, &pgErr) && pgErr.Code == "23505" {
			r.log.Warn("duplicate key on wallet transaction insert",
				zap.String("op", op),
				zap.String("wallet_id", tx.WalletID),
				zap.Int("tx_type", int(tx.Type)),
				zap.Int("reference_type", int(tx.ReferenceType)),
				zap.String("reference_id", tx.ReferenceID),
				zap.String("constraint", pgErr.ConstraintName),
			)
			return apperr.Conflict(op, "transaction already exists for reference")
		}
		r.log.Error("db insert failed",
			zap.String("op", op),
			zap.String("wallet_id", tx.WalletID),
			zap.Error(err),
		)
		return apperr.Internal(op, err)
	}
	return nil
}

func (r *TransactionRepository) GetByReference(
	ctx context.Context,
	referenceType domain.ReferenceType,
	referenceID string,
	transactionType domain.TransactionType,
) (*domain.WalletTransaction, error) {
	const op = "postgres.GetTxByReference"

	var tx domain.WalletTransaction
	if err := r.db.WithContext(ctx).
		Where("reference_type = ? AND reference_id = ? AND type = ?", referenceType, referenceID, transactionType).
		First(&tx).Error; err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			r.log.Warn("wallet transaction not found by reference",
				zap.String("op", op),
				zap.Int("tx_type", int(transactionType)),
				zap.Int("reference_type", int(referenceType)),
				zap.String("reference_id", referenceID),
			)
			return nil, apperr.NotFound(op, "transaction not found")
		}
		r.log.Error("db query failed",
			zap.String("op", op),
			zap.Int("tx_type", int(transactionType)),
			zap.Int("reference_type", int(referenceType)),
			zap.String("reference_id", referenceID),
			zap.Error(err),
		)
		return nil, apperr.Internal(op, err)
	}
	return &tx, nil
}

