package interceptor

import (
	"context"
	"errors"
	"github.com/zeromicro/go-zero-microservice-governance-platform/internal/auth"
	"google.golang.org/grpc"
	"google.golang.org/grpc/metadata"
)

var ErrMissingIdentity = errors.New("missing trusted identity metadata")

const identityKey = "x-gzmp-identity"

func ClientIdentity(ctx context.Context, id auth.Identity) context.Context {
	md := metadata.Pairs("x-gzmp-user-id", id.UserID, "x-gzmp-tenant-id", id.TenantID, "x-gzmp-request-id", id.RequestID, "x-gzmp-trace-id", id.TraceID)
	return metadata.NewOutgoingContext(ctx, md)
}
func UnaryServer(manager *auth.Manager) grpc.UnaryServerInterceptor {
	return func(ctx context.Context, req any, info *grpc.UnaryServerInfo, handler grpc.UnaryHandler) (any, error) {
		md, ok := metadata.FromIncomingContext(ctx)
		if !ok {
			return nil, ErrMissingIdentity
		}
		tenant := first(md.Get("x-gzmp-tenant-id"))
		user := first(md.Get("x-gzmp-user-id"))
		if tenant == "" || user == "" {
			return nil, ErrMissingIdentity
		}
		id := auth.Identity{UserID: user, TenantID: tenant, RequestID: first(md.Get("x-gzmp-request-id")), TraceID: first(md.Get("x-gzmp-trace-id"))}
		if manager == nil {
			return nil, ErrMissingIdentity
		}
		return handler(auth.WithIdentity(ctx, id), req)
	}
}
func first(v []string) string {
	if len(v) == 0 {
		return ""
	}
	return v[0]
}
