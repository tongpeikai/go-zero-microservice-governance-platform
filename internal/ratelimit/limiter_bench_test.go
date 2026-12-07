package ratelimit

import (
	"testing"
	"time"
)

func BenchmarkTokenBucket(b *testing.B) {
	l := NewTokenBucket(1000000, time.Second)
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		l.Allow()
	}
}
func BenchmarkSlidingWindow(b *testing.B) {
	l := NewSlidingWindow(1000000, time.Second)
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		l.Allow()
	}
}
