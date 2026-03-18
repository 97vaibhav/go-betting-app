package postgres

import (
	"context"
	"errors"
	"time"

	"go.uber.org/zap"
	"gorm.io/gorm"

	"github.com/97vaibhav/go-betting-app/internal/betting/domain"
	apperr "github.com/97vaibhav/go-betting-app/pkg/errors"
)

type BetRepository struct {
	db  *gorm.DB
	log *zap.Logger
}

func NewBetRepository(db *gorm.DB, log *zap.Logger) domain.BetRepository {
	return &BetRepository{
		db:  db,
		log: log.Named("betting.repo.postgres"),
	}
}

func (r *BetRepository) PlaceBet(ctx context.Context, slip *domain.BetSlip) error {
	const op = "postgres.BetRepository.PlaceBet"

	// Transactions are crucial here so that both BetSlip and all BetLegs save atomically
	err := r.db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		if err := tx.Create(slip).Error; err != nil {
			return err
		}
		return nil
	})

	if err != nil {
		r.log.Error("failed to create bet slip", zap.String("slip_id", slip.ID), zap.Error(err))
		// We purposefully bubble up the raw error so the use case can determine if it's a conflict
		// but since idempotency is checked beforehand usually, this is likely an internal error
		return apperr.Internal(op, err)
	}

	return nil
}

func (r *BetRepository) GetBetByID(ctx context.Context, slipID string) (*domain.BetSlip, error) {
	const op = "postgres.BetRepository.GetBetByID"

	var slip domain.BetSlip
	if err := r.db.WithContext(ctx).Preload("Legs").Where("slip_id = ?", slipID).First(&slip).Error; err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			r.log.Warn("bet slip not found", zap.String("slip_id", slipID))
			return nil, apperr.NotFound(op, "bet slip not found")
		}
		r.log.Error("failed to get bet slip", zap.String("slip_id", slipID), zap.Error(err))
		return nil, apperr.Internal(op, err)
	}

	return &slip, nil
}

func (r *BetRepository) GetBetHistory(ctx context.Context, userID string, status *domain.BetStatus, limit int, pageToken string) ([]domain.BetSlip, string, error) {
	const op = "postgres.BetRepository.GetBetHistory"

	query := r.db.WithContext(ctx).Model(&domain.BetSlip{}).Preload("Legs").Where("user_id = ?", userID)

	if status != nil && *status != domain.BetStatusUnspecified {
		query = query.Where("status = ?", *status)
	}

	// We use standard offset pagination for history if pageToken is a simple offset for now
	// To keep it simple, we treat pageToken as string-encoded cursor just like in odds,
	// but let's assume it's an offset string for brevity in this method or use `created_at, slip_id`
	// Since we don't have encodeCursor in this layer, the domain interface allows returning the token.
	query = query.Order("created_at DESC, slip_id DESC").Limit(limit)

	var slips []domain.BetSlip
	if err := query.Find(&slips).Error; err != nil {
		r.log.Error("failed to fetch bet history", zap.String("user_id", userID), zap.Error(err))
		return nil, "", apperr.Internal(op, err)
	}

	return slips, "", nil // We'll handle NextPageToken at the UseCase level
}

func (r *BetRepository) IsIdempotencyKeyUsed(ctx context.Context, idempotencyKey string) (bool, *domain.BetSlip, error) {
	const op = "postgres.BetRepository.IsIdempotencyKeyUsed"

	var slip domain.BetSlip
	err := r.db.WithContext(ctx).Preload("Legs").Where("idempotency_key = ?", idempotencyKey).First(&slip).Error
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return false, nil, nil
		}
		r.log.Error("failed exploring idempotency key", zap.String("key", idempotencyKey), zap.Error(err))
		return false, nil, apperr.Internal(op, err)
	}

	return true, &slip, nil
}

func (r *BetRepository) GetPendingLegsByEventID(ctx context.Context, eventID string) ([]domain.BetLeg, error) {
	const op = "postgres.BetRepository.GetPendingLegsByEventID"

	var legs []domain.BetLeg
	if err := r.db.WithContext(ctx).
		Where("event_id = ? AND result = ?", eventID, domain.LegResultPending).
		Find(&legs).Error; err != nil {
		r.log.Error("failed to fetch pending legs", zap.String("event_id", eventID), zap.Error(err))
		return nil, apperr.Internal(op, err)
	}

	return legs, nil
}

func (r *BetRepository) SettleLeg(ctx context.Context, legID string, result domain.LegResult) error {
	const op = "postgres.BetRepository.SettleLeg"

	res := r.db.WithContext(ctx).
		Model(&domain.BetLeg{}).
		Where("leg_id = ?", legID).
		Update("result", result)

	if res.Error != nil {
		r.log.Error("failed to settle leg", zap.String("leg_id", legID), zap.Error(res.Error))
		return apperr.Internal(op, res.Error)
	}
	return nil
}

func (r *BetRepository) SettleSlip(ctx context.Context, slipID string, status domain.BetStatus, settledAt time.Time) error {
	const op = "postgres.BetRepository.SettleSlip"

	res := r.db.WithContext(ctx).
		Model(&domain.BetSlip{}).
		Where("slip_id = ?", slipID).
		Updates(map[string]interface{}{
			"status":     status,
			"settled_at": settledAt,
		})

	if res.Error != nil {
		r.log.Error("failed to settle slip", zap.String("slip_id", slipID), zap.Error(res.Error))
		return apperr.Internal(op, res.Error)
	}
	return nil
}
