package auth

import (
	"context"
	"crypto/rand"
	"crypto/sha256"
	"database/sql"
	"encoding/base64"
	"errors"
	"sync"
	"time"
)

var ErrRefreshReplay = errors.New("refresh token already used or revoked")

type RefreshSession struct {
	ID, UserID, TenantID, Hash string
	ExpiresAt                  time.Time
	Revoked                    bool
}
type RefreshStore interface {
	Put(context.Context, RefreshSession) error
	Rotate(context.Context, string, RefreshSession) error
	Revoke(context.Context, string) error
}

type MemoryRefreshStore struct {
	mu       sync.Mutex
	sessions map[string]RefreshSession
}

func NewMemoryRefreshStore() *MemoryRefreshStore {
	return &MemoryRefreshStore{sessions: map[string]RefreshSession{}}
}
func (s *MemoryRefreshStore) Put(_ context.Context, v RefreshSession) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.sessions[v.Hash] = v
	return nil
}
func (s *MemoryRefreshStore) Rotate(_ context.Context, old string, v RefreshSession) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	cur, ok := s.sessions[old]
	if !ok || cur.Revoked || time.Now().After(cur.ExpiresAt) {
		return ErrRefreshReplay
	}
	cur.Revoked = true
	s.sessions[old] = cur
	s.sessions[v.Hash] = v
	return nil
}
func (s *MemoryRefreshStore) Revoke(_ context.Context, hash string) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	v, ok := s.sessions[hash]
	if !ok {
		return ErrRefreshReplay
	}
	v.Revoked = true
	s.sessions[hash] = v
	return nil
}

type SQLRefreshStore struct{ DB *sql.DB }

func (s SQLRefreshStore) Put(ctx context.Context, v RefreshSession) error {
	_, err := s.DB.ExecContext(ctx, `INSERT INTO refresh_tokens(id,user_id,tenant_id,token_hash,expires_at) VALUES($1,$2,$3,$4,$5)`, v.ID, v.UserID, v.TenantID, v.Hash, v.ExpiresAt)
	return err
}
func (s SQLRefreshStore) Rotate(ctx context.Context, old string, v RefreshSession) error {
	tx, err := s.DB.BeginTx(ctx, nil)
	if err != nil {
		return err
	}
	res, err := tx.ExecContext(ctx, `UPDATE refresh_tokens SET revoked_at=now() WHERE token_hash=$1 AND revoked_at IS NULL AND expires_at>now()`, old)
	if err != nil {
		_ = tx.Rollback()
		return err
	}
	n, _ := res.RowsAffected()
	if n != 1 {
		_ = tx.Rollback()
		return ErrRefreshReplay
	}
	if _, err = tx.ExecContext(ctx, `INSERT INTO refresh_tokens(id,user_id,tenant_id,token_hash,expires_at) VALUES($1,$2,$3,$4,$5)`, v.ID, v.UserID, v.TenantID, v.Hash, v.ExpiresAt); err != nil {
		_ = tx.Rollback()
		return err
	}
	return tx.Commit()
}
func (s SQLRefreshStore) Revoke(ctx context.Context, hash string) error {
	_, err := s.DB.ExecContext(ctx, `UPDATE refresh_tokens SET revoked_at=now() WHERE token_hash=$1 AND revoked_at IS NULL`, hash)
	return err
}

type RefreshService struct {
	Store RefreshStore
	TTL   time.Duration
}

func (s RefreshService) Issue(ctx context.Context, user, tenant string) (string, error) {
	raw, err := randomToken()
	if err != nil {
		return "", err
	}
	now := time.Now()
	v := RefreshSession{ID: raw[:16], UserID: user, TenantID: tenant, Hash: hashRefresh(raw), ExpiresAt: now.Add(s.TTL)}
	if err = s.Store.Put(ctx, v); err != nil {
		return "", err
	}
	return raw, nil
}
func (s RefreshService) Rotate(ctx context.Context, raw, user, tenant string) (string, error) {
	next, err := randomToken()
	if err != nil {
		return "", err
	}
	v := RefreshSession{ID: next[:16], UserID: user, TenantID: tenant, Hash: hashRefresh(next), ExpiresAt: time.Now().Add(s.TTL)}
	if err = s.Store.Rotate(ctx, hashRefresh(raw), v); err != nil {
		return "", err
	}
	return next, nil
}
func (s RefreshService) Revoke(ctx context.Context, raw string) error {
	return s.Store.Revoke(ctx, hashRefresh(raw))
}
func randomToken() (string, error) {
	b := make([]byte, 32)
	if _, err := rand.Read(b); err != nil {
		return "", err
	}
	return base64.RawURLEncoding.EncodeToString(b), nil
}
func hashRefresh(raw string) string {
	h := sha256.Sum256([]byte(raw))
	return base64.RawURLEncoding.EncodeToString(h[:])
}
