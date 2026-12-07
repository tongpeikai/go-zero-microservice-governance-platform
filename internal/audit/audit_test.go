package audit

import (
	"testing"
)

func TestRedactionAndTenantQuery(t *testing.T) {
	s := &Sink{}
	s.Append(Event{Tenant: "t1", Metadata: map[string]string{"password": "x", "ok": "y"}})
	e := s.Query("t1")
	if len(e) != 1 || e[0].Metadata["password"] != "[REDACTED]" {
		t.Fatal(e)
	}
	if len(s.Query("t2")) != 0 {
		t.Fatal("tenant leak")
	}
}

func TestHashChainDetectsTampering(t *testing.T) {
	c := &Chain{}
	c.Append(Event{Tenant: "t1", Action: "create"})
	c.Append(Event{Tenant: "t1", Action: "update"})
	if !c.Verify() {
		t.Fatal("valid chain rejected")
	}
	c.events[0].Action = "tampered"
	if c.Verify() {
		t.Fatal("tampering was not detected")
	}
}
