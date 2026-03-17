package usecase

import (
	"context"

	"go.uber.org/zap"

	"github.com/97vaibhav/go-betting-app/internal/identity/domain"
	"github.com/97vaibhav/go-betting-app/pkg/auth"
)

// IdentityUseCase defines the business operations for the identity service.
// This interface enables handler unit tests to mock the use case.
type IdentityUseCase interface {
	Register(ctx context.Context, p RegisterParams) (*RegisterResult, error)
	Login(ctx context.Context, p LoginParams) (*LoginResult, error)
	ValidateToken(ctx context.Context, accessToken string) (*ValidateTokenResult, error)
	GetUser(ctx context.Context, userID string) (*domain.User, error)
}

type UseCase struct {
	repo domain.UserRepository
	auth *auth.Manager
	log  *zap.Logger
}

// Ensure UseCase implements IdentityUseCase at compile time.
var _ IdentityUseCase = (*UseCase)(nil)

func New(repo domain.UserRepository, auth *auth.Manager, log *zap.Logger) *UseCase {
	return &UseCase{repo: repo, auth: auth, log: log.Named("identity.usecase")}
}
