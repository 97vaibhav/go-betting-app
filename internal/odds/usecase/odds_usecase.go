package usecase

import (
	"context"
	"encoding/base64"
	"fmt"
	"strconv"
	"strings"
	"time"

	"go.uber.org/zap"

	"github.com/97vaibhav/go-betting-app/internal/odds/domain"
	apperr "github.com/97vaibhav/go-betting-app/pkg/errors"
)

type OddsUseCase struct {
	eventRepo  domain.EventRepository
	marketRepo domain.MarketRepository
	publisher  domain.EventPublisher
	log        *zap.Logger
}

func NewOddsUseCase(eventRepo domain.EventRepository, marketRepo domain.MarketRepository, publisher domain.EventPublisher, log *zap.Logger) *OddsUseCase {
	return &OddsUseCase{
		eventRepo:  eventRepo,
		marketRepo: marketRepo,
		publisher:  publisher,
		log:        log.Named("odds.usecase"),
	}
}

// UpdateEventResult updates a match's scores/status and publishes a match.event to Kafka.
func (uc *OddsUseCase) UpdateEventResult(ctx context.Context, eventID string, homeScore, awayScore int32, status domain.EventStatus) (*domain.FootballEvent, error) {
	const op = "usecase.UpdateEventResult"

	if eventID == "" {
		return nil, apperr.Validation(op, "event_id is required")
	}

	event, err := uc.eventRepo.UpdateEventResult(ctx, eventID, homeScore, awayScore, status)
	if err != nil {
		return nil, err
	}

	// Publish to Kafka (fire-and-forget for now; don't fail the RPC if Kafka is down)
	msg := domain.MatchEventMessage{
		EventID:   event.ID,
		Status:    event.Status,
		HomeScore: event.HomeScore,
		AwayScore: event.AwayScore,
	}
	if pubErr := uc.publisher.PublishMatchEvent(ctx, msg); pubErr != nil {
		uc.log.Error("failed to publish match event to Kafka (non-fatal)", zap.String("op", op), zap.Error(pubErr))
		// We don't return the error — the DB is already updated.
	}

	return event, nil
}

// encodeCursor creates a base64 page_token based on kick_off_time and event_id
func encodeCursor(kickOff time.Time, eventID string) string {
	raw := fmt.Sprintf("%d|%s", kickOff.UnixNano(), eventID)
	return base64.StdEncoding.EncodeToString([]byte(raw))
}

// decodeCursor extracts kick_off_time and event_id from the base64 page_token
func decodeCursor(token string) (*time.Time, *string, error) {
	if token == "" {
		return nil, nil, nil
	}
	bytes, err := base64.StdEncoding.DecodeString(token)
	if err != nil {
		return nil, nil, err
	}
	parts := strings.Split(string(bytes), "|")
	if len(parts) != 2 {
		return nil, nil, fmt.Errorf("invalid cursor format")
	}

	nano, err := strconv.ParseInt(parts[0], 10, 64)
	if err != nil {
		return nil, nil, err
	}

	kickOff := time.Unix(0, nano).UTC()
	eventID := parts[1]
	return &kickOff, &eventID, nil
}

// GetEventsResponse is exactly what we return from usecase, which gRPC handler wraps.
type GetEventsResponse struct {
	Events        []domain.FootballEvent
	NextPageToken string
}

func (uc *OddsUseCase) GetEvents(ctx context.Context, status *domain.EventStatus, competition *string, pageSize int32, pageToken string) (*GetEventsResponse, error) {
	const op = "usecase.GetEvents"

	kickOffCursor, idCursor, err := decodeCursor(pageToken)
	if err != nil {
		uc.log.Warn("invalid page token", zap.String("op", op), zap.String("token", pageToken))
		return nil, apperr.Validation(op, "invalid page_token")
	}

	limit := int(pageSize)
	if limit <= 0 {
		limit = 20
	} else if limit > 100 {
		limit = 100
	}

	// Fetch limit + 1 to determine if there is a next page
	events, err := uc.eventRepo.GetEvents(ctx, status, competition, limit+1, kickOffCursor, idCursor)
	if err != nil {
		return nil, err
	}

	var nextToken string
	if len(events) > limit {
		// We have another page
		nextEvent := events[limit-1]
		nextToken = encodeCursor(nextEvent.KickOffTime, nextEvent.ID)
		events = events[:limit] // Trim to requested size
	}

	return &GetEventsResponse{
		Events:        events,
		NextPageToken: nextToken,
	}, nil
}

func (uc *OddsUseCase) GetMarkets(ctx context.Context, eventID string) ([]domain.Market, error) {
	if eventID == "" {
		return nil, apperr.Validation("usecase.GetMarkets", "event_id is required")
	}
	return uc.marketRepo.GetMarketsByEventID(ctx, eventID)
}

func (uc *OddsUseCase) GetSelection(ctx context.Context, selectionID string) (*domain.Selection, error) {
	if selectionID == "" {
		return nil, apperr.Validation("usecase.GetSelection", "selection_id is required")
	}
	return uc.marketRepo.GetSelectionByID(ctx, selectionID)
}
