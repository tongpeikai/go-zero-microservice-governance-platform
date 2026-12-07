package scheduler

import (
	"context"
	"errors"
	"testing"
	"time"
)

func TestRetryAndDeadLetter(t *testing.T) {
	p := NewPool(1, 4)
	defer p.Close()
	if err := p.Submit(&Task{ID: "x", MaxAttempts: 2, Run: func(context.Context) error { return errors.New("boom") }}); err != nil {
		t.Fatal(err)
	}
	deadline := time.Now().Add(2 * time.Second)
	for time.Now().Before(deadline) {
		if s, ok := p.Snapshot("x"); ok && s.Status == DeadLetter {
			return
		}
		time.Sleep(10 * time.Millisecond)
	}
	t.Fatal("task did not reach dead letter")
}
