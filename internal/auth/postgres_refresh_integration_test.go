package auth

import (
	"context"
	"database/sql"
	_ "github.com/jackc/pgx/v5/stdlib"
	"os"
	"testing"
	"time"
)

func TestPostgresRefreshRotation(t *testing.T) {
	url := os.Getenv("GZMP_TEST_DATABASE_URL")
	if url == "" {
		t.Skip("GZMP_TEST_DATABASE_URL not set")
	}
	db, err := sql.Open("pgx", url)
	if err != nil {
		t.Fatal(err)
	}
	defer db.Close()
	ctx := context.Background()
	if _, err = db.ExecContext(ctx, "TRUNCATE refresh_tokens"); err != nil {
		t.Fatal(err)
	}
	s := RefreshService{Store: SQLRefreshStore{DB: db}, TTL: time.Hour}
	raw, err := s.Issue(ctx, "user-1", "tenant-1")
	if err != nil {
		t.Fatal(err)
	}
	if _, err = s.Rotate(ctx, raw, "user-1", "tenant-1"); err != nil {
		t.Fatal(err)
	}
	if _, err = s.Rotate(ctx, raw, "user-1", "tenant-1"); err != ErrRefreshReplay {
		t.Fatalf("replay=%v", err)
	}
	var n int
	if err = db.QueryRowContext(ctx, "SELECT count(*) FROM refresh_tokens WHERE revoked_at IS NULL").Scan(&n); err != nil || n != 1 {
		t.Fatalf("active=%d err=%v", n, err)
	}
}
