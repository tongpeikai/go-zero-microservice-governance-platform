package tracing

import (
	"context"
	"fmt"
	"github.com/zeromicro/go-zero-microservice-governance-platform/internal/auth"
	"google.golang.org/grpc/metadata"
	"net/http"
	"strings"
)

type contextKey string

const identityContextKey contextKey = "identity"

func WithIdentity(ctx context.Context, id auth.Identity) context.Context {
	return context.WithValue(ctx, identityContextKey, id)
}
func FromContext(ctx context.Context) (auth.Identity, bool) {
	v, ok := ctx.Value(identityContextKey).(auth.Identity)
	return v, ok
}
func InjectHTTP(ctx context.Context, h http.Header) {
	id, ok := FromContext(ctx)
	if !ok {
		return
	}
	h.Set("traceparent", fmt.Sprintf("00-%s-%s-01", normalize(id.TraceID, 32), normalize(id.RequestID, 16)))
	h.Set("x-request-id", id.RequestID)
	h.Set("x-tenant-id", id.TenantID)
}
func ExtractHTTP(ctx context.Context, h http.Header) context.Context {
	id := auth.Identity{TenantID: h.Get("x-tenant-id"), RequestID: h.Get("x-request-id")}
	tp := h.Get("traceparent")
	parts := strings.Split(tp, "-")
	if len(parts) >= 4 {
		id.TraceID = parts[1]
	}
	return WithIdentity(ctx, id)
}
func InjectGRPC(ctx context.Context) context.Context {
	id, ok := FromContext(ctx)
	if !ok {
		return ctx
	}
	return metadata.AppendToOutgoingContext(ctx, "traceparent", fmt.Sprintf("00-%s-%s-01", normalize(id.TraceID, 32), normalize(id.RequestID, 16)), "x-tenant-id", id.TenantID, "x-request-id", id.RequestID)
}
func normalize(s string, n int) string {
	if s == "" {
		return strings.Repeat("0", n)
	}
	if len(s) > n {
		return s[:n]
	}
	return s + strings.Repeat("0", n-len(s))
}
