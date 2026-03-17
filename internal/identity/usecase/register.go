package usecase

import (
	"context"
	"strings"
	"time"

	"go.uber.org/zap"
	"golang.org/x/crypto/bcrypt"

	"github.com/97vaibhav/go-betting-app/internal/identity/domain"
	apperr "github.com/97vaibhav/go-betting-app/pkg/errors"
	"github.com/97vaibhav/go-betting-app/pkg/id"
)

type RegisterParams struct {
	Email    string
	Mobile   string
	Password string
	FullName string
	DOB      string
	Country  string
	Currency string
}

type RegisterResult struct {
	User         *domain.User
	AccessToken  string
	RefreshToken string
}

func (uc *UseCase) Register(ctx context.Context, p RegisterParams) (*RegisterResult, error) {
	const op = "identity.Register"

	if err := validateRegisterParams(p); err != nil {
		uc.log.Warn("registration validation failed",
			zap.String("op", op),
			zap.String("email", p.Email),
			zap.String("error", err.Message),
		)
		return nil, err
	}

	dob, err := time.Parse(time.DateOnly, p.DOB)
	if err != nil {
		uc.log.Warn("invalid dob format",
			zap.String("op", op),
			zap.String("email", p.Email),
			zap.String("dob", p.DOB),
		)
		return nil, apperr.Validation(op, "dob must be in YYYY-MM-DD format")
	}

	hash, err := bcrypt.GenerateFromPassword([]byte(p.Password), bcrypt.DefaultCost)
	if err != nil {
		uc.log.Error("password hashing failed", zap.String("op", op), zap.Error(err))
		return nil, apperr.Internal(op, err)
	}

	now := time.Now()
	user := &domain.User{
		ID:           id.New(),
		Email:        strings.ToLower(strings.TrimSpace(p.Email)),
		Mobile:       strings.TrimSpace(p.Mobile),
		PasswordHash: string(hash),
		FullName:     strings.TrimSpace(p.FullName),
		DOB:          dob,
		Country:      strings.ToUpper(strings.TrimSpace(p.Country)),
		Currency:     strings.ToUpper(strings.TrimSpace(p.Currency)),
		KYCStatus:    domain.KYCStatusPending,
		IsVerified:   false,
		CreatedAt:    now,
		UpdatedAt:    now,
	}

	if err := uc.repo.Create(ctx, user); err != nil {
		uc.log.Error("failed to create user",
			zap.String("op", op),
			zap.String("email", user.Email),
			zap.Error(err),
		)
		return nil, apperr.Wrap(op, err)
	}

	accessToken, err := uc.auth.GenerateAccessToken(user.ID, user.Email)
	if err != nil {
		uc.log.Error("failed to generate access token",
			zap.String("op", op),
			zap.String("user_id", user.ID),
			zap.Error(err),
		)
		return nil, apperr.Internal(op, err)
	}

	refreshToken, err := uc.auth.GenerateRefreshToken(user.ID, user.Email)
	if err != nil {
		uc.log.Error("failed to generate refresh token",
			zap.String("op", op),
			zap.String("user_id", user.ID),
			zap.Error(err),
		)
		return nil, apperr.Internal(op, err)
	}

	uc.log.Info("user registered",
		zap.String("user_id", user.ID),
		zap.String("email", user.Email),
	)

	return &RegisterResult{
		User:         user,
		AccessToken:  accessToken,
		RefreshToken: refreshToken,
	}, nil
}

func validateRegisterParams(p RegisterParams) *apperr.Error {
	const op = "identity.Register"

	switch {
	case strings.TrimSpace(p.Email) == "":
		return apperr.Validation(op, "email is required")
	case strings.TrimSpace(p.Mobile) == "":
		return apperr.Validation(op, "mobile is required")
	case p.Password == "":
		return apperr.Validation(op, "password is required")
	case len(p.Password) < 8:
		return apperr.Validation(op, "password must be at least 8 characters")
	case strings.TrimSpace(p.FullName) == "":
		return apperr.Validation(op, "full_name is required")
	case strings.TrimSpace(p.DOB) == "":
		return apperr.Validation(op, "dob is required")
	case strings.TrimSpace(p.Country) == "":
		return apperr.Validation(op, "country is required")
	}
	return nil
}
