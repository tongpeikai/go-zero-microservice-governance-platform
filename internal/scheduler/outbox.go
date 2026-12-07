package scheduler

import (
	"context"
	"database/sql"
	"errors"
	"time"
)

type OutboxEvent struct {
	ID, AggregateID, Topic, Payload string
	Attempts                        int
	AvailableAt                     time.Time
}
type OutboxRepository struct{ DB *sql.DB }

var ErrOutboxLease = errors.New("outbox event is not owned by worker")

func (o OutboxRepository) EnqueueTx(ctx context.Context, tx *sql.Tx, e OutboxEvent) error {
	if tx == nil {
		return errors.New("nil transaction")
	}
	_, err := tx.ExecContext(ctx, `INSERT INTO outbox_events(id,aggregate_id,topic,payload,attempts,available_at,status) VALUES($1,$2,$3,$4,$5,$6,'PENDING')`, e.ID, e.AggregateID, e.Topic, e.Payload, e.Attempts, e.AvailableAt)
	return err
}
func (o OutboxRepository) Claim(ctx context.Context, worker string, limit int) ([]OutboxEvent, error) {
	if o.DB == nil {
		return nil, errors.New("nil database")
	}
	tx, err := o.DB.BeginTx(ctx, nil)
	if err != nil {
		return nil, err
	}
	rows, err := tx.QueryContext(ctx, `SELECT id,aggregate_id,topic,payload,attempts,available_at FROM outbox_events WHERE status='PENDING' AND available_at<=now() ORDER BY created_at,id FOR UPDATE SKIP LOCKED LIMIT $1`, limit)
	if err != nil {
		_ = tx.Rollback()
		return nil, err
	}
	defer rows.Close()
	out := []OutboxEvent{}
	for rows.Next() {
		var e OutboxEvent
		if err = rows.Scan(&e.ID, &e.AggregateID, &e.Topic, &e.Payload, &e.Attempts, &e.AvailableAt); err != nil {
			_ = tx.Rollback()
			return nil, err
		}
		out = append(out, e)
	}
	if err = rows.Err(); err != nil {
		_ = tx.Rollback()
		return nil, err
	}
	for _, e := range out {
		if _, err = tx.ExecContext(ctx, `UPDATE outbox_events SET status='PUBLISHING',worker_id=$1,attempts=attempts+1 WHERE id=$2`, worker, e.ID); err != nil {
			_ = tx.Rollback()
			return nil, err
		}
	}
	return out, tx.Commit()
}

// MarkPublished atomically acknowledges an event claimed by worker.
func (o OutboxRepository) MarkPublished(ctx context.Context, id, worker string) error {
	if o.DB == nil {
		return errors.New("nil database")
	}
	res, err := o.DB.ExecContext(ctx, `UPDATE outbox_events SET status='PUBLISHED',published_at=now(),worker_id=NULL WHERE id=$1 AND worker_id=$2 AND status='PUBLISHING'`, id, worker)
	if err != nil {
		return err
	}
	if n, _ := res.RowsAffected(); n == 0 {
		return ErrOutboxLease
	}
	return nil
}

// Retry returns a claimed event to PENDING with backoff. It is at-least-once
// delivery: callers must make consumers idempotent by event ID.
func (o OutboxRepository) Retry(ctx context.Context, id, worker string, availableAt time.Time) error {
	if o.DB == nil {
		return errors.New("nil database")
	}
	res, err := o.DB.ExecContext(ctx, `UPDATE outbox_events SET status='PENDING',available_at=$1,worker_id=NULL WHERE id=$2 AND worker_id=$3 AND status='PUBLISHING'`, availableAt, id, worker)
	if err != nil {
		return err
	}
	if n, _ := res.RowsAffected(); n == 0 {
		return ErrOutboxLease
	}
	return nil
}

// RecoverExpired makes abandoned publishing leases eligible again. The schema
// uses created_at as a conservative lease clock because no separate lease_until
// column existed in the first three rounds.
func (o OutboxRepository) RecoverExpired(ctx context.Context, before time.Time) (int64, error) {
	if o.DB == nil {
		return 0, errors.New("nil database")
	}
	res, err := o.DB.ExecContext(ctx, `UPDATE outbox_events SET status='PENDING',worker_id=NULL,available_at=now() WHERE status='PUBLISHING' AND created_at<$1`, before)
	if err != nil {
		return 0, err
	}
	return res.RowsAffected()
}
