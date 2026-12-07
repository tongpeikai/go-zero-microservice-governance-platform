package scheduler

import (
	"context"
	"errors"
	"sync"
	"sync/atomic"
	"time"
)

type Status string

const (
	Pending    Status = "PENDING"
	Running    Status = "RUNNING"
	Success    Status = "SUCCESS"
	Failed     Status = "FAILED"
	Retry      Status = "RETRY"
	DeadLetter Status = "DEAD_LETTER"
)

type Task struct {
	ID          string
	Priority    int
	Attempts    int
	MaxAttempts int
	Status      Status
	Run         func(context.Context) error
}
type Pool struct {
	queue   chan *Task
	done    chan struct{}
	workers int
	wg      sync.WaitGroup
	closed  atomic.Bool
	mu      sync.Mutex
	tasks   map[string]Task
}

func NewPool(workers, queueSize int) *Pool {
	p := &Pool{queue: make(chan *Task, queueSize), done: make(chan struct{}), workers: workers, tasks: map[string]Task{}}
	for i := 0; i < workers; i++ {
		p.wg.Add(1)
		go p.worker()
	}
	return p
}
func (p *Pool) Submit(t *Task) error {
	if p.closed.Load() {
		return errors.New("pool closed")
	}
	if t.MaxAttempts <= 0 {
		t.MaxAttempts = 3
	}
	t.Status = Pending
	p.mu.Lock()
	if _, ok := p.tasks[t.ID]; ok {
		p.mu.Unlock()
		return errors.New("duplicate task")
	}
	p.tasks[t.ID] = *t
	p.mu.Unlock()
	p.queue <- t
	return nil
}
func (p *Pool) worker() {
	defer p.wg.Done()
	for t := range p.queue {
		p.mu.Lock()
		t.Status = Running
		t.Attempts++
		p.tasks[t.ID] = *t
		p.mu.Unlock()
		ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
		err := t.Run(ctx)
		cancel()
		p.mu.Lock()
		if err == nil {
			t.Status = Success
		} else if t.Attempts >= t.MaxAttempts {
			t.Status = DeadLetter
		} else {
			t.Status = Retry
		}
		p.tasks[t.ID] = *t
		p.mu.Unlock()
		if err != nil && t.Attempts < t.MaxAttempts {
			time.AfterFunc(time.Duration(1<<min(t.Attempts, 10))*time.Millisecond, func() {
				if p.closed.Load() {
					return
				}
				defer func() { _ = recover() }()
				select {
				case p.queue <- t:
				case <-p.done:
				}
			})
		}
	}
}
func (p *Pool) Snapshot(id string) (Task, bool) {
	p.mu.Lock()
	defer p.mu.Unlock()
	t, ok := p.tasks[id]
	return t, ok
}
func (p *Pool) Close() {
	if p.closed.Swap(true) {
		return
	}
	close(p.done)
	close(p.queue)
	p.wg.Wait()
}
func min(a, b int) int {
	if a < b {
		return a
	}
	return b
}
