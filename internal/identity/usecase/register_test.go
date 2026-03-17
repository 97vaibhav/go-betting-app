package usecase

import (
	"context"
	"errors"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"go.uber.org/zap/zaptest"

	"github.com/97vaibhav/go-betting-app/internal/identity/domain"
	"github.com/97vaibhav/go-betting-app/pkg/auth"
	"github.com/97vaibhav/go-betting-app/pkg/config"
	apperr "github.com/97vaibhav/go-betting-app/pkg/errors"
)

// mockUserRepo is a test double for domain.UserRepository.
type mockUserRepo struct {
	createErr    error
	createCalls  []*domain.User
	getByEmail map[string]*domain.User
}

func (m *mockUserRepo) Create(_ context.Context, u *domain.User) error {
	m.createCalls = append(m.createCalls, u)
	return m.createErr
}

func (m *mockUserRepo) GetByID(_ context.Context, id string) (*domain.User, error) {
	for _, u := range m.getByEmail {
		if u.ID == id {
			return u, nil
		}
	}
	return nil, apperr.NotFound("mock", "user not found")
}

func (m *mockUserRepo) GetByEmail(_ context.Context, email string) (*domain.User, error) {
	if m.getByEmail != nil {
		if u, ok := m.getByEmail[email]; ok {
			return u, nil
		}
	}
	return nil, apperr.NotFound("mock", "user not found")
}

func (m *mockUserRepo) UpdateKYC(_ context.Context, id string, status domain.KYCStatus) error {
	return nil
}

func TestRegister_ValidationErrors(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name   string
		params RegisterParams
		want   string
	}{
		{"empty email", RegisterParams{Email: "", Mobile: "123", Password: "password123", FullName: "Test", DOB: "1990-01-01", Country: "USA", Currency: "USD"}, "email is required"},
		{"empty mobile", RegisterParams{Email: "a@b.com", Mobile: "", Password: "password123", FullName: "Test", DOB: "1990-01-01", Country: "USA", Currency: "USD"}, "mobile is required"},
		{"empty password", RegisterParams{Email: "a@b.com", Mobile: "123", Password: "", FullName: "Test", DOB: "1990-01-01", Country: "USA", Currency: "USD"}, "password is required"},
		{"short password", RegisterParams{Email: "a@b.com", Mobile: "123", Password: "short", FullName: "Test", DOB: "1990-01-01", Country: "USA", Currency: "USD"}, "password must be at least 8 characters"},
		{"empty full_name", RegisterParams{Email: "a@b.com", Mobile: "123", Password: "password123", FullName: "", DOB: "1990-01-01", Country: "USA", Currency: "USD"}, "full_name is required"},
		{"empty dob", RegisterParams{Email: "a@b.com", Mobile: "123", Password: "password123", FullName: "Test", DOB: "", Country: "USA", Currency: "USD"}, "dob is required"},
		{"empty country", RegisterParams{Email: "a@b.com", Mobile: "123", Password: "password123", FullName: "Test", DOB: "1990-01-01", Country: "", Currency: "USD"}, "country is required"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			repo := &mockUserRepo{}
			auth := mustNewAuthManager(t)
			log := zaptest.NewLogger(t)
			uc := New(repo, auth, log)

			result, err := uc.Register(context.Background(), tt.params)
			require.Error(t, err)
			assert.Nil(t, result)
			var appErr *apperr.Error
			require.True(t, errors.As(err, &appErr))
			assert.Equal(t, apperr.KindValidation, appErr.Kind)
			assert.Contains(t, appErr.Message, tt.want)
			assert.Empty(t, repo.createCalls)
		})
	}
}

func TestRegister_InvalidDOB(t *testing.T) {
	t.Parallel()

	repo := &mockUserRepo{}
	auth := mustNewAuthManager(t)
	log := zaptest.NewLogger(t)
	uc := New(repo, auth, log)

	params := RegisterParams{
		Email:    "a@b.com",
		Mobile:   "123",
		Password: "password123",
		FullName: "Test User",
		DOB:      "not-a-date",
		Country:  "USA",
		Currency: "USD",
	}

	result, err := uc.Register(context.Background(), params)
	require.Error(t, err)
	assert.Nil(t, result)
	var appErr *apperr.Error
	require.True(t, errors.As(err, &appErr))
	assert.Equal(t, apperr.KindValidation, appErr.Kind)
	assert.Empty(t, repo.createCalls)
}

func TestRegister_RepoConflict(t *testing.T) {
	t.Parallel()

	repo := &mockUserRepo{createErr: apperr.Conflict("mock", "email already exists")}
	auth := mustNewAuthManager(t)
	log := zaptest.NewLogger(t)
	uc := New(repo, auth, log)

	params := RegisterParams{
		Email:    "a@b.com",
		Mobile:   "1234567890",
		Password: "password123",
		FullName: "Test User",
		DOB:      "1990-01-01",
		Country:  "USA",
		Currency: "USD",
	}

	result, err := uc.Register(context.Background(), params)
	require.Error(t, err)
	assert.Nil(t, result)
	var appErr *apperr.Error
	require.True(t, errors.As(err, &appErr))
	assert.Equal(t, apperr.KindConflict, appErr.Kind)
	assert.Len(t, repo.createCalls, 1)
}

func TestRegister_Success(t *testing.T) {
	t.Parallel()

	repo := &mockUserRepo{}
	auth := mustNewAuthManager(t)
	log := zaptest.NewLogger(t)
	uc := New(repo, auth, log)

	params := RegisterParams{
		Email:    "  User@Example.COM  ",
		Mobile:   "  1234567890  ",
		Password: "password123",
		FullName: "  Test User  ",
		DOB:      "1990-01-01",
		Country:  "  usa  ",
		Currency: "  usd  ",
	}

	result, err := uc.Register(context.Background(), params)
	require.NoError(t, err)
	require.NotNil(t, result)
	require.NotNil(t, result.User)
	assert.NotEmpty(t, result.User.ID)
	assert.Equal(t, "user@example.com", result.User.Email)
	assert.Equal(t, "1234567890", result.User.Mobile)
	assert.Equal(t, "Test User", result.User.FullName)
	assert.Equal(t, "USA", result.User.Country)
	assert.Equal(t, "USD", result.User.Currency)
	assert.NotEmpty(t, result.AccessToken)
	assert.NotEmpty(t, result.RefreshToken)
	assert.Len(t, repo.createCalls, 1)
	assert.Equal(t, result.User.ID, repo.createCalls[0].ID)
}

func mustNewAuthManager(t *testing.T) *auth.Manager {
	t.Helper()
	cfg := config.JWTConfig{
		Secret:          "test-secret-at-least-32-chars-long",
		AccessDuration:  15 * time.Minute,
		RefreshDuration: 7 * 24 * time.Hour,
		Issuer:          "go-betting-app-test",
	}
	return auth.NewManager(cfg)
}
