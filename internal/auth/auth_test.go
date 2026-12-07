package auth

import (
	"testing"
	"time"
)

func TestIssueParseAndTenantIsolation(t *testing.T) {
	m, _ := NewManager("0123456789abcdef", time.Minute, time.Hour)
	a, refresh, err := m.Issue(Identity{UserID: "u1", TenantID: "t1", Permissions: []string{"task.read"}})
	if err != nil || refresh == "" {
		t.Fatal(err)
	}
	id, err := m.Parse(a)
	if err != nil || id.UserID != "u1" {
		t.Fatal(err)
	}
	if err := m.Authorize(id, "t2", "task.read"); err == nil {
		t.Fatal("cross-tenant access accepted")
	}
	if err := m.Authorize(id, "t1", "task.write"); err == nil {
		t.Fatal("unauthorized permission accepted")
	}
}
