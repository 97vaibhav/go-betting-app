package domain

import "context"

type BetRepository interface {
	PlaceBet(ctx context.Context, slip *BetSlip) error
	GetBetByID(ctx context.Context, slipID string) (*BetSlip, error)
	GetBetHistory(ctx context.Context, userID string, status *BetStatus, limit int, pageToken string) ([]BetSlip, string, error)
	IsIdempotencyKeyUsed(ctx context.Context, idempotencyKey string) (bool, *BetSlip, error)
}
