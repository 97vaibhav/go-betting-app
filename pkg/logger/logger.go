package logger

import (
	"context"

	"go.uber.org/zap"
)

type ctxKey struct{}

// Default returns a production-ready zap logger (JSON, info level, stdout).
func Default() *zap.Logger {
	l, _ := zap.NewProduction()
	return l
}

// WithRequestID returns a child context carrying a logger enriched with
// the "request_id" field and the enriched logger itself.
func WithRequestID(ctx context.Context, log *zap.Logger, requestID string) (context.Context, *zap.Logger) {
	l := log.With(zap.String("request_id", requestID))
	return context.WithValue(ctx, ctxKey{}, l), l
}

// FromContext extracts the logger stored by WithRequestID. Falls back to
// the package-level default if none is found.
func FromContext(ctx context.Context) *zap.Logger {
	if l, ok := ctx.Value(ctxKey{}).(*zap.Logger); ok {
		return l
	}
	return Default()
}
