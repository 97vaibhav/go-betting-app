package domain

import "context"

type OddsSelectionInfo struct {
	SelectionID string
	EventID     string
	MarketType  string
	Name        string
	OddsDecimal float64
	MarketStatus string
}

type OddsGateway interface {
	VerifySelection(ctx context.Context, selectionID string, eventID string) (*OddsSelectionInfo, error)
}

type WalletGateway interface {
	ReserveFunds(ctx context.Context, userID string, amountCents int64, referenceID string, description string) error
	CreditFunds(ctx context.Context, userID string, amountCents int64, referenceID string, description string) error
}
