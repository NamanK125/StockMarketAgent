package log

import (
	"context"
	"io"
	"log/slog"
	"os"
	"sync"
)

var (
	mu     sync.Mutex
	logger *slog.Logger
)

// Init initializes the global logger with the given level and output format.
// Must be called once at application startup.
func Init(level string, format string, out io.Writer) error {
	if out == nil {
		out = os.Stdout
	}

	var logLevel slog.Level
	switch level {
	case "DEBUG":
		logLevel = slog.LevelDebug
	case "INFO":
		logLevel = slog.LevelInfo
	case "WARN":
		logLevel = slog.LevelWarn
	case "ERROR":
		logLevel = slog.LevelError
	default:
		logLevel = slog.LevelInfo
	}

	var handler slog.Handler
	if format == "json" {
		handler = slog.NewJSONHandler(out, &slog.HandlerOptions{
			Level: logLevel,
		})
	} else {
		handler = slog.NewTextHandler(out, &slog.HandlerOptions{
			Level: logLevel,
		})
	}

	mu.Lock()
	logger = slog.New(handler)
	mu.Unlock()

	return nil
}

// getLogger returns the global logger, or creates a default one if not initialized.
func getLogger() *slog.Logger {
	mu.Lock()
	defer mu.Unlock()

	if logger == nil {
		logger = slog.New(slog.NewJSONHandler(os.Stdout, &slog.HandlerOptions{
			Level: slog.LevelInfo,
		}))
	}

	return logger
}

// Debug logs a debug-level message with context.
func Debug(ctx context.Context, msg string, args ...any) {
	attrs := extractContextAttrs(ctx)
	getLogger().DebugContext(ctx, msg, append(attrs, args...)...)
}

// Info logs an info-level message with context.
func Info(ctx context.Context, msg string, args ...any) {
	attrs := extractContextAttrs(ctx)
	getLogger().InfoContext(ctx, msg, append(attrs, args...)...)
}

// Warn logs a warn-level message with context.
func Warn(ctx context.Context, msg string, args ...any) {
	attrs := extractContextAttrs(ctx)
	getLogger().WarnContext(ctx, msg, append(attrs, args...)...)
}

// Error logs an error-level message with context.
func Error(ctx context.Context, msg string, args ...any) {
	attrs := extractContextAttrs(ctx)
	getLogger().ErrorContext(ctx, msg, append(attrs, args...)...)
}

// extractContextAttrs extracts RequestID and Component from context and returns them as slog attributes.
func extractContextAttrs(ctx context.Context) []any {
	var attrs []any

	if requestID := ctx.Value(contextKeyRequestID); requestID != nil {
		attrs = append(attrs, slog.String("request_id", requestID.(string)))
	}

	if component := ctx.Value(contextKeyComponent); component != nil {
		attrs = append(attrs, slog.String("component", component.(string)))
	}

	return attrs
}
