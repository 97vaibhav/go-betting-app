//go:build integration

package postgres

import (
	"context"
	"fmt"
	"sync"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	tcpostgres "github.com/testcontainers/testcontainers-go/modules/postgres"
	"go.uber.org/zap"
	"gorm.io/driver/postgres"
	"gorm.io/gorm"
	gormlogger "gorm.io/gorm/logger"

	"github.com/97vaibhav/go-betting-app/internal/wallet/domain"
	"github.com/97vaibhav/go-betting-app/pkg/id"
)

func startWalletTestPostgres(t *testing.T) (dsn string, cleanup func()) {
	t.Helper()

	ctx := context.Background()
	pgContainer, err := tcpostgres.Run(ctx, "postgres:16-alpine",
		tcpostgres.WithDatabase("wallet_test"),
		tcpostgres.WithUsername("betting"),
		tcpostgres.WithPassword("betting_secret"),
		tcpostgres.BasicWaitStrategies(),
	)
	require.NoError(t, err)

	port, err := pgContainer.MappedPort(ctx, "5432")
	require.NoError(t, err)
	// Use 127.0.0.1 on macOS/Docker - Host() can return a value that triggers Unix socket usage.
	dsn = fmt.Sprintf("postgres://betting:betting_secret@127.0.0.1:%s/wallet_test?sslmode=disable", port.Port())

	cleanup = func() {
		_ = pgContainer.Terminate(ctx)
	}
	return dsn, cleanup
}

