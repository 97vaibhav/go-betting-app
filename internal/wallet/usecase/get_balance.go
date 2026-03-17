package usecase

import (
	"context"
	"strings"

	"go.uber.org/zap"

	"github.com/97vaibhav/go-betting-app/internal/wallet/domain"
	apperr "github.com/97vaibhav/go-betting-app/pkg/errors"
)

func (uc *UseCase) GetBalance(ctx context.Context, userID string) (*domain.Wallet, error) {
	const op = "wallet.GetBalance"

	if strings.TrimSpace(userID) == "" {
		return nil, apperr.Validation(op, "user_id is required")
	}

	w, err := uc.walletRepo.GetOrCreateByUserID(ctx, strings.TrimSpace(userID))
	if err != nil {
		uc.log.Error("failed to get or create wallet", zap.String("op", op), zap.String("user_id", userID), zap.Error(err))
		return nil, apperr.Wrap(op, err)
	}
	return w, nil
}

