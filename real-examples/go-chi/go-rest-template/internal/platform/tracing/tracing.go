// Package tracing is a no-op in the in-memory demo. No OTel exporter is
// created and no external collector is contacted.
package tracing

import (
	"context"
	"net/http"
)

// Setup returns a no-op shutdown function.
func Setup(_ context.Context, _ string) (func(context.Context) error, error) {
	return func(context.Context) error { return nil }, nil
}

// Middleware passes requests through without creating spans.
func Middleware(_ string) func(http.Handler) http.Handler {
	return func(next http.Handler) http.Handler { return next }
}
