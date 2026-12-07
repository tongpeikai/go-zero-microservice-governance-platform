package governance

import (
	"errors"
	"sync"
	"time"
)

type Policy struct {
	Version          uint64
	Service          string
	Timeout          time.Duration
	Rate             int
	BreakerThreshold int
	Enabled          bool
}
type Store interface {
	Get(service string) (Policy, bool)
	Update(service string, mutate func(Policy) Policy) (Policy, error)
	Rollback(service string, version uint64) error
	History(service string) []Policy
}
type MemoryStore struct {
	mu      sync.RWMutex
	current map[string]Policy
	history map[string][]Policy
}

func NewMemoryStore() *MemoryStore {
	return &MemoryStore{current: map[string]Policy{}, history: map[string][]Policy{}}
}
func (s *MemoryStore) Get(k string) (Policy, bool) {
	s.mu.RLock()
	defer s.mu.RUnlock()
	p, ok := s.current[k]
	return p, ok
}
func (s *MemoryStore) Update(k string, mut func(Policy) Policy) (Policy, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	p := s.current[k]
	p.Service = k
	p.Version++
	p = mut(p)
	if p.Timeout <= 0 {
		return Policy{}, errors.New("timeout must be positive")
	}
	s.current[k] = p
	s.history[k] = append(s.history[k], p)
	return p, nil
}
func (s *MemoryStore) Rollback(k string, v uint64) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	for _, p := range s.history[k] {
		if p.Version == v {
			s.current[k] = p
			s.history[k] = append(s.history[k], p)
			return nil
		}
	}
	return errors.New("policy version not found")
}
func (s *MemoryStore) History(k string) []Policy {
	s.mu.RLock()
	defer s.mu.RUnlock()
	return append([]Policy(nil), s.history[k]...)
}
