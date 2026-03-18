package postgres

import (
	"context"
	"errors"

	"go.uber.org/zap"
	"gorm.io/gorm"

	"github.com/97vaibhav/go-betting-app/internal/odds/domain"
	apperr "github.com/97vaibhav/go-betting-app/pkg/errors"
)

type MarketRepository struct {
	db  *gorm.DB
	log *zap.Logger
}

func NewMarketRepository(db *gorm.DB, log *zap.Logger) domain.MarketRepository {
	return &MarketRepository{
		db:  db,
		log: log.Named("odds.repo.market"),
	}
}

func (r *MarketRepository) GetMarketsByEventID(ctx context.Context, eventID string) ([]domain.Market, error) {
	const op = "postgres.MarketRepository.GetMarketsByEventID"

	var markets []domain.Market
	if err := r.db.WithContext(ctx).Preload("Selections").Where("event_id = ?", eventID).Find(&markets).Error; err != nil {
		r.log.Error("failed to fetch markets", zap.String("op", op), zap.String("event_id", eventID), zap.Error(err))
		return nil, apperr.Internal(op, err)
	}

	return markets, nil
}

func (r *MarketRepository) GetSelectionByID(ctx context.Context, selectionID string) (*domain.Selection, error) {
	const op = "postgres.MarketRepository.GetSelectionByID"

	var selection domain.Selection
	if err := r.db.WithContext(ctx).Where("selection_id = ?", selectionID).First(&selection).Error; err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			r.log.Warn("selection not found", zap.String("op", op), zap.String("selection_id", selectionID))
			return nil, apperr.NotFound(op, "selection not found")
		}
		r.log.Error("failed to fetch selection", zap.String("op", op), zap.String("selection_id", selectionID), zap.Error(err))
		return nil, apperr.Internal(op, err)
	}

	return &selection, nil
}
