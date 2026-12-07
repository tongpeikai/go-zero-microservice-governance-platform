package audit

import (
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"sync"
)

type Chain struct {
	mu     sync.Mutex
	prev   string
	events []Event
	hashes []string
}

func (c *Chain) Append(e Event) string {
	c.mu.Lock()
	defer c.mu.Unlock()
	b, _ := json.Marshal(e)
	h := sha256.Sum256(append([]byte(c.prev), b...))
	v := hex.EncodeToString(h[:])
	c.prev = v
	c.events = append(c.events, e)
	c.hashes = append(c.hashes, v)
	return v
}
func (c *Chain) Verify() bool {
	c.mu.Lock()
	defer c.mu.Unlock()
	prev := ""
	for i, e := range c.events {
		b, _ := json.Marshal(e)
		h := sha256.Sum256(append([]byte(prev), b...))
		v := hex.EncodeToString(h[:])
		if v != c.hashes[i] {
			return false
		}
		prev = v
	}
	return true
}
