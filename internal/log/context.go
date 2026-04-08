package log

import (
	"context"

	"github.com/google/uuid"
)

type contextKey string

const (
	contextKeyRequestID contextKey = "request_id"
	contextKeyComponent contextKey = "component"
)

// WithRequestID adds a request ID to the context.
func WithRequestID(ctx context.Context, requestID string) context.Context {
	if requestID == "" {
		requestID = uuid.New().String()
	}
	return context.WithValue(ctx, contextKeyRequestID, requestID)
}

// WithComponent adds a component name to the context.
func WithComponent(ctx context.Context, component string) context.Context {
	return context.WithValue(ctx, contextKeyComponent, component)
}

// GetRequestID retrieves the request ID from context, or returns empty string if not present.
func GetRequestID(ctx context.Context) string {
	if requestID := ctx.Value(contextKeyRequestID); requestID != nil {
		return requestID.(string)
	}
	return ""
}

// GetComponent retrieves the component name from context, or returns empty string if not present.
func GetComponent(ctx context.Context) string {
	if component := ctx.Value(contextKeyComponent); component != nil {
		return component.(string)
	}
	return ""
}
