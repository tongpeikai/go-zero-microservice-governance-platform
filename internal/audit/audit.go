package audit

import (
	"encoding/json"
	"strings"
	"sync"
	"time"
)

type Event struct {
	At       time.Time         `json:"at"`
	Actor    string            `json:"actor,omitempty"`
	Tenant   string            `json:"tenant,omitempty"`
	Action   string            `json:"action,omitempty"`
	Resource string            `json:"resource,omitempty"`
	TraceID  string            `json:"trace_id,omitempty"`
	Outcome  string            `json:"outcome,omitempty"`
	Metadata map[string]string `json:"metadata,omitempty"`
}
type Sink struct {
	mu     sync.RWMutex
	events []Event
}

func (s *Sink) Append(e Event) {
	s.mu.Lock()
	defer s.mu.Unlock()
	if e.At.IsZero() {
		e.At = time.Now().UTC()
	}
	e.Metadata = Redact(e.Metadata)
	s.events = append(s.events, e)
}
func (s *Sink) Query(tenant string) []Event {
	s.mu.RLock()
	defer s.mu.RUnlock()
	out := []Event{}
	for _, e := range s.events {
		if tenant == "" || e.Tenant == tenant {
			out = append(out, e)
		}
	}
	return out
}
func (e Event) JSON() []byte { b, _ := json.Marshal(e); return b }
func Redact(in map[string]string) map[string]string {
	out := map[string]string{}
	for k, v := range in {
		lk := strings.ToLower(k)
		if strings.Contains(lk, "token") || strings.Contains(lk, "secret") || strings.Contains(lk, "password") {
			out[k] = "[REDACTED]"
		} else {
			out[k] = v
		}
	}
	return out
}
