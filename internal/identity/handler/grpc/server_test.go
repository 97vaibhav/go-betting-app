package grpc

import (
	"context"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	identityv1 "github.com/97vaibhav/go-betting-app/gen/go/identity/v1"
	"github.com/97vaibhav/go-betting-app/internal/identity/domain"
	"github.com/97vaibhav/go-betting-app/internal/identity/usecase"
	apperr "github.com/97vaibhav/go-betting-app/pkg/errors"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
)

// mockIdentityUseCase implements usecase.IdentityUseCase for handler tests.
type mockIdentityUseCase struct {
	registerFn      func(ctx context.Context, p usecase.RegisterParams) (*usecase.RegisterResult, error)
	loginFn         func(ctx context.Context, p usecase.LoginParams) (*usecase.LoginResult, error)
	validateTokenFn func(ctx context.Context, token string) (*usecase.ValidateTokenResult, error)
	getUserFn       func(ctx context.Context, userID string) (*domain.User, error)
}

func (m *mockIdentityUseCase) Register(ctx context.Context, p usecase.RegisterParams) (*usecase.RegisterResult, error) {
	if m.registerFn != nil {
		return m.registerFn(ctx, p)
	}
	return nil, apperr.Internal("mock", nil)
}

func (m *mockIdentityUseCase) Login(ctx context.Context, p usecase.LoginParams) (*usecase.LoginResult, error) {
	if m.loginFn != nil {
		return m.loginFn(ctx, p)
	}
	return nil, apperr.Internal("mock", nil)
}

func (m *mockIdentityUseCase) ValidateToken(ctx context.Context, token string) (*usecase.ValidateTokenResult, error) {
	if m.validateTokenFn != nil {
		return m.validateTokenFn(ctx, token)
	}
	return nil, apperr.Internal("mock", nil)
}

func (m *mockIdentityUseCase) GetUser(ctx context.Context, userID string) (*domain.User, error) {
	if m.getUserFn != nil {
		return m.getUserFn(ctx, userID)
	}
	return nil, apperr.Internal("mock", nil)
}

func TestServer_Register(t *testing.T) {
	t.Parallel()

	t.Run("success", func(t *testing.T) {
		t.Parallel()

		user := &domain.User{
			ID: "user-123", Email: "a@b.com", Mobile: "123", FullName: "Test",
			DOB: time.Date(1990, 1, 1, 0, 0, 0, 0, time.UTC),
			Country: "USA", Currency: "USD",
		}

		mock := &mockIdentityUseCase{
			registerFn: func(_ context.Context, p usecase.RegisterParams) (*usecase.RegisterResult, error) {
				assert.Equal(t, "a@b.com", p.Email)
				assert.Equal(t, "123", p.Mobile)
				return &usecase.RegisterResult{
					User:         user,
					AccessToken:  "access",
					RefreshToken: "refresh",
				}, nil
			},
		}

		srv := NewServer(mock)
		resp, err := srv.Register(context.Background(), &identityv1.RegisterRequest{
			Email: "a@b.com", Mobile: "123", Password: "secret", FullName: "Test",
			Dob: "1990-01-01", Country: "USA", Currency: "USD",
		})
		require.NoError(t, err)
		require.NotNil(t, resp)
		assert.Equal(t, "user-123", resp.User.UserId)
		assert.Equal(t, "a@b.com", resp.User.Email)
		assert.Equal(t, "access", resp.AccessToken)
		assert.Equal(t, "refresh", resp.RefreshToken)
	})

	t.Run("validation error", func(t *testing.T) {
		t.Parallel()

		mock := &mockIdentityUseCase{
			registerFn: func(_ context.Context, _ usecase.RegisterParams) (*usecase.RegisterResult, error) {
				return nil, apperr.Validation("identity.Register", "email is required")
			},
		}

		srv := NewServer(mock)
		resp, err := srv.Register(context.Background(), &identityv1.RegisterRequest{})
		require.Error(t, err)
		assert.Nil(t, resp)
		st, ok := status.FromError(err)
		require.True(t, ok)
		assert.Equal(t, codes.InvalidArgument, st.Code())
	})
}

