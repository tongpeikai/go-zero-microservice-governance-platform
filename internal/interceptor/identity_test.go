package interceptor

import (
	"context"
	"github.com/zeromicro/go-zero-microservice-governance-platform/internal/auth"
	"google.golang.org/grpc"
	"google.golang.org/grpc/metadata"
	"testing"
	"time"
)

func TestIdentityPropagation(t *testing.T) {
	m, _ := auth.NewManager("0123456789abcdef", time.Minute, time.Hour)
	in := ClientIdentity(context.Background(), auth.Identity{UserID: "u", TenantID: "t", TraceID: "tr"})
	md, _ := metadata.FromOutgoingContext(in)
	ctx := metadata.NewIncomingContext(context.Background(), md)
	i := UnaryServer(m)
	_, err := i(ctx, nil, &grpc.UnaryServerInfo{FullMethod: "/test"}, func(ctx context.Context, _ any) (any, error) {
		id, ok := auth.IdentityFromContext(ctx)
		if !ok || id.TenantID != "t" {
			t.Fatal(id, ok)
		}
		return nil, nil
	})
	if err != nil {
		t.Fatal(err)
	}
}
