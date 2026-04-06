package main

import (
	"context"
	"flag"
	"fmt"
	"net/http"
	"os"
	"os/signal"
	"syscall"

	"github.com/grpc-ecosystem/grpc-gateway/v2/runtime"
	"go.uber.org/zap"
	"google.golang.org/grpc"
	"google.golang.org/grpc/credentials/insecure"
	"google.golang.org/protobuf/encoding/protojson"

	bettingv1 "github.com/97vaibhav/go-betting-app/gen/go/betting/v1"
	identityv1 "github.com/97vaibhav/go-betting-app/gen/go/identity/v1"
	oddsv1 "github.com/97vaibhav/go-betting-app/gen/go/odds/v1"
	walletv1 "github.com/97vaibhav/go-betting-app/gen/go/wallet/v1"
	"github.com/97vaibhav/go-betting-app/pkg/config"
)

func main() {
	cfgPath := flag.String("config", "configs/api-gateway.yaml", "path to config file")
	flag.Parse()

	log, _ := zap.NewProduction()
	defer log.Sync()

	cfg, err := config.Load(*cfgPath)
	if err != nil {
		log.Fatal("failed to load config", zap.Error(err))
	}

	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()

	mux := runtime.NewServeMux(
		runtime.WithIncomingHeaderMatcher(customHeaderMatcher),
		runtime.WithMarshalerOption(runtime.MIMEWildcard, &runtime.JSONPb{
			MarshalOptions: protojson.MarshalOptions{
				UseProtoNames:   true,
				EmitUnpopulated: true,
			},
			UnmarshalOptions: protojson.UnmarshalOptions{
				DiscardUnknown: true,
			},
		}),
	)

	opts := []grpc.DialOption{grpc.WithTransportCredentials(insecure.NewCredentials())}

	// Register Identity Service
	err = identityv1.RegisterIdentityServiceHandlerFromEndpoint(ctx, mux, cfg.Gateway.IdentityAddress, opts)
	if err != nil {
		log.Fatal("failed to register identity handler", zap.Error(err))
	}

	// Register Wallet Service
	err = walletv1.RegisterWalletServiceHandlerFromEndpoint(ctx, mux, cfg.Gateway.WalletAddress, opts)
	if err != nil {
		log.Fatal("failed to register wallet handler", zap.Error(err))
	}

	// Register Odds Service
	err = oddsv1.RegisterOddsServiceHandlerFromEndpoint(ctx, mux, cfg.Gateway.OddsAddress, opts)
	if err != nil {
		log.Fatal("failed to register odds handler", zap.Error(err))
	}

	// Register Betting Service
	err = bettingv1.RegisterBettingServiceHandlerFromEndpoint(ctx, mux, cfg.Gateway.BettingAddress, opts)
	if err != nil {
		log.Fatal("failed to register betting handler", zap.Error(err))
	}

	// Add simple health check
	err = mux.HandlePath("GET", "/health", func(w http.ResponseWriter, r *http.Request, pathParams map[string]string) {
		w.WriteHeader(http.StatusOK)
		w.Write([]byte("OK"))
	})
	if err != nil {
		log.Error("failed to register health check", zap.Error(err))
	}

	server := &http.Server{
		Addr:    fmt.Sprintf(":%d", cfg.Server.HTTPPort),
		Handler: withCORS(withLogging(mux, log)),
	}

	go func() {
		log.Info("api-gateway started", zap.Int("http_port", cfg.Server.HTTPPort))
		if err := server.ListenAndServe(); err != nil && err != http.ErrServerClosed {
			log.Error("http server error", zap.Error(err))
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

	if err := server.Shutdown(context.Background()); err != nil {
		log.Error("server shutdown failed", zap.Error(err))
	}
	log.Info("api-gateway stopped")
}

func customHeaderMatcher(key string) (string, bool) {
	switch key {
	case "Authorization":
		return "authorization", true
	default:
		return runtime.DefaultHeaderMatcher(key)
	}
}

func withLogging(next http.Handler, log *zap.Logger) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		log.Info("http request",
			zap.String("method", r.Method),
			zap.String("path", r.URL.Path),
			zap.String("remote_addr", r.RemoteAddr),
		)
		next.ServeHTTP(w, r)
	})
}

func withCORS(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Access-Control-Allow-Origin", "*")
		w.Header().Set("Access-Control-Allow-Methods", "GET, POST, PUT, DELETE, OPTIONS, PATCH")
		w.Header().Set("Access-Control-Allow-Headers", "Content-Type, Authorization, X-Requested-With")

		if r.Method == "OPTIONS" {
			w.WriteHeader(http.StatusOK)
			return
		}

		next.ServeHTTP(w, r)
	})
}
