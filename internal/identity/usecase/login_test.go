package usecase

import (
	"context"
	"errors"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"go.uber.org/zap/zaptest"
	"golang.org/x/crypto/bcrypt"

	"github.com/97vaibhav/go-betting-app/internal/identity/domain"
	apperr "github.com/97vaibhav/go-betting-app/pkg/errors"
)

func TestLogin_ValidationErrors(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name   string
		params LoginParams
		want   string
	}{
		{"empty email", LoginParams{Email: "", Password: "password123"}, "email is required"},
		{"empty password", LoginParams{Email: "a@b.com", Password: ""}, "password is required"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			repo := &mockUserRepo{}
			auth := mustNewAuthManager(t)
			log := zaptest.NewLogger(t)
			uc := New(repo, auth, log)

			result, err := uc.Login(context.Background(), tt.params)
			require.Error(t, err)
			assert.Nil(t, result)
			var appErr *apperr.Error
			require.True(t, errors.As(err, &appErr))
			assert.Equal(t, apperr.KindValidation, appErr.Kind)
			assert.Contains(t, appErr.Message, tt.want)
		})
	}
}

func TestLogin_UnknownEmail(t *testing.T) {
	t.Parallel()

	repo := &mockUserRepo{} // getByEmail empty -> not found
	auth := mustNewAuthManager(t)
	log := zaptest.NewLogger(t)
	uc := New(repo, auth, log)

	result, err := uc.Login(context.Background(), LoginParams{
		Email:    "unknown@example.com",
		Password: "password123",
	})
	require.Error(t, err)
	assert.Nil(t, result)
	var appErr *apperr.Error
	require.True(t, errors.As(err, &appErr))
	assert.Equal(t, apperr.KindUnauthorized, appErr.Kind)
}

func TestLogin_WrongPassword(t *testing.T) {
	t.Parallel()

	hash, err := bcrypt.GenerateFromPassword([]byte("correctpass"), bcrypt.DefaultCost)
	require.NoError(t, err)

	repo := &mockUserRepo{
		getByEmail: map[string]*domain.User{
			"user@example.com": {
				ID:           "user-123",
				Email:        "user@example.com",
				PasswordHash: string(hash),
				FullName:     "Test",
				DOB:          time.Date(1990, 1, 1, 0, 0, 0, 0, time.UTC),
				Country:      "USA",
				Currency:     "USD",
			},
		},
	}
	auth := mustNewAuthManager(t)
	log := zaptest.NewLogger(t)
	uc := New(repo, auth, log)

	result, err := uc.Login(context.Background(), LoginParams{
		Email:    "user@example.com",
		Password: "wrongpassword",
	})
	require.Error(t, err)
	assert.Nil(t, result)
	var appErr *apperr.Error
	require.True(t, errors.As(err, &appErr))
	assert.Equal(t, apperr.KindUnauthorized, appErr.Kind)
}

func TestLogin_Success(t *testing.T) {
	t.Parallel()

	hash, err := bcrypt.GenerateFromPassword([]byte("password123"), bcrypt.DefaultCost)
	require.NoError(t, err)

	repo := &mockUserRepo{
		getByEmail: map[string]*domain.User{
			"user@example.com": {
				ID:           "user-123",
				Email:        "user@example.com",
				PasswordHash: string(hash),
				FullName:     "Test User",
				DOB:          time.Date(1990, 1, 1, 0, 0, 0, 0, time.UTC),
				Country:      "USA",
				Currency:     "USD",
			},
		},
	}
	auth := mustNewAuthManager(t)
	log := zaptest.NewLogger(t)
	uc := New(repo, auth, log)

	result, err := uc.Login(context.Background(), LoginParams{
		Email:    "  User@Example.COM  ",
		Password: "password123",
	})
	require.NoError(t, err)
	require.NotNil(t, result)
	require.NotNil(t, result.User)
	assert.Equal(t, "user-123", result.User.ID)
	assert.Equal(t, "user@example.com", result.User.Email)
	assert.NotEmpty(t, result.AccessToken)
	assert.NotEmpty(t, result.RefreshToken)
}
