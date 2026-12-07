package interceptor

import (
	"context"
	"net"
	"testing"
	"time"

	"github.com/zeromicro/go-zero-microservice-governance-platform/internal/auth"
	"google.golang.org/grpc"
	"google.golang.org/grpc/credentials/insecure"
	"google.golang.org/grpc/test/bufconn"
	"google.golang.org/protobuf/types/known/emptypb"
)

func TestRealGRPCIdentityPropagation(t *testing.T) {
	manager, _ := auth.NewManager("0123456789abcdef", time.Minute, time.Hour)
	lis := bufconn.Listen(1024 * 1024)
	server := grpc.NewServer(grpc.UnaryInterceptor(UnaryServer(manager)))
	server.RegisterService(&grpc.ServiceDesc{
		ServiceName: "governance.Business",
		HandlerType: (*interface{})(nil),
		Methods: []grpc.MethodDesc{{
			MethodName: "Check",
			Handler: func(srv interface{}, ctx context.Context, dec func(interface{}) error, inter grpc.UnaryServerInterceptor) (interface{}, error) {
				in := new(emptypb.Empty)
				if err := dec(in); err != nil {
					return nil, err
				}
				handler := func(ctx context.Context, req interface{}) (interface{}, error) {
					id, ok := auth.IdentityFromContext(ctx)
					if !ok || id.TenantID != "tenant-a" || id.UserID != "user-a" {
						t.Fatalf("identity=%+v ok=%v", id, ok)
					}
					return &emptypb.Empty{}, nil
				}
				if inter == nil {
					return handler(ctx, in)
				}
				return inter(ctx, in, &grpc.UnaryServerInfo{FullMethod: "/governance.Business/Check"}, handler)
			},
		}},
	}, nil)
	go server.Serve(lis)
	defer server.Stop()
	ctx, cancel := context.WithTimeout(context.Background(), time.Second)
	defer cancel()
	conn, err := grpc.DialContext(ctx, "buf", grpc.WithContextDialer(func(context.Context, string) (net.Conn, error) { return lis.Dial() }), grpc.WithTransportCredentials(insecure.NewCredentials()))
	if err != nil {
		t.Fatal(err)
	}
	defer conn.Close()
	ctx = ClientIdentity(ctx, auth.Identity{UserID: "user-a", TenantID: "tenant-a", TraceID: "trace-a"})
	if err := conn.Invoke(ctx, "/governance.Business/Check", &emptypb.Empty{}, new(emptypb.Empty)); err != nil {
		t.Fatal(err)
	}
}
