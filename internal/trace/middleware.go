package trace

import (
	"context"
	"log/slog"
	"net/http"

	"github.com/google/uuid"
)

type keyType string

const TraceId keyType = "traceId"

func TraceMiddleware(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		traceIdvalue := uuid.New().String()
		r = r.WithContext(context.WithValue(r.Context(), TraceId, traceIdvalue))
		slog.InfoContext(r.Context(), "TraceMiddleware")
		next.ServeHTTP(w, r)
	})
}
