package usecase

import (
	"context"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"go.uber.org/zap/zaptest"

	"github.com/97vaibhav/go-betting-app/internal/identity/domain"
	apperr "github.com/97vaibhav/go-betting-app/pkg/errors"
)

func TestValidateToken_EmptyToken(t *testing.T) {
	t.Parallel()

	repo := &mockUserRepo{}
	auth := mustNewAuthManager(t)
	log := zaptest.NewLogger(t)
	uc := New(repo, auth, log)

	result, err := uc.ValidateToken(context.Background(), "")
	require.NoError(t, err)
	require.NotNil(t, result)
	assert.False(t, result.Valid)
}

func TestValidateToken_InvalidToken(t *testing.T) {
	t.Parallel()

	repo := &mockUserRepo{}
	auth := mustNewAuthManager(t)
	log := zaptest.NewLogger(t)
	uc := New(repo, auth, log)

	result, err := uc.ValidateToken(context.Background(), "invalid-jwt-token")
	require.NoError(t, err)
	require.NotNil(t, result)
	assert.False(t, result.Valid)
}

func TestValidateToken_ValidToken(t *testing.T) {
	t.Parallel()

	repo := &mockUserRepo{}
	auth := mustNewAuthManager(t)
	log := zaptest.NewLogger(t)
	uc := New(repo, auth, log)

	token, err := auth.GenerateAccessToken("user-123", "user@example.com")
	require.NoError(t, err)

	result, err := uc.ValidateToken(context.Background(), token)
	require.NoError(t, err)
	require.NotNil(t, result)
	assert.True(t, result.Valid)
	assert.Equal(t, "user-123", result.UserID)
	assert.Equal(t, "user@example.com", result.Email)
}

func TestGetUser_EmptyUserID(t *testing.T) {
	t.Parallel()

	repo := &mockUserRepo{}
	auth := mustNewAuthManager(t)
	log := zaptest.NewLogger(t)
	uc := New(repo, auth, log)

	user, err := uc.GetUser(context.Background(), "")
	require.Error(t, err)
	assert.Nil(t, user)
	var appErr *apperr.Error
	require.True(t, apperr.As(err, &appErr))
	assert.Equal(t, apperr.KindValidation, appErr.Kind)
}

func TestGetUser_NotFound(t *testing.T) {
	t.Parallel()

	repo := &mockUserRepo{} // no users
	auth := mustNewAuthManager(t)
	log := zaptest.NewLogger(t)
	uc := New(repo, auth, log)

	user, err := uc.GetUser(context.Background(), "nonexistent-id")
	require.Error(t, err)
	assert.Nil(t, user)
	var appErr *apperr.Error
	require.True(t, apperr.As(err, &appErr))
	assert.Equal(t, apperr.KindNotFound, appErr.Kind)
}

func TestGetUser_Success(t *testing.T) {
	t.Parallel()

	repo := &mockUserRepo{
		getByEmail: map[string]*domain.User{
			"user@example.com": {
				ID:           "user-123",
				Email:        "user@example.com",
				Mobile:       "1234567890",
				FullName:     "Test User",
				DOB:          time.Date(1990, 1, 1, 0, 0, 0, 0, time.UTC),
				Country:      "USA",
				Currency:     "USD",
				KYCStatus:    domain.KYCStatusPending,
				IsVerified:   false,
				CreatedAt:    time.Now(),
				UpdatedAt:    time.Now(),
			},
		},
	}
	auth := mustNewAuthManager(t)
	log := zaptest.NewLogger(t)
	uc := New(repo, auth, log)

	user, err := uc.GetUser(context.Background(), "user-123")
	require.NoError(t, err)
	require.NotNil(t, user)
	assert.Equal(t, "user-123", user.ID)
	assert.Equal(t, "user@example.com", user.Email)
}
