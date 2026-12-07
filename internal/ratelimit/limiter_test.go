package ratelimit

import (
	"sync"
	"testing"
	"time"
)

func TestTokenBucketConcurrentLimit(t *testing.T) {
	l := NewTokenBucket(10, time.Second)
	var wg sync.WaitGroup
	var mu sync.Mutex
	allowed := 0
	for i := 0; i < 100; i++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			if l.Allow() {
				mu.Lock()
				allowed++
				mu.Unlock()
			}
		}()
	}
	wg.Wait()
	if allowed != 10 {
		t.Fatalf("allowed=%d", allowed)
	}
}
func TestSlidingWindow(t *testing.T) {
	l := NewSlidingWindow(2, time.Second)
	if !l.Allow() || !l.Allow() || l.Allow() {
		t.Fatal("window limit broken")
	}
}
