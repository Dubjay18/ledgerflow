package logger

import (
	"context"
	"log/slog"
	"os"
)

type contextKey string

const (
	RequestIDKey contextKey = "request_id"
	TraceIDKey   contextKey = "trace_id"
)

type Environment string

const (
	Development Environment = "development"
	Production  Environment = "production"
	Testing     Environment = "testing"
)

type Config struct {
	Environment Environment
	Level       slog.Level
	AddSource   bool
}

func DefaultConfig() Config {
	return Config{
		Environment: Development,
		Level:       slog.LevelInfo,
		AddSource:   false,
	}
}

func New(cfg Config) *slog.Logger {
	opts := &slog.HandlerOptions{
		Level:     cfg.Level,
		AddSource: cfg.AddSource,
	}

	var handler slog.Handler

	switch cfg.Environment {
	case Development, Testing:
		handler = slog.NewTextHandler(os.Stdout, opts)
	case Production:
		handler = slog.NewJSONHandler(os.Stdout, opts)
	default:
		handler = slog.NewTextHandler(os.Stdout, opts)
	}

	return slog.New(handler)
}

func NewDevelopment() *slog.Logger {
	return New(Config{
		Environment: Development,
		Level:       slog.LevelDebug,
		AddSource:   true,
	})
}
func NewProduction() *slog.Logger {
	return New(Config{
		Environment: Production,
		Level:       slog.LevelInfo,
		AddSource:   false,
	})
}

func NewTesting() *slog.Logger {
	return New(Config{
		Environment: Testing,
		Level:       slog.LevelWarn,
		AddSource:   false,
	})
}

func WithRequestID(ctx context.Context, requestID string) context.Context {
	return context.WithValue(ctx, RequestIDKey, requestID)
}

func WithTraceID(ctx context.Context, traceID string) context.Context {
	return context.WithValue(ctx, TraceIDKey, traceID)
}

func FromContext(ctx context.Context, base *slog.Logger) *slog.Logger {
	if base == nil {
		base = slog.Default()
	}

	attrs := make([]any, 0, 4)

	if reqID, ok := ctx.Value(RequestIDKey).(string); ok && reqID != "" {
		attrs = append(attrs, "request_id", reqID)
	}
	if traceID, ok := ctx.Value(TraceIDKey).(string); ok && traceID != "" {
		attrs = append(attrs, "trace_id", traceID)
	}

	if len(attrs) == 0 {
		return base
	}

	return base.With(attrs...)
}

func LogTransfer(log *slog.Logger, fromAccount, toAccount string, amount int64, idempotencyKey string) *slog.Logger {
	return log.With(
		"from_account", fromAccount,
		"to_account", toAccount,
		"amount", amount,
		"idempotency_key", idempotencyKey,
	)
}

func LogAccount(log *slog.Logger, accountID string, operation string) *slog.Logger {
	return log.With(
		"account_id", accountID,
		"operation", operation,
	)
}
