package tracing

import (
	"context"
	"github.com/zeromicro/go-zero-microservice-governance-platform/internal/auth"
	"net/http"
	"testing"
)

func TestHTTPTracePropagation(t *testing.T) {
	ctx := WithIdentity(context.Background(), auth.Identity{TenantID: "t1", TraceID: "abc", RequestID: "req"})
	h := http.Header{}
	InjectHTTP(ctx, h)
	got := ExtractHTTP(context.Background(), h)
	id, ok := FromContext(got)
	if !ok || id.TenantID != "t1" || id.RequestID != "req" || id.TraceID == "" {
		t.Fatalf("%+v %v", id, ok)
	}
}
