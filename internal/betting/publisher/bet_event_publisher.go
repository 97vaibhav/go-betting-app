package publisher

import (
	"context"
	"encoding/json"

	"go.uber.org/zap"

	"github.com/97vaibhav/go-betting-app/internal/betting/domain"
	"github.com/97vaibhav/go-betting-app/pkg/kafka"
)

// BetPlacedMessage is the Kafka payload published when a bet is placed.
type BetPlacedMessage struct {
	SlipID          string `json:"slip_id"`
	UserID          string `json:"user_id"`
	BetType         int    `json:"bet_type"`
	TotalStakeCents int64  `json:"total_stake_cents"`
	LegCount        int    `json:"leg_count"`
}

// BetSettledMessage is the Kafka payload published when a bet is settled.
type BetSettledMessage struct {
	SlipID     string `json:"slip_id"`
	UserID     string `json:"user_id"`
	Status     int    `json:"status"` // WON, LOST, VOID
	PayoutCents int64 `json:"payout_cents"`
}

// BetEventPublisher defines the interface for publishing betting events to Kafka.
type BetEventPublisher interface {
	PublishBetPlaced(ctx context.Context, slip *domain.BetSlip) error
	PublishBetSettled(ctx context.Context, slip *domain.BetSlip) error
}

type betEventPublisher struct {
	placedProducer  *kafka.Producer
	settledProducer *kafka.Producer
	log             *zap.Logger
}

// NewBetEventPublisher creates a publisher for bet.placed and bet.settled topics.
func NewBetEventPublisher(placedProducer, settledProducer *kafka.Producer, log *zap.Logger) BetEventPublisher {
	return &betEventPublisher{
		placedProducer:  placedProducer,
		settledProducer: settledProducer,
		log:             log.Named("betting.publisher"),
	}
}

func (p *betEventPublisher) PublishBetPlaced(ctx context.Context, slip *domain.BetSlip) error {
	msg := BetPlacedMessage{
		SlipID:          slip.ID,
		UserID:          slip.UserID,
		BetType:         int(slip.BetType),
		TotalStakeCents: slip.TotalStakeCents,
		LegCount:        len(slip.Legs),
	}

	value, err := json.Marshal(msg)
	if err != nil {
		return err
	}

	// Partition by user_id as per 06-service-communication.md
	return p.placedProducer.Publish(ctx, []byte(slip.UserID), value)
}

func (p *betEventPublisher) PublishBetSettled(ctx context.Context, slip *domain.BetSlip) error {
	msg := BetSettledMessage{
		SlipID:      slip.ID,
		UserID:      slip.UserID,
		Status:      int(slip.Status),
		PayoutCents: slip.PotentialPayoutCents,
	}

	value, err := json.Marshal(msg)
	if err != nil {
		return err
	}

	// Partition by user_id
	return p.settledProducer.Publish(ctx, []byte(slip.UserID), value)
}
