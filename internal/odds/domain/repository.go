package domain

import (
	"context"
	"time"
)

type EventRepository interface {
	// GetEvents fetches events that match an optional status and competition filter. 
	// Uses cursor pagination based on (kick_off_time, event_id).
	GetEvents(ctx context.Context, status *EventStatus, competition *string, limit int, cursorKickOff *time.Time, cursorID *string) ([]FootballEvent, error)

	// UpdateEventResult updates match scores and status, returning the updated event.
	UpdateEventResult(ctx context.Context, eventID string, homeScore, awayScore int32, status EventStatus) (*FootballEvent, error)
}

type MarketRepository interface {
	// GetMarketsByEventID fetches markets (and their nested selections) given an event ID.
	GetMarketsByEventID(ctx context.Context, eventID string) ([]Market, error)
	
	// GetSelectionByID fetches a single selection correctly.
	GetSelectionByID(ctx context.Context, selectionID string) (*Selection, error)
}
