package usecase

import (
	"context"
	"strings"

	"go.uber.org/zap"
	"golang.org/x/crypto/bcrypt"

	"github.com/97vaibhav/go-betting-app/internal/identity/domain"
	apperr "github.com/97vaibhav/go-betting-app/pkg/errors"
)

type LoginParams struct {
	Email    string
	Password string
}

type LoginResult struct {
	User         *domain.User
	AccessToken  string
	RefreshToken string
}

func (uc *UseCase) Login(ctx context.Context, p LoginParams) (*LoginResult, error) {
	const op = "identity.Login"

	if strings.TrimSpace(p.Email) == "" {
		uc.log.Warn("login validation failed", zap.String("op", op), zap.String("reason", "email is required"))
		return nil, apperr.Validation(op, "email is required")
	}
	if p.Password == "" {
		uc.log.Warn("login validation failed", zap.String("op", op), zap.String("reason", "password is required"))
		return nil, apperr.Validation(op, "password is required")
	}

	email := strings.ToLower(strings.TrimSpace(p.Email))
	user, err := uc.repo.GetByEmail(ctx, email)
	if err != nil {
		if apperr.GetKind(err) == apperr.KindNotFound {
			uc.log.Warn("login failed: unknown email", zap.String("op", op), zap.String("email", email))
			return nil, apperr.Unauthorized(op, "invalid email or password")
		}
		uc.log.Error("failed to look up user", zap.String("op", op), zap.String("email", email), zap.Error(err))
		return nil, apperr.Wrap(op, err)
	}

	if err := bcrypt.CompareHashAndPassword([]byte(user.PasswordHash), []byte(p.Password)); err != nil {
		uc.log.Warn("login failed: wrong password", zap.String("op", op), zap.String("user_id", user.ID), zap.String("email", email))
		return nil, apperr.Unauthorized(op, "invalid email or password")
	}

	accessToken, err := uc.auth.GenerateAccessToken(user.ID, user.Email)
	if err != nil {
		uc.log.Error("failed to generate access token", zap.String("op", op), zap.String("user_id", user.ID), zap.Error(err))
		return nil, apperr.Internal(op, err)
	}

	refreshToken, err := uc.auth.GenerateRefreshToken(user.ID, user.Email)
	if err != nil {
		uc.log.Error("failed to generate refresh token", zap.String("op", op), zap.String("user_id", user.ID), zap.Error(err))
		return nil, apperr.Internal(op, err)
	}

	uc.log.Info("user logged in", zap.String("user_id", user.ID), zap.String("email", user.Email))

	return &LoginResult{
		User:         user,
		AccessToken:  accessToken,
		RefreshToken: refreshToken,
	}, nil
}
