package main

import (
	"context"
	"flag"
	"fmt"
	"net"
	"os"
	"os/signal"
	"syscall"

	"go.uber.org/zap"
	"google.golang.org/grpc"

	walletv1 "github.com/97vaibhav/go-betting-app/gen/go/wallet/v1"
	"github.com/97vaibhav/go-betting-app/internal/wallet/domain"
	grpchandler "github.com/97vaibhav/go-betting-app/internal/wallet/handler/grpc"
	"github.com/97vaibhav/go-betting-app/internal/wallet/repository/postgres"
	"github.com/97vaibhav/go-betting-app/internal/wallet/usecase"
	"github.com/97vaibhav/go-betting-app/pkg/auth"
	"github.com/97vaibhav/go-betting-app/pkg/config"
	"github.com/97vaibhav/go-betting-app/pkg/database"
	"github.com/97vaibhav/go-betting-app/pkg/interceptor"
)

func main() {
	cfgPath := flag.String("config", "configs/wallet.yaml", "path to config file")
	flag.Parse()

	log, _ := zap.NewProduction()
	defer log.Sync()

	cfg, err := config.Load(*cfgPath)
	if err != nil {
		log.Fatal("failed to load config", zap.Error(err))
	}

	db, err := database.Connect(cfg.Database, log)
	if err != nil {
		log.Fatal("failed to connect to database", zap.Error(err))
	}
	log.Info("connected to database", zap.String("db", cfg.Database.DBName))

	sqlDB, err := db.DB()
	if err != nil {
		log.Fatal("failed to get underlying sql.DB", zap.Error(err))
	}
	defer sqlDB.Close()

	if err := database.AutoMigrate(db, &domain.Wallet{}, &domain.WalletTransaction{}); err != nil {
		log.Fatal("failed to run auto-migration", zap.Error(err))
	}
	log.Info("database migration completed")

	authMgr := auth.NewManager(cfg.JWT)
	walletRepo := postgres.NewWalletRepository(db, log)
	ledgerRepo := postgres.NewLedgerRepository(db, log)
	uc := usecase.New(walletRepo, ledgerRepo, log)
	srv := grpchandler.NewServer(uc)

	// CreditFunds is triggered asynchronously from a Kafka consumer natively in the
	// Betting service, which possesses no user JWT. Skip auth for this internal M2M call.
	skipMethods := map[string]struct{}{
		walletv1.WalletService_CreditFunds_FullMethodName: {},
	}

	grpcServer := grpc.NewServer(
		grpc.ChainUnaryInterceptor(
			interceptor.UnaryRecovery(log),
			interceptor.UnaryLogging(log),
			interceptor.UnaryAuth(authMgr, skipMethods),
		),
	)
	walletv1.RegisterWalletServiceServer(grpcServer, srv)

	lis, err := net.Listen("tcp", fmt.Sprintf(":%d", cfg.Server.GRPCPort))
	if err != nil {
		log.Fatal("failed to listen", zap.Int("port", cfg.Server.GRPCPort), zap.Error(err))
	}

	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()

	go func() {
		log.Info("wallet service started", zap.Int("grpc_port", cfg.Server.GRPCPort))
		if err := grpcServer.Serve(lis); err != nil {
			log.Error("grpc server error", zap.Error(err))
			cancel()
		}
	}()

	quit := make(chan os.Signal, 1)
	signal.Notify(quit, syscall.SIGINT, syscall.SIGTERM)

	select {
	case sig := <-quit:
		log.Info("shutting down", zap.String("signal", sig.String()))
	case <-ctx.Done():
	}

	grpcServer.GracefulStop()
	log.Info("wallet service stopped")
}

