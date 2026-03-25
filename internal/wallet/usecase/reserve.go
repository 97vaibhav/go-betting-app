package usecase

import (
	"context"
	"strings"

	"github.com/97vaibhav/go-betting-app/internal/wallet/domain"
	apperr "github.com/97vaibhav/go-betting-app/pkg/errors"
)

// ReserveFunds decision for Phase 3:
// We do NOT implement holds/reservations yet (would require additional schema/state).
// The Betting service can use DebitFunds directly until holds are introduced.
type ReserveFundsParams struct {
	UserID        string
	AmountCents   int64
	ReferenceType domain.ReferenceType
	ReferenceID   string
	Description   string
}

func (uc *UseCase) ReserveFunds(ctx context.Context, p ReserveFundsParams) (*domain.WalletTransaction, error) {
	const op = "wallet.ReserveFunds"

	_ = ctx
	_ = p

	// Still validate to return a deterministic error for obviously bad inputs.
	if strings.TrimSpace(p.UserID) == "" {
		return nil, apperr.Validation(op, "user_id is required")
	}
	if p.AmountCents <= 0 {
		return nil, apperr.Validation(op, "amount_cents must be positive")
	}

	// For Phase 3, we simply alias ReserveFunds to DebitFunds
	// so the betting pipeline can complete successfully.
	return uc.DebitFunds(ctx, DebitFundsParams{
		UserID:        p.UserID,
		AmountCents:   p.AmountCents,
		ReferenceType: domain.ReferenceTypeBet,
		ReferenceID:   p.ReferenceID,
		Description:   p.Description + " (Auto-debit from Reserve)",
	})
}

