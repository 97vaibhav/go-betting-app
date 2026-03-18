package postgres

import (
	"context"
	"time"

	"go.uber.org/zap"
	"gorm.io/gorm"

	"github.com/97vaibhav/go-betting-app/internal/odds/domain"
	apperr "github.com/97vaibhav/go-betting-app/pkg/errors"
)

type EventRepository struct {
	db  *gorm.DB
	log *zap.Logger
}

func NewEventRepository(db *gorm.DB, log *zap.Logger) domain.EventRepository {
	return &EventRepository{
		db:  db,
		log: log.Named("odds.repo.event"),
	}
}

func (r *EventRepository) GetEvents(ctx context.Context, status *domain.EventStatus, competition *string, limit int, cursorKickOff *time.Time, cursorID *string) ([]domain.FootballEvent, error) {
	const op = "postgres.EventRepository.GetEvents"

	query := r.db.WithContext(ctx).Model(&domain.FootballEvent{})

	if status != nil && *status != domain.EventStatusUnspecified {
		query = query.Where("status = ?", *status)
	}
	if competition != nil && *competition != "" {
		query = query.Where("competition = ?", *competition)
	}

	if cursorKickOff != nil && cursorID != nil {
		query = query.Where(
			"kick_off_time > ? OR (kick_off_time = ? AND event_id > ?)",
			*cursorKickOff, *cursorKickOff, *cursorID,
		)
	}

	query = query.Order("kick_off_time ASC, event_id ASC").Limit(limit)

	var events []domain.FootballEvent
	if err := query.Find(&events).Error; err != nil {
		r.log.Error("failed to fetch events", zap.String("op", op), zap.Error(err))
		return nil, apperr.Internal(op, err)
	}

	return events, nil
}

func (r *EventRepository) UpdateEventResult(ctx context.Context, eventID string, homeScore, awayScore int32, status domain.EventStatus) (*domain.FootballEvent, error) {
	const op = "postgres.EventRepository.UpdateEventResult"

	result := r.db.WithContext(ctx).
		Model(&domain.FootballEvent{}).
		Where("event_id = ?", eventID).
		Updates(map[string]interface{}{
			"home_score": homeScore,
			"away_score": awayScore,
			"status":     status,
		})

	if result.Error != nil {
		r.log.Error("failed to update event result", zap.String("op", op), zap.Error(result.Error))
		return nil, apperr.Internal(op, result.Error)
	}
	if result.RowsAffected == 0 {
		return nil, apperr.NotFound(op, "event not found")
	}

	var event domain.FootballEvent
	if err := r.db.WithContext(ctx).Where("event_id = ?", eventID).First(&event).Error; err != nil {
		return nil, apperr.Internal(op, err)
	}

	return &event, nil
}
