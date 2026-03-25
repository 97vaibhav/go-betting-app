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
	"google.golang.org/grpc/credentials/insecure"

	bettingv1 "github.com/97vaibhav/go-betting-app/gen/go/betting/v1"
	"github.com/97vaibhav/go-betting-app/internal/betting/domain"
	gatewaygrpc "github.com/97vaibhav/go-betting-app/internal/betting/gateway/grpc"
	"github.com/97vaibhav/go-betting-app/internal/betting/grader"
	handlergrpc "github.com/97vaibhav/go-betting-app/internal/betting/handler/grpc"
	"github.com/97vaibhav/go-betting-app/internal/betting/publisher"
	betpostgres "github.com/97vaibhav/go-betting-app/internal/betting/repository/postgres"
	"github.com/97vaibhav/go-betting-app/internal/betting/usecase"
	"github.com/97vaibhav/go-betting-app/internal/betting/consumer"

	"github.com/97vaibhav/go-betting-app/pkg/auth"
	"github.com/97vaibhav/go-betting-app/pkg/config"
	"github.com/97vaibhav/go-betting-app/pkg/database"
	"github.com/97vaibhav/go-betting-app/pkg/interceptor"
	appkafka "github.com/97vaibhav/go-betting-app/pkg/kafka"
)

func main() {
	cfgPath := flag.String("config", "configs/betting.yaml", "path to config file")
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

	if err := database.AutoMigrate(db, &domain.BetSlip{}, &domain.BetLeg{}); err != nil {
		log.Fatal("failed to run auto-migration", zap.Error(err))
	}
	log.Info("database migration completed")

	authMgr := auth.NewManager(cfg.JWT)
	betRepo := betpostgres.NewBetRepository(db, log)

	oddsAddress := cfg.Gateway.OddsAddress
	walletAddress := cfg.Gateway.WalletAddress
	
	if oddsAddress == "" {
		oddsAddress = "localhost:50053"
	}
	if walletAddress == "" {
		walletAddress = "localhost:50052"
	}

	oddsConn, err := grpc.Dial(
		oddsAddress,
		grpc.WithTransportCredentials(insecure.NewCredentials()),
		grpc.WithUnaryInterceptor(interceptor.ForwardAuthClientInterceptor()),
	)
	if err != nil {
		log.Fatal("failed to dial odds service", zap.Error(err))
	}
	defer oddsConn.Close()
	oddsGateway := gatewaygrpc.NewOddsGateway(oddsConn, log)

	walletConn, err := grpc.Dial(
		walletAddress,
		grpc.WithTransportCredentials(insecure.NewCredentials()),
		grpc.WithUnaryInterceptor(interceptor.ForwardAuthClientInterceptor()),
	)
	if err != nil {
		log.Fatal("failed to dial wallet service", zap.Error(err))
	}
	defer walletConn.Close()
	walletGateway := gatewaygrpc.NewWalletGateway(walletConn, log)

	// Kafka Setup
	kafkaBrokers := []string{"localhost:9092"}
	placedProducer := appkafka.NewProducer(kafkaBrokers, "bet.placed", log)
	defer placedProducer.Close()
	settledProducer := appkafka.NewProducer(kafkaBrokers, "bet.settled", log)
	defer settledProducer.Close()
	
	betPublisher := publisher.NewBetEventPublisher(placedProducer, settledProducer, log)
	graders := grader.NewDefaultRegistry()

	betUseCase := usecase.NewBettingUseCase(betRepo, oddsGateway, walletGateway, betPublisher, graders, log)
	betHandler := handlergrpc.NewServer(betUseCase)

	// Match Event Consumer Setup
	matchConsumer := appkafka.NewConsumer(kafkaBrokers, "match.event", "betting-service", log)
	defer matchConsumer.Close()
	
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()

	// Start Kafka consumer in background
	go func() {
		evConsumer := consumer.NewMatchEventConsumer(matchConsumer, betUseCase, log)
		evConsumer.Start(ctx)
	}()

	skipMethods := map[string]struct{}{} // All endpoints require auth

	grpcServer := grpc.NewServer(
		grpc.ChainUnaryInterceptor(
			interceptor.UnaryRecovery(log),
			interceptor.UnaryLogging(log),
			interceptor.UnaryAuth(authMgr, skipMethods),
		),
	)

	bettingv1.RegisterBettingServiceServer(grpcServer, betHandler)

	lis, err := net.Listen("tcp", fmt.Sprintf(":%d", cfg.Server.GRPCPort))
	if err != nil {
		log.Fatal("failed to listen", zap.Int("port", cfg.Server.GRPCPort), zap.Error(err))
	}

	go func() {
		log.Info("betting service started", zap.Int("grpc_port", cfg.Server.GRPCPort))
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
		cancel() // This will signal the Kafka consumer to stop
	case <-ctx.Done():
	}

	grpcServer.GracefulStop()
	log.Info("betting service stopped")
}

