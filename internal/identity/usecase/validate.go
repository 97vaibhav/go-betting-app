package usecase

import (
	"context"

	"go.uber.org/zap"

	"github.com/97vaibhav/go-betting-app/internal/identity/domain"
	"github.com/97vaibhav/go-betting-app/pkg/auth"
	apperr "github.com/97vaibhav/go-betting-app/pkg/errors"
)

type ValidateTokenResult struct {
	Valid  bool
	UserID string
	Email  string
}

func (uc *UseCase) ValidateToken(_ context.Context, accessToken string) (*ValidateTokenResult, error) {
	const op = "identity.ValidateToken"

	if accessToken == "" {
		uc.log.Warn("token validation: empty token", zap.String("op", op))
		return &ValidateTokenResult{Valid: false}, nil
	}

	claims, err := uc.auth.ValidateToken(accessToken)
	if err != nil {
		uc.log.Warn("token validation: invalid token", zap.String("op", op), zap.Error(err))
		return &ValidateTokenResult{Valid: false}, nil
	}

	if claims.TokenType != auth.AccessToken {
		uc.log.Warn("token validation: wrong token type",
			zap.String("op", op),
			zap.String("token_type", string(claims.TokenType)),
		)
		return &ValidateTokenResult{Valid: false}, nil
	}

	uc.log.Debug("token validated", zap.String("user_id", claims.UserID))

	return &ValidateTokenResult{
		Valid:  true,
		UserID: claims.UserID,
		Email:  claims.Email,
	}, nil
}

func (uc *UseCase) GetUser(ctx context.Context, userID string) (*domain.User, error) {
	const op = "identity.GetUser"

	if userID == "" {
		uc.log.Warn("get user: empty user_id", zap.String("op", op))
		return nil, apperr.Validation(op, "user_id is required")
	}

	user, err := uc.repo.GetByID(ctx, userID)
	if err != nil {
		uc.log.Error("failed to get user", zap.String("op", op), zap.String("user_id", userID), zap.Error(err))
		return nil, apperr.Wrap(op, err)
	}

	uc.log.Debug("user retrieved", zap.String("user_id", user.ID), zap.String("email", user.Email))

	return user, nil
}
