package consumer

import (
	"context"
	"encoding/json"

	"go.uber.org/zap"

	"github.com/97vaibhav/go-betting-app/internal/betting/usecase"
	oddspublisher "github.com/97vaibhav/go-betting-app/internal/odds/domain"
	appkafka "github.com/97vaibhav/go-betting-app/pkg/kafka"
)

// MatchEventConsumer listens to the match.event Kafka topic and triggers bet settlement.
type MatchEventConsumer struct {
	consumer *appkafka.Consumer
	uc       *usecase.BettingUseCase
	log      *zap.Logger
}

func NewMatchEventConsumer(consumer *appkafka.Consumer, uc *usecase.BettingUseCase, log *zap.Logger) *MatchEventConsumer {
	return &MatchEventConsumer{
		consumer: consumer,
		uc:       uc,
		log:      log.Named("betting.consumer.match_event"),
	}
}

func (c *MatchEventConsumer) Start(ctx context.Context) {
	c.consumer.Consume(ctx, func(ctx context.Context, key, value []byte) error {
		var event oddspublisher.MatchEventMessage
		if err := json.Unmarshal(value, &event); err != nil {
			c.log.Error("failed to unmarshal match event", zap.Error(err), zap.ByteString("msg", value))
			// Returning nil means "commit the offset, don't retry" — it's a poison pill we can't parse anyway
			return nil
		}

		c.log.Debug("received match.event", zap.String("event_id", event.EventID), zap.Int("status", int(event.Status)))

		// We only settle bets when the match is explicitly FINISHED.
		// Usually EventStatusFinished = 3.
		if event.Status == 3 /* EVENT_STATUS_FINISHED */ {
			c.log.Info("settling bets for finished match", zap.String("event_id", event.EventID))
			
			// This performs the actual logic: finding permutations of pending legs, grading them,
			// crediting won slips, and publishing bet.settled.
			if err := c.uc.SettleBets(ctx, event.EventID, event.HomeScore, event.AwayScore); err != nil {
				c.log.Error("failed to settle bets", zap.String("event_id", event.EventID), zap.Error(err))
				return err // Returning error tells the consumer to not commit, so it will retry
			}
		}

		return nil
	})
}
