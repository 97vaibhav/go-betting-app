package usecase

import (
	"context"
	"strings"

	"go.uber.org/zap"

	"github.com/97vaibhav/go-betting-app/internal/wallet/domain"
	apperr "github.com/97vaibhav/go-betting-app/pkg/errors"
)

type DebitFundsParams struct {
	UserID        string
	AmountCents   int64
	ReferenceType domain.ReferenceType
	ReferenceID   string
	Description   string
}

func (uc *UseCase) DebitFunds(ctx context.Context, p DebitFundsParams) (*domain.WalletTransaction, error) {
	const op = "wallet.DebitFunds"

	if err := validateLedgerParams(op, p.UserID, p.AmountCents, p.ReferenceType, p.ReferenceID); err != nil {
		uc.log.Warn("debit validation failed",
			zap.String("op", op),
			zap.String("user_id", p.UserID),
			zap.String("reference_id", p.ReferenceID),
			zap.Error(err),
		)
		return nil, err
	}

	_, tx, err := uc.ledgerRepo.Debit(
		ctx,
		strings.TrimSpace(p.UserID),
		p.AmountCents,
		p.ReferenceType,
		strings.TrimSpace(p.ReferenceID),
		strings.TrimSpace(p.Description),
	)
	if err != nil {
		uc.log.Error("debit failed",
			zap.String("op", op),
			zap.String("user_id", p.UserID),
			zap.Int64("amount_cents", p.AmountCents),
			zap.Int("reference_type", int(p.ReferenceType)),
			zap.String("reference_id", p.ReferenceID),
			zap.Error(err),
		)
		return nil, apperr.Wrap(op, err)
	}

	return tx, nil
}

func validateLedgerParams(
	op string,
	userID string,
	amountCents int64,
	referenceType domain.ReferenceType,
	referenceID string,
) *apperr.Error {
	switch {
	case strings.TrimSpace(userID) == "":
		return apperr.Validation(op, "user_id is required")
	case amountCents <= 0:
		return apperr.Validation(op, "amount_cents must be positive")
	case referenceType == domain.ReferenceTypeUnspecified:
		return apperr.Validation(op, "reference_type is required")
	case strings.TrimSpace(referenceID) == "":
		return apperr.Validation(op, "reference_id is required")
	default:
		return nil
	}
}

