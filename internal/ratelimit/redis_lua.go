package ratelimit

import (
	"context"
	"errors"
	"time"
)

const SlidingWindowLua = `local now=tonumber(ARGV[1]); local window=tonumber(ARGV[2]); local limit=tonumber(ARGV[3]); redis.call('ZREMRANGEBYSCORE',KEYS[1],0,now-window); local count=redis.call('ZCARD',KEYS[1]); if count>=limit then return 0 end; redis.call('ZADD',KEYS[1],now,ARGV[4]); redis.call('PEXPIRE',KEYS[1],window); return 1`

type RedisEvaler interface {
	Eval(ctx context.Context, script string, keys []string, args ...any) (int64, error)
}
type DistributedLimiter struct {
	Evaler    RedisEvaler
	KeyPrefix string
	Limit     int
	Window    time.Duration
	Fallback  *SlidingWindow
}

func (l DistributedLimiter) Allow(ctx context.Context, key string) bool {
	allowFallback := func() bool {
		return l.Fallback != nil && l.Fallback.Allow()
	}
	if l.Evaler == nil {
		return allowFallback()
	}
	v, err := l.Evaler.Eval(ctx, SlidingWindowLua, []string{l.KeyPrefix + key}, time.Now().UnixMilli(), l.Window.Milliseconds(), l.Limit, key)
	if err != nil {
		return allowFallback()
	}
	return v == 1
}

var ErrRedisUnavailable = errors.New("redis unavailable; fallback required")
