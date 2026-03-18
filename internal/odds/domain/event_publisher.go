package domain

import "context"

// MatchEventMessage is the Kafka payload published when a match result changes.
type MatchEventMessage struct {
	EventID   string      `json:"event_id"`
	Status    EventStatus `json:"status"`
	HomeScore int32       `json:"home_score"`
	AwayScore int32       `json:"away_score"`
}

// EventPublisher abstracts Kafka publishing so the use case stays decoupled.
type EventPublisher interface {
	PublishMatchEvent(ctx context.Context, msg MatchEventMessage) error
}
