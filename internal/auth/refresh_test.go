package auth

import (
	"context"
	"sync"
	"testing"
	"time"
)

func TestRefreshRotationRejectsReplay(t *testing.T) {
	s := RefreshService{Store: NewMemoryRefreshStore(), TTL: time.Hour}
	raw, err := s.Issue(context.Background(), "u", "t")
	if err != nil {
		t.Fatal(err)
	}
	if _, err = s.Rotate(context.Background(), raw, "u", "t"); err != nil {
		t.Fatal(err)
	}
	if _, err = s.Rotate(context.Background(), raw, "u", "t"); err != ErrRefreshReplay {
		t.Fatalf("got %v", err)
	}
}
func TestRefreshConcurrentSingleWinner(t *testing.T) {
	s := RefreshService{Store: NewMemoryRefreshStore(), TTL: time.Hour}
	raw, _ := s.Issue(context.Background(), "u", "t")
	var wg sync.WaitGroup
	var mu sync.Mutex
	wins := 0
	for i := 0; i < 20; i++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			if _, err := s.Rotate(context.Background(), raw, "u", "t"); err == nil {
				mu.Lock()
				wins++
				mu.Unlock()
			}
		}()
	}
	wg.Wait()
	if wins != 1 {
		t.Fatalf("wins=%d", wins)
	}
}
