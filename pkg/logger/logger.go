package logger

import (
	"context"
	"io"
	"log/slog"
	"os"
)

type ctxKey struct{}

// New creates a structured JSON logger at the given level writing to w.
// If w is nil, os.Stdout is used.
func New(level slog.Level, w io.Writer) *slog.Logger {
	if w == nil {
		w = os.Stdout
	}
	return slog.New(slog.NewJSONHandler(w, &slog.HandlerOptions{
		Level:     level,
		AddSource: true,
	}))
}

// Default returns a production-ready logger (JSON, info level, stdout).
func Default() *slog.Logger {
	return New(slog.LevelInfo, nil)
}

// WithRequestID returns a child context carrying the given request ID and a
// logger enriched with the "request_id" attribute.
func WithRequestID(ctx context.Context, logger *slog.Logger, requestID string) (context.Context, *slog.Logger) {
	l := logger.With(slog.String("request_id", requestID))
	ctx = context.WithValue(ctx, ctxKey{}, l)
	return ctx, l
}

// FromContext extracts the logger stored by WithRequestID. Falls back to
// the package-level default if none is found.
func FromContext(ctx context.Context) *slog.Logger {
	if l, ok := ctx.Value(ctxKey{}).(*slog.Logger); ok {
		return l
	}
	return Default()
}
