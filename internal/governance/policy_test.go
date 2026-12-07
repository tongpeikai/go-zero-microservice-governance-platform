package governance

import (
	"sync"
	"testing"
	"time"
)

func TestConcurrentPolicyUpdates(t *testing.T) {
	s := NewMemoryStore()
	var wg sync.WaitGroup
	for i := 0; i < 50; i++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			_, err := s.Update("gateway", func(p Policy) Policy { p.Timeout = time.Second; p.Enabled = true; return p })
			if err != nil {
				t.Error(err)
			}
		}()
	}
	wg.Wait()
	p, ok := s.Get("gateway")
	if !ok || p.Version != 50 {
		t.Fatalf("policy=%+v ok=%v", p, ok)
	}
}
