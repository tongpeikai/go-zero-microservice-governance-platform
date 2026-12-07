package scheduler

import (
	"context"
	"database/sql"
	"errors"
	"time"
)

// PersistentRepository describes the durable scheduler contract. Implementations
// must keep claim/update operations short and transactional.
type PersistentRepository interface {
	Create(ctx context.Context, task TaskRecord) error
	Claim(ctx context.Context, workerID string, lease time.Duration) (*TaskRecord, error)
	Heartbeat(ctx context.Context, taskID, workerID string, lease time.Duration) error
	Complete(ctx context.Context, taskID, workerID string) error
	Fail(ctx context.Context, taskID, workerID string, retryAt time.Time, terminal bool, reason string) error
	Cancel(ctx context.Context, taskID string) error
	RecoverExpired(ctx context.Context, now time.Time) (int64, error)
}

type TaskRecord struct {
	ID, TenantID, Type, Payload, WorkerID, LastError string
	Status                                           Status
	Attempts, MaxAttempts                            int
	Priority                                         int
	LeaseUntil, RunAt                                time.Time
}

// SQLRepository targets PostgreSQL. It is deliberately injected with *sql.DB so
// callers choose the driver/pool and tests can use any compatible database.
type SQLRepository struct{ DB *sql.DB }

func (r SQLRepository) Create(ctx context.Context, t TaskRecord) error {
	if r.DB == nil {
		return errors.New("nil database")
	}
	_, err := r.DB.ExecContext(ctx, `INSERT INTO tasks
	(id,tenant_id,type,payload,status,attempts,max_attempts,priority,run_at)
	VALUES($1,$2,$3,$4,$5,$6,$7,$8,$9)`, t.ID, t.TenantID, t.Type, t.Payload, t.Status, t.Attempts, t.MaxAttempts, t.Priority, t.RunAt)
	return err
}

func (r SQLRepository) Claim(ctx context.Context, workerID string, lease time.Duration) (*TaskRecord, error) {
	if r.DB == nil {
		return nil, errors.New("nil database")
	}
	tx, err := r.DB.BeginTx(ctx, nil)
	if err != nil {
		return nil, err
	}
	defer func() {
		if err != nil {
			_ = tx.Rollback()
		}
	}()
	row := tx.QueryRowContext(ctx, `SELECT id,tenant_id,type,payload,status,attempts,max_attempts,priority,run_at
	FROM tasks WHERE status IN ('PENDING','RETRY') AND run_at<=now()
	ORDER BY priority DESC,run_at,id FOR UPDATE SKIP LOCKED LIMIT 1`)
	var t TaskRecord
	if err = row.Scan(&t.ID, &t.TenantID, &t.Type, &t.Payload, &t.Status, &t.Attempts, &t.MaxAttempts, &t.Priority, &t.RunAt); err != nil {
		return nil, err
	}
	t.WorkerID = workerID
	t.LeaseUntil = time.Now().Add(lease)
	t.Status = Running
	t.Attempts++
	if _, err = tx.ExecContext(ctx, `UPDATE tasks SET status='RUNNING',worker_id=$1,lease_until=$2,attempts=$3,updated_at=now() WHERE id=$4`, workerID, t.LeaseUntil, t.Attempts, t.ID); err != nil {
		return nil, err
	}
	err = tx.Commit()
	return &t, err
}

func (r SQLRepository) Heartbeat(ctx context.Context, id, worker string, lease time.Duration) error {
	_, err := r.DB.ExecContext(ctx, `UPDATE tasks SET lease_until=$1,updated_at=now() WHERE id=$2 AND worker_id=$3 AND status='RUNNING'`, time.Now().Add(lease), id, worker)
	return err
}
func (r SQLRepository) Complete(ctx context.Context, id, worker string) error {
	_, err := r.DB.ExecContext(ctx, `UPDATE tasks SET status='SUCCESS',lease_until=NULL,updated_at=now() WHERE id=$1 AND worker_id=$2 AND status='RUNNING'`, id, worker)
	return err
}
func (r SQLRepository) Fail(ctx context.Context, id, worker string, retryAt time.Time, terminal bool, reason string) error {
	status := Retry
	if terminal {
		status = DeadLetter
	}
	_, err := r.DB.ExecContext(ctx, `UPDATE tasks SET status=$1,run_at=$2,last_error=$3,lease_until=NULL,updated_at=now() WHERE id=$4 AND worker_id=$5 AND status='RUNNING'`, status, retryAt, reason, id, worker)
	return err
}
func (r SQLRepository) Cancel(ctx context.Context, id string) error {
	_, err := r.DB.ExecContext(ctx, `UPDATE tasks SET status='CANCELLED',updated_at=now() WHERE id=$1 AND status IN ('PENDING','RETRY','RUNNING')`, id)
	return err
}
func (r SQLRepository) RecoverExpired(ctx context.Context, now time.Time) (int64, error) {
	res, err := r.DB.ExecContext(ctx, `UPDATE tasks SET status='RETRY',worker_id=NULL,lease_until=NULL,run_at=$1,updated_at=now() WHERE status='RUNNING' AND lease_until<$1`, now)
	if err != nil {
		return 0, err
	}
	return res.RowsAffected()
}
