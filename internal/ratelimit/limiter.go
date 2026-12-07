package ratelimit

import (
	"sync"
	"time"
)

type TokenBucket struct {
	mu               sync.Mutex
	capacity, tokens float64
	rate             float64
	last             time.Time
}

func NewTokenBucket(capacity int, per time.Duration) *TokenBucket {
	return &TokenBucket{capacity: float64(capacity), tokens: float64(capacity), rate: float64(capacity) / per.Seconds(), last: time.Now()}
}
func (l *TokenBucket) Allow() bool {
	l.mu.Lock()
	defer l.mu.Unlock()
	now := time.Now()
	l.tokens += now.Sub(l.last).Seconds() * l.rate
	if l.tokens > l.capacity {
		l.tokens = l.capacity
	}
	l.last = now
	if l.tokens < 1 {
		return false
	}
	l.tokens--
	return true
}

type SlidingWindow struct {
	mu     sync.Mutex
	limit  int
	window time.Duration
	hits   []time.Time
}

func NewSlidingWindow(limit int, window time.Duration) *SlidingWindow {
	return &SlidingWindow{limit: limit, window: window}
}
func (l *SlidingWindow) Allow() bool {
	l.mu.Lock()
	defer l.mu.Unlock()
	cut := time.Now().Add(-l.window)
	i := 0
	for i < len(l.hits) && l.hits[i].Before(cut) {
		i++
	}
	l.hits = l.hits[i:]
	if len(l.hits) >= l.limit {
		return false
	}
	l.hits = append(l.hits, time.Now())
	return true
}
