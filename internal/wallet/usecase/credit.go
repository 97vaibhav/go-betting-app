package usecase

import (
	"context"
	"strings"

	"go.uber.org/zap"

	"github.com/97vaibhav/go-betting-app/internal/wallet/domain"
	apperr "github.com/97vaibhav/go-betting-app/pkg/errors"
)

type CreditFundsParams struct {
	UserID        string
	AmountCents   int64
	ReferenceType domain.ReferenceType
	ReferenceID   string
	Description   string
}

func (uc *UseCase) CreditFunds(ctx context.Context, p CreditFundsParams) (*domain.WalletTransaction, error) {
	const op = "wallet.CreditFunds"

	if err := validateLedgerParams(op, p.UserID, p.AmountCents, p.ReferenceType, p.ReferenceID); err != nil {
		uc.log.Warn("credit validation failed",
			zap.String("op", op),
			zap.String("user_id", p.UserID),
			zap.String("reference_id", p.ReferenceID),
			zap.Error(err),
		)
		return nil, err
	}

	_, tx, err := uc.ledgerRepo.Credit(
		ctx,
		strings.TrimSpace(p.UserID),
		p.AmountCents,
		p.ReferenceType,
		strings.TrimSpace(p.ReferenceID),
		strings.TrimSpace(p.Description),
	)
	if err != nil {
		uc.log.Error("credit failed",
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

