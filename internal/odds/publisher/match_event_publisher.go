package publisher

import (
	"context"
	"encoding/json"

	"go.uber.org/zap"

	"github.com/97vaibhav/go-betting-app/internal/odds/domain"
	"github.com/97vaibhav/go-betting-app/pkg/kafka"
)

// matchEventPublisher implements domain.EventPublisher using Kafka.
type matchEventPublisher struct {
	producer *kafka.Producer
	log      *zap.Logger
}

// NewMatchEventPublisher creates a publisher that emits match.event to Kafka.
func NewMatchEventPublisher(producer *kafka.Producer, log *zap.Logger) domain.EventPublisher {
	return &matchEventPublisher{
		producer: producer,
		log:      log.Named("odds.publisher.match_event"),
	}
}

func (p *matchEventPublisher) PublishMatchEvent(ctx context.Context, msg domain.MatchEventMessage) error {
	value, err := json.Marshal(msg)
	if err != nil {
		p.log.Error("failed to marshal match event", zap.Error(err))
		return err
	}

	// Use event_id as partition key so all messages for the same match go to the same partition.
	return p.producer.Publish(ctx, []byte(msg.EventID), value)
}
