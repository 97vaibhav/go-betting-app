package interceptor

import (
	"context"
	"log/slog"
	"time"

	"google.golang.org/grpc"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/metadata"
	"google.golang.org/grpc/status"

	"github.com/97vaibhav/go-betting-app/pkg/auth"
	apperr "github.com/97vaibhav/go-betting-app/pkg/errors"
	"github.com/97vaibhav/go-betting-app/pkg/id"
	"github.com/97vaibhav/go-betting-app/pkg/logger"
)

// -------------------------------------------------------------------
// Context keys
// -------------------------------------------------------------------

type userIDKey struct{}

// UserIDFromContext extracts the authenticated user ID from context.
func UserIDFromContext(ctx context.Context) (string, bool) {
	uid, ok := ctx.Value(userIDKey{}).(string)
	return uid, ok
}

// -------------------------------------------------------------------
// Logging interceptor
// -------------------------------------------------------------------

// UnaryLogging returns a unary server interceptor that logs every RPC call.
func UnaryLogging(log *slog.Logger) grpc.UnaryServerInterceptor {
	return func(
		ctx context.Context,
		req any,
		info *grpc.UnaryServerInfo,
		handler grpc.UnaryHandler,
	) (any, error) {
		reqID := id.New()
		ctx, log = logger.WithRequestID(ctx, log, reqID)

		start := time.Now()
		resp, err := handler(ctx, req)
		dur := time.Since(start)

		code := status.Code(err)
		attrs := []slog.Attr{
			slog.String("method", info.FullMethod),
			slog.String("code", code.String()),
			slog.Duration("duration", dur),
		}

		if err != nil {
			log.LogAttrs(ctx, slog.LevelError, "rpc failed", attrs...)
		} else {
			log.LogAttrs(ctx, slog.LevelInfo, "rpc ok", attrs...)
		}
		return resp, err
	}
}

// -------------------------------------------------------------------
// Auth interceptor
// -------------------------------------------------------------------

// UnaryAuth returns a unary server interceptor that validates JWT bearer
// tokens from the "authorization" metadata key and injects the user ID
// into the context. Methods listed in skipMethods bypass authentication.
func UnaryAuth(mgr *auth.Manager, skipMethods map[string]struct{}) grpc.UnaryServerInterceptor {
	return func(
		ctx context.Context,
		req any,
		info *grpc.UnaryServerInfo,
		handler grpc.UnaryHandler,
	) (any, error) {
		if _, ok := skipMethods[info.FullMethod]; ok {
			return handler(ctx, req)
		}

		md, ok := metadata.FromIncomingContext(ctx)
		if !ok {
			return nil, apperr.ToGRPCStatus(apperr.Unauthorized("auth.interceptor", "missing metadata"))
		}

		vals := md.Get("authorization")
		if len(vals) == 0 {
			return nil, apperr.ToGRPCStatus(apperr.Unauthorized("auth.interceptor", "missing authorization header"))
		}

		token := vals[0]
		const bearerPrefix = "Bearer "
		if len(token) > len(bearerPrefix) && token[:len(bearerPrefix)] == bearerPrefix {
			token = token[len(bearerPrefix):]
		}

		claims, err := mgr.ValidateToken(token)
		if err != nil {
			return nil, apperr.ToGRPCStatus(apperr.Unauthorized("auth.interceptor", "invalid token"))
		}

		ctx = context.WithValue(ctx, userIDKey{}, claims.UserID)
		return handler(ctx, req)
	}
}

// -------------------------------------------------------------------
// Recovery interceptor
// -------------------------------------------------------------------

// UnaryRecovery returns a unary server interceptor that catches panics and
// converts them into gRPC Internal errors.
func UnaryRecovery(log *slog.Logger) grpc.UnaryServerInterceptor {
	return func(
		ctx context.Context,
		req any,
		info *grpc.UnaryServerInfo,
		handler grpc.UnaryHandler,
	) (resp any, err error) {
		defer func() {
			if r := recover(); r != nil {
				log.ErrorContext(ctx, "panic recovered",
					slog.Any("panic", r),
					slog.String("method", info.FullMethod),
				)
				err = status.Errorf(codes.Internal, "internal error")
			}
		}()
		return handler(ctx, req)
	}
}
