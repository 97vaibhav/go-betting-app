package domain

import (
	"context"
	"time"
)

type BetRepository interface {
	PlaceBet(ctx context.Context, slip *BetSlip) error
	GetBetByID(ctx context.Context, slipID string) (*BetSlip, error)
	GetBetHistory(ctx context.Context, userID string, status *BetStatus, limit int, pageToken string) ([]BetSlip, string, error)
	IsIdempotencyKeyUsed(ctx context.Context, idempotencyKey string) (bool, *BetSlip, error)

	// Settlement methods
	GetPendingLegsByEventID(ctx context.Context, eventID string) ([]BetLeg, error)
	SettleLeg(ctx context.Context, legID string, result LegResult) error
	SettleSlip(ctx context.Context, slipID string, status BetStatus, settledAt time.Time) error
}
