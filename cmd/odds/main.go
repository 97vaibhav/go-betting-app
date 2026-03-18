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

	oddsv1 "github.com/97vaibhav/go-betting-app/gen/go/odds/v1"
	"github.com/97vaibhav/go-betting-app/internal/odds/domain"
	grpchandler "github.com/97vaibhav/go-betting-app/internal/odds/handler/grpc"
	"github.com/97vaibhav/go-betting-app/internal/odds/repository/postgres"
	"github.com/97vaibhav/go-betting-app/internal/odds/publisher"
	"github.com/97vaibhav/go-betting-app/internal/odds/usecase"
	"github.com/97vaibhav/go-betting-app/pkg/auth"
	"github.com/97vaibhav/go-betting-app/pkg/config"
	"github.com/97vaibhav/go-betting-app/pkg/database"
	"github.com/97vaibhav/go-betting-app/pkg/interceptor"
	appkafka "github.com/97vaibhav/go-betting-app/pkg/kafka"
)

func main() {
	cfgPath := flag.String("config", "configs/odds.yaml", "path to config file")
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

	// GORM AutoMigrate Odds Domain Entities
	if err := database.AutoMigrate(db, &domain.FootballEvent{}, &domain.Market{}, &domain.Selection{}); err != nil {
		log.Fatal("failed to run auto-migration", zap.Error(err))
	}
	log.Info("database migration completed")

	authMgr := auth.NewManager(cfg.JWT)
	eventRepo := postgres.NewEventRepository(db, log)
	marketRepo := postgres.NewMarketRepository(db, log)

	// Kafka producer for match.event topic
	kafkaBrokers := []string{"localhost:9092"}
	matchEventProducer := appkafka.NewProducer(kafkaBrokers, "match.event", log)
	defer matchEventProducer.Close()
	eventPublisher := publisher.NewMatchEventPublisher(matchEventProducer, log)

	uc := usecase.NewOddsUseCase(eventRepo, marketRepo, eventPublisher, log)
	srv := grpchandler.NewServer(uc)

	// Since odds are usually public, skip auth for fetching events/markets/selections.
	// Note: UpdateEventResult should require auth in production (admin-only).
	skipMethods := map[string]struct{}{
		oddsv1.OddsService_GetEvents_FullMethodName:          {},
		oddsv1.OddsService_GetMarkets_FullMethodName:         {},
		oddsv1.OddsService_GetSelection_FullMethodName:       {},
		oddsv1.OddsService_UpdateEventResult_FullMethodName:  {},
	}

	grpcServer := grpc.NewServer(
		grpc.ChainUnaryInterceptor(
			interceptor.UnaryRecovery(log),
			interceptor.UnaryLogging(log),
			interceptor.UnaryAuth(authMgr, skipMethods),
		),
	)
	oddsv1.RegisterOddsServiceServer(grpcServer, srv)

	lis, err := net.Listen("tcp", fmt.Sprintf(":%d", cfg.Server.GRPCPort))
	if err != nil {
		log.Fatal("failed to listen", zap.Int("port", cfg.Server.GRPCPort), zap.Error(err))
	}

	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()

	go func() {
		log.Info("odds service started", zap.Int("grpc_port", cfg.Server.GRPCPort))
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
	log.Info("odds service stopped")
}