func TestServer_Login(t *testing.T) {
	t.Parallel()

	t.Run("success", func(t *testing.T) {
		t.Parallel()

		user := &domain.User{ID: "user-1", Email: "u@x.com"}
		mock := &mockIdentityUseCase{
			loginFn: func(_ context.Context, p usecase.LoginParams) (*usecase.LoginResult, error) {
				return &usecase.LoginResult{User: user, AccessToken: "at", RefreshToken: "rt"}, nil
			},
		}

		srv := NewServer(mock)
		resp, err := srv.Login(context.Background(), &identityv1.LoginRequest{Email: "u@x.com", Password: "p"})
		require.NoError(t, err)
		assert.Equal(t, "user-1", resp.User.UserId)
		assert.Equal(t, "at", resp.AccessToken)
	})

	t.Run("unauthorized", func(t *testing.T) {
		t.Parallel()

		mock := &mockIdentityUseCase{
			loginFn: func(_ context.Context, _ usecase.LoginParams) (*usecase.LoginResult, error) {
				return nil, apperr.Unauthorized("identity.Login", "invalid email or password")
			},
		}

		srv := NewServer(mock)
		resp, err := srv.Login(context.Background(), &identityv1.LoginRequest{Email: "x@y.com", Password: "wrong"})
		require.Error(t, err)
		assert.Nil(t, resp)
		st, _ := status.FromError(err)
		assert.Equal(t, codes.Unauthenticated, st.Code())
	})
}

func TestServer_ValidateToken(t *testing.T) {
	t.Parallel()

	t.Run("valid", func(t *testing.T) {
		t.Parallel()

		mock := &mockIdentityUseCase{
			validateTokenFn: func(_ context.Context, token string) (*usecase.ValidateTokenResult, error) {
				return &usecase.ValidateTokenResult{Valid: true, UserID: "uid", Email: "e@m.com"}, nil
			},
		}

		srv := NewServer(mock)
		resp, err := srv.ValidateToken(context.Background(), &identityv1.ValidateTokenRequest{AccessToken: "jwt"})
		require.NoError(t, err)
		assert.True(t, resp.Valid)
		assert.Equal(t, "uid", resp.UserId)
		assert.Equal(t, "e@m.com", resp.Email)
	})

	t.Run("invalid", func(t *testing.T) {
		t.Parallel()

		mock := &mockIdentityUseCase{
			validateTokenFn: func(_ context.Context, _ string) (*usecase.ValidateTokenResult, error) {
				return &usecase.ValidateTokenResult{Valid: false}, nil
			},
		}

		srv := NewServer(mock)
		resp, err := srv.ValidateToken(context.Background(), &identityv1.ValidateTokenRequest{AccessToken: "bad"})
		require.NoError(t, err)
		assert.False(t, resp.Valid)
	})
}

func TestServer_GetUser(t *testing.T) {
	t.Parallel()

	t.Run("success", func(t *testing.T) {
		t.Parallel()

		user := &domain.User{ID: "u1", Email: "u@x.com", FullName: "User"}
		mock := &mockIdentityUseCase{
			getUserFn: func(_ context.Context, id string) (*domain.User, error) {
				if id == "u1" {
					return user, nil
				}
				return nil, apperr.NotFound("mock", "not found")
			},
		}

		srv := NewServer(mock)
		resp, err := srv.GetUser(context.Background(), &identityv1.GetUserRequest{UserId: "u1"})
		require.NoError(t, err)
		require.NotNil(t, resp.User)
		assert.Equal(t, "u1", resp.User.UserId)
		assert.Equal(t, "u@x.com", resp.User.Email)
	})

	t.Run("not found", func(t *testing.T) {
		t.Parallel()

		mock := &mockIdentityUseCase{
			getUserFn: func(_ context.Context, _ string) (*domain.User, error) {
				return nil, apperr.NotFound("mock", "user not found")
			},
		}

		srv := NewServer(mock)
		resp, err := srv.GetUser(context.Background(), &identityv1.GetUserRequest{UserId: "nonexistent"})
		require.Error(t, err)
		assert.Nil(t, resp)
		st, _ := status.FromError(err)
		assert.Equal(t, codes.NotFound, st.Code())
	})
}
