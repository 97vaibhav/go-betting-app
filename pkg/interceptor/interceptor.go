package interceptor

import (
	"context"
	"fmt"
	"time"

	"go.uber.org/zap"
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
func UnaryLogging(log *zap.Logger) grpc.UnaryServerInterceptor {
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
		fields := []zap.Field{
			zap.String("method", info.FullMethod),
			zap.String("code", code.String()),
			zap.Duration("duration", dur),
		}

		if err != nil {
			log.Error("rpc failed", append(fields, zap.Error(err))...)
		} else {
			log.Info("rpc ok", fields...)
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
			return nil, apperr.ToGRPCStatus(apperr.Unauthorized("auth.interceptor", fmt.Sprintf("invalid token: %v", err)))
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
func UnaryRecovery(log *zap.Logger) grpc.UnaryServerInterceptor {
	return func(
		ctx context.Context,
		req any,
		info *grpc.UnaryServerInfo,
		handler grpc.UnaryHandler,
	) (resp any, err error) {
		defer func() {
			if r := recover(); r != nil {
				log.Error("panic recovered",
					zap.Any("panic", r),
					zap.String("method", info.FullMethod),
				)
				err = status.Errorf(codes.Internal, "internal error")
			}
		}()
		return handler(ctx, req)
	}
}

// ForwardAuthClientInterceptor automatically extracts the "authorization" metadata from the incoming context
// and attaches it to the outgoing context for backend-to-backend gRPC calls.
func ForwardAuthClientInterceptor() grpc.UnaryClientInterceptor {
	return func(ctx context.Context, method string, req, reply interface{}, cc *grpc.ClientConn, invoker grpc.UnaryInvoker, opts ...grpc.CallOption) error {
		md, ok := metadata.FromIncomingContext(ctx)
		if ok {
			if auth := md.Get("authorization"); len(auth) > 0 {
				ctx = metadata.AppendToOutgoingContext(ctx, "authorization", auth[0])
			}
		}
		return invoker(ctx, method, req, reply, cc, opts...)
	}
}
