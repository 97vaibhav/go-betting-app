//go:build integration

package postgres

import (
	"context"
	"fmt"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"go.uber.org/zap"
	"gorm.io/driver/postgres"
	"gorm.io/gorm"
	gormlogger "gorm.io/gorm/logger"

	"github.com/97vaibhav/go-betting-app/internal/identity/domain"
	tcpostgres "github.com/testcontainers/testcontainers-go/modules/postgres"
)

func startTestPostgres(t *testing.T) (dsn string, cleanup func()) {
	t.Helper()

	ctx := context.Background()
	pgContainer, err := tcpostgres.Run(ctx, "postgres:16-alpine",
		tcpostgres.WithDatabase("identity_test"),
		tcpostgres.WithUsername("betting"),
		tcpostgres.WithPassword("betting_secret"),
		tcpostgres.BasicWaitStrategies(),
	)
	require.NoError(t, err)

	port, err := pgContainer.MappedPort(ctx, "5432")
	require.NoError(t, err)
	// Use 127.0.0.1 on macOS/Docker - Host() can return a value that triggers Unix socket usage
	dsn = fmt.Sprintf("postgres://betting:betting_secret@127.0.0.1:%s/identity_test?sslmode=disable", port.Port())

	cleanup = func() {
		_ = pgContainer.Terminate(ctx)
	}
	return dsn, cleanup
}

func TestUserRepository_Integration(t *testing.T) {
	dsn, cleanup := startTestPostgres(t)
	defer cleanup()

	log := zap.NewNop()
	db, err := gorm.Open(postgres.Open(dsn), &gorm.Config{
		Logger: gormlogger.Default.LogMode(gormlogger.Silent),
	})
	require.NoError(t, err)

	sqlDB, err := db.DB()
	require.NoError(t, err)
	defer sqlDB.Close()

	require.NoError(t, db.AutoMigrate(&domain.User{}))

	repo := NewUserRepository(db, log)
	ctx := context.Background()

	t.Run("Create and GetByID", func(t *testing.T) {
		user := &domain.User{
			ID:           "a1b2c3d4-e5f6-7890-abcd-ef1234567890",
			Email:        "create-id@test.com",
			Mobile:       "+1234567890",
			PasswordHash: "hash",
			FullName:     "Create Test",
			DOB:          time.Date(1990, 1, 15, 0, 0, 0, 0, time.UTC),
			Country:      "USA",
			Currency:     "USD",
			KYCStatus:    domain.KYCStatusPending,
			IsVerified:   false,
			CreatedAt:    time.Now(),
			UpdatedAt:    time.Now(),
		}

		err := repo.Create(ctx, user)
		require.NoError(t, err)

		got, err := repo.GetByID(ctx, user.ID)
		require.NoError(t, err)
		require.NotNil(t, got)
		assert.Equal(t, user.ID, got.ID)
		assert.Equal(t, user.Email, got.Email)
		assert.Equal(t, user.FullName, got.FullName)
	})

	t.Run("Create and GetByEmail", func(t *testing.T) {
		user := &domain.User{
			ID:           "b2c3d4e5-f6a7-8901-bcde-f12345678901",
			Email:        "create-email@test.com",
			Mobile:       "+1234567891",
			PasswordHash: "hash",
			FullName:     "Email Test",
			DOB:          time.Date(1985, 5, 20, 0, 0, 0, 0, time.UTC),
			Country:      "IND",
			Currency:     "INR",
			KYCStatus:    domain.KYCStatusPending,
			IsVerified:   false,
			CreatedAt:    time.Now(),
			UpdatedAt:    time.Now(),
		}

		err := repo.Create(ctx, user)
		require.NoError(t, err)

		got, err := repo.GetByEmail(ctx, user.Email)
		require.NoError(t, err)
		require.NotNil(t, got)
		assert.Equal(t, user.ID, got.ID)
		assert.Equal(t, user.Email, got.Email)
	})

	t.Run("GetByID_NotFound", func(t *testing.T) {
		got, err := repo.GetByID(ctx, "00000000-0000-0000-0000-000000000000")
		require.Error(t, err)
		assert.Nil(t, got)
		assert.Contains(t, err.Error(), "not found")
	})

	t.Run("GetByEmail_NotFound", func(t *testing.T) {
		got, err := repo.GetByEmail(ctx, "nonexistent@test.com")
		require.Error(t, err)
		assert.Nil(t, got)
		assert.Contains(t, err.Error(), "not found")
	})

	t.Run("Create_DuplicateEmail", func(t *testing.T) {
		user := &domain.User{
			ID:           "c3d4e5f6-a7b8-9012-cdef-123456789012",
			Email:        "duplicate@test.com",
			Mobile:       "+1234567892",
			PasswordHash: "hash",
			FullName:     "Dup Test",
			DOB:          time.Date(1992, 3, 10, 0, 0, 0, 0, time.UTC),
			Country:      "GBR",
			Currency:     "GBP",
			KYCStatus:    domain.KYCStatusPending,
			IsVerified:   false,
			CreatedAt:    time.Now(),
			UpdatedAt:    time.Now(),
		}

		err := repo.Create(ctx, user)
		require.NoError(t, err)

		dup := &domain.User{
			ID:           "d4e5f6a7-b8c9-0123-def0-234567890123",
			Email:        "duplicate@test.com",
			Mobile:       "+1234567893",
			PasswordHash: "hash",
			FullName:     "Dup2",
			DOB:          time.Date(1993, 1, 1, 0, 0, 0, 0, time.UTC),
			Country:      "USA",
			Currency:     "USD",
			KYCStatus:    domain.KYCStatusPending,
			IsVerified:   false,
			CreatedAt:    time.Now(),
			UpdatedAt:    time.Now(),
		}

		err = repo.Create(ctx, dup)
		require.Error(t, err)
		assert.Contains(t, err.Error(), "already exists")
	})

	t.Run("UpdateKYC", func(t *testing.T) {
		user := &domain.User{
			ID:           "e5f6a7b8-c9d0-1234-ef01-345678901234",
			Email:        "kyc@test.com",
			Mobile:       "+1234567894",
			PasswordHash: "hash",
			FullName:     "KYC Test",
			DOB:          time.Date(1988, 7, 7, 0, 0, 0, 0, time.UTC),
			Country:      "USA",
			Currency:     "USD",
			KYCStatus:    domain.KYCStatusPending,
			IsVerified:   false,
			CreatedAt:    time.Now(),
			UpdatedAt:    time.Now(),
		}

		require.NoError(t, repo.Create(ctx, user))

		err := repo.UpdateKYC(ctx, user.ID, domain.KYCStatusVerified)
		require.NoError(t, err)

		got, err := repo.GetByID(ctx, user.ID)
		require.NoError(t, err)
		require.NotNil(t, got)
		assert.Equal(t, domain.KYCStatusVerified, got.KYCStatus)
	})

	t.Run("UpdateKYC_NotFound", func(t *testing.T) {
		err := repo.UpdateKYC(ctx, "00000000-0000-0000-0000-000000000099", domain.KYCStatusVerified)
		require.Error(t, err)
		assert.Contains(t, err.Error(), "not found")
	})
}
