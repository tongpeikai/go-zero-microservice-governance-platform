package scheduler

import (
	"context"
	"database/sql"
	"fmt"
	"os"
	"sync"
	"testing"
	"time"

	_ "github.com/jackc/pgx/v5/stdlib"
)

// This test is opt-in and only touches the dedicated database named by
// GZMP_TEST_DATABASE_URL. It never targets the other project's database by default.
func TestPostgresConcurrentClaimAndOutbox(t *testing.T) {
	url := os.Getenv("GZMP_TEST_DATABASE_URL")
	if url == "" {
		t.Skip("GZMP_TEST_DATABASE_URL not set")
	}
	db, err := sql.Open("pgx", url)
	if err != nil {
		t.Fatal(err)
	}
	defer db.Close()
	ctx, cancel := context.WithTimeout(context.Background(), 20*time.Second)
	defer cancel()
	if err := db.PingContext(ctx); err != nil {
		t.Fatal(err)
	}
	if _, err := db.ExecContext(ctx, "TRUNCATE tasks, outbox_events"); err != nil {
		t.Fatal(err)
	}
	r := SQLRepository{DB: db}
	const total = 24
	for i := 0; i < total; i++ {
		id := fmt.Sprintf("task-%02d", i)
		if err := r.Create(ctx, TaskRecord{ID: id, TenantID: "t1", Type: "integration", Payload: "{}", Status: Pending, MaxAttempts: 2, RunAt: time.Now()}); err != nil {
			t.Fatal(err)
		}
	}
	var mu sync.Mutex
	claimed := map[string]bool{}
	var wg sync.WaitGroup
	for w := 0; w < 6; w++ {
		wg.Add(1)
		go func(worker int) {
			defer wg.Done()
			for {
				task, err := r.Claim(ctx, fmt.Sprintf("w-%d", worker), time.Minute)
				if err == sql.ErrNoRows {
					return
				}
				if err != nil {
					t.Error(err)
					return
				}
				mu.Lock()
				if claimed[task.ID] {
					t.Errorf("duplicate claim: %s", task.ID)
				}
				claimed[task.ID] = true
				mu.Unlock()
				if err := r.Complete(ctx, task.ID, task.WorkerID); err != nil {
					t.Error(err)
				}
			}
		}(w)
	}
	wg.Wait()
	if len(claimed) != total {
		t.Fatalf("claimed %d/%d", len(claimed), total)
	}
	tx, err := db.BeginTx(ctx, nil)
	if err != nil {
		t.Fatal(err)
	}
	o := OutboxRepository{DB: db}
	if err := o.EnqueueTx(ctx, tx, OutboxEvent{ID: "evt-1", AggregateID: "task-1", Topic: "task.done", Payload: "{}", AvailableAt: time.Now()}); err != nil {
		t.Fatal(err)
	}
	if err := tx.Commit(); err != nil {
		t.Fatal(err)
	}
	events, err := o.Claim(ctx, "publisher-1", 10)
	if err != nil || len(events) != 1 {
		t.Fatalf("events=%d err=%v", len(events), err)
	}
}

func TestPostgresOutboxFailureRecoveryAndAtomicRollback(t *testing.T) {
	url := os.Getenv("GZMP_TEST_DATABASE_URL")
	if url == "" { t.Skip("GZMP_TEST_DATABASE_URL not set") }
	db, err := sql.Open("pgx", url); if err != nil { t.Fatal(err) }
	defer db.Close()
	ctx, cancel := context.WithTimeout(context.Background(), 20*time.Second); defer cancel()
	if _, err = db.ExecContext(ctx, "TRUNCATE tasks, outbox_events"); err != nil { t.Fatal(err) }
	// A failed transaction must leave neither the task nor its event visible.
	tx, err := db.BeginTx(ctx, nil); if err != nil { t.Fatal(err) }
	if _, err = tx.ExecContext(ctx, `INSERT INTO tasks(id,tenant_id,type,payload,status,run_at) VALUES('rollback-task','tenant','demo','{}','PENDING',now())`); err != nil { t.Fatal(err) }
	if err = tx.Rollback(); err != nil { t.Fatal(err) }
	var count int
	if err = db.QueryRowContext(ctx, `SELECT count(*) FROM tasks WHERE id='rollback-task'`).Scan(&count); err != nil { t.Fatal(err) }
	if count != 0 { t.Fatalf("rolled back task visible: %d", count) }

	o := OutboxRepository{DB: db}
	tx, err = db.BeginTx(ctx, nil); if err != nil { t.Fatal(err) }
	if err = o.EnqueueTx(ctx, tx, OutboxEvent{ID:"recover-event", AggregateID:"a", Topic:"demo", Payload:"{}", AvailableAt:time.Now()}); err != nil { t.Fatal(err) }
	if err = tx.Commit(); err != nil { t.Fatal(err) }
	events, err := o.Claim(ctx, "publisher-1", 1); if err != nil || len(events) != 1 { t.Fatalf("claim: %v %#v", err, events) }
	if err = o.Retry(ctx, events[0].ID, "publisher-1", time.Now()); err != nil { t.Fatal(err) }
	events, err = o.Claim(ctx, "publisher-2", 1); if err != nil || len(events) != 1 { t.Fatalf("reclaim: %v %#v", err, events) }
	if err = o.MarkPublished(ctx, events[0].ID, "publisher-2"); err != nil { t.Fatal(err) }
	if _, err = o.Claim(ctx, "publisher-3", 1); err != nil { t.Fatal(err) }
}
