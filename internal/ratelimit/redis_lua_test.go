package ratelimit

import (
	"context"
	"errors"
	"testing"
	"time"
)

type fakeEvaler struct {
	value int64
	err   error
}

func (f fakeEvaler) Eval(context.Context, string, []string, ...any) (int64, error) {
	return f.value, f.err
}

func TestDistributedLimiterFallsBackOnRedisError(t *testing.T) {
	fallback := NewSlidingWindow(1, time.Minute)
	l := DistributedLimiter{Evaler: fakeEvaler{err: errors.New("timeout")}, Fallback: fallback, Window: time.Minute, Limit: 1}
	if !l.Allow(context.Background(), "tenant:user:api") || l.Allow(context.Background(), "tenant:user:api") {
		t.Fatal("redis failure did not use local limiter")
	}
}

func TestDistributedLimiterUsesLuaResult(t *testing.T) {
	l := DistributedLimiter{Evaler: fakeEvaler{value: 1}, KeyPrefix: "gzmp:", Window: time.Second, Limit: 1}
	if !l.Allow(context.Background(), "k") {
		t.Fatal("expected Lua allow")
	}
}