func TestWalletRepositories_Integration(t *testing.T) {
	dsn, cleanup := startWalletTestPostgres(t)
	defer cleanup()

	log := zap.NewNop()
	db, err := gorm.Open(postgres.Open(dsn), &gorm.Config{
		Logger: gormlogger.Default.LogMode(gormlogger.Silent),
	})
	require.NoError(t, err)

	sqlDB, err := db.DB()
	require.NoError(t, err)
	defer sqlDB.Close()

	require.NoError(t, db.AutoMigrate(&domain.Wallet{}, &domain.WalletTransaction{}))
	require.NoError(t, db.Exec(`
		CREATE UNIQUE INDEX IF NOT EXISTS idx_wallet_tx_idempotency
		ON wallet_transactions (reference_type, reference_id, type);
	`).Error)

	walletRepo := NewWalletRepository(db, log)
	txRepo := NewTransactionRepository(db, log)
	ledgerRepo := NewLedgerRepository(db, log)
	ctx := context.Background()

	t.Run("GetOrCreateByUserID creates then returns same wallet", func(t *testing.T) {
		userID := "11111111-1111-1111-1111-111111111111"

		w1, err := walletRepo.GetOrCreateByUserID(ctx, userID)
		require.NoError(t, err)
		require.NotNil(t, w1)
		assert.Equal(t, userID, w1.UserID)

		w2, err := walletRepo.GetOrCreateByUserID(ctx, userID)
		require.NoError(t, err)
		require.NotNil(t, w2)
		assert.Equal(t, w1.ID, w2.ID)
	})

	t.Run("UpdateBalanceOptimistic updates only on expected version", func(t *testing.T) {
		userID := "22222222-2222-2222-2222-222222222222"
		w, err := walletRepo.GetOrCreateByUserID(ctx, userID)
		require.NoError(t, err)
		require.NotNil(t, w)

		ok, err := walletRepo.UpdateBalanceOptimistic(ctx, w.ID, w.Version, 1000, 0)
		require.NoError(t, err)
		assert.True(t, ok)

		ok, err = walletRepo.UpdateBalanceOptimistic(ctx, w.ID, w.Version, 2000, 0)
		require.NoError(t, err)
		assert.False(t, ok)

		got, err := walletRepo.GetByUserID(ctx, userID)
		require.NoError(t, err)
		assert.Equal(t, int64(1000), got.RealBalanceCents)
		assert.Equal(t, 2, got.Version)
	})

	t.Run("TransactionRepository enforces idempotency unique index", func(t *testing.T) {
		userID := "33333333-3333-3333-3333-333333333333"
		w, err := walletRepo.GetOrCreateByUserID(ctx, userID)
		require.NoError(t, err)

		refID := "bet-abc-123"
		t1 := &domain.WalletTransaction{
			ID:                id.New(),
			WalletID:          w.ID,
			Type:              domain.TransactionTypeDebit,
			AmountCents:       500,
			BalanceAfterCents: 0,
			ReferenceType:     domain.ReferenceTypeBet,
			ReferenceID:       refID,
			Description:       "test debit",
		}
		require.NoError(t, txRepo.Create(ctx, t1))

		got, err := txRepo.GetByReference(ctx, domain.ReferenceTypeBet, refID, domain.TransactionTypeDebit)
		require.NoError(t, err)
		require.NotNil(t, got)
		assert.Equal(t, t1.ID, got.ID)

		dup := &domain.WalletTransaction{
			ID:                id.New(),
			WalletID:          w.ID,
			Type:              domain.TransactionTypeDebit,
			AmountCents:       500,
			BalanceAfterCents: 0,
			ReferenceType:     domain.ReferenceTypeBet,
			ReferenceID:       refID,
			Description:       "duplicate",
		}
		err = txRepo.Create(ctx, dup)
		require.Error(t, err)
		assert.Contains(t, err.Error(), "already exists")
	})

	t.Run("LedgerRepository idempotency under concurrency (same reference debited once)", func(t *testing.T) {
		userID := "44444444-4444-4444-4444-444444444444"

		_, creditTx, err := ledgerRepo.Credit(ctx, userID, 1000, domain.ReferenceTypeDeposit, "dep-444", "seed")
		require.NoError(t, err)
		require.NotNil(t, creditTx)

		refType := domain.ReferenceTypeBet
		refID := "bet-444"

		const goroutines = 2
		var wg sync.WaitGroup
		wg.Add(goroutines)

		type result struct {
			tx  *domain.WalletTransaction
			err error
		}
		results := make(chan result, goroutines)

		for i := 0; i < goroutines; i++ {
			go func() {
				defer wg.Done()
				_, tx, derr := ledgerRepo.Debit(ctx, userID, 50, refType, refID, "stake")
				results <- result{tx: tx, err: derr}
			}()
		}
		wg.Wait()
		close(results)

		var txIDs []string
		for r := range results {
			require.NoError(t, r.err)
			require.NotNil(t, r.tx)
			txIDs = append(txIDs, r.tx.ID)
		}
		require.Len(t, txIDs, goroutines)
		assert.Equal(t, txIDs[0], txIDs[1], "idempotent concurrent calls should return same tx")

		w, err := walletRepo.GetByUserID(ctx, userID)
		require.NoError(t, err)
		assert.Equal(t, int64(950), w.RealBalanceCents)

		var debitCount int64
		require.NoError(t, db.Model(&domain.WalletTransaction{}).
			Where("wallet_id = ? AND type = ?", w.ID, domain.TransactionTypeDebit).
			Count(&debitCount).Error)
		assert.Equal(t, int64(1), debitCount)
	})

	t.Run("LedgerRepository optimistic locking under concurrency (many debits succeed)", func(t *testing.T) {
		userID := "55555555-5555-5555-5555-555555555555"

		_, creditTx, err := ledgerRepo.Credit(ctx, userID, 1000, domain.ReferenceTypeDeposit, "dep-555", "seed")
		require.NoError(t, err)
		require.NotNil(t, creditTx)

		const (
			goroutines = 5
			amount     = int64(50)
		)

		var wg sync.WaitGroup
		wg.Add(goroutines)

		errs := make(chan error, goroutines)
		for i := 0; i < goroutines; i++ {
			i := i
			go func() {
				defer wg.Done()
				refID := fmt.Sprintf("bet-555-%d", i)
				_, _, derr := ledgerRepo.Debit(ctx, userID, amount, domain.ReferenceTypeBet, refID, "stake")
				errs <- derr
			}()
		}
		wg.Wait()
		close(errs)

		for err := range errs {
			require.NoError(t, err)
		}

		w, err := walletRepo.GetByUserID(ctx, userID)
		require.NoError(t, err)
		assert.Equal(t, int64(1000-goroutines*amount), w.RealBalanceCents)

		var debitCount int64
		require.NoError(t, db.Model(&domain.WalletTransaction{}).
			Where("wallet_id = ? AND type = ?", w.ID, domain.TransactionTypeDebit).
			Count(&debitCount).Error)
		assert.Equal(t, int64(goroutines), debitCount)
	})
}

