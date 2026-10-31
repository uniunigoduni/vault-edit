package diagnostics

import (
	"context"
	"log/slog"
)

type Trace struct {
	RequestID   string
	SessionID   string
	OperationID string
}

type traceContextKey struct{}

// WithTrace carries non-sensitive correlation IDs through an HTTP handler
// to the underlying draft store without changing its storage semantics.
func WithTrace(ctx context.Context, trace Trace) context.Context {
	return context.WithValue(ctx, traceContextKey{}, trace)
}

// Logger adds the correlation IDs to nested operation logs.
func Logger(ctx context.Context) *slog.Logger {
	trace, ok := ctx.Value(traceContextKey{}).(Trace)
	if !ok {
		return slog.Default()
	}
	return slog.With(
		"request_id", trace.RequestID,
		"session_id", trace.SessionID,
		"operation_id", trace.OperationID,
	)
}
