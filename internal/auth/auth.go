package auth

import (
	"context"
	"crypto/sha256"
	"crypto/subtle"
	"encoding/hex"
	"errors"
	"strings"
	"time"

	"github.com/golang-jwt/jwt/v4"
	"github.com/google/uuid"
)

var (
	ErrInvalidToken     = errors.New("invalid token")
	ErrTenantRequired   = errors.New("tenant identity required")
	ErrPermissionDenied = errors.New("permission denied")
)

type Identity struct {
	UserID, TenantID, RequestID, TraceID string
	Roles, Permissions                   []string
}
type claims struct {
	UserID, TenantID, RequestID, TraceID string
	Roles, Permissions                   []string
	jwt.StandardClaims
}
type Manager struct {
	secret          []byte
	ttl, refreshTTL time.Duration
}

func NewManager(secret string, ttl, refreshTTL time.Duration) (*Manager, error) {
	if len(secret) < 16 {
		return nil, errors.New("secret must be at least 16 bytes")
	}
	return &Manager{[]byte(secret), ttl, refreshTTL}, nil
}
func (m *Manager) Issue(id Identity) (access, refresh string, err error) {
	now := time.Now()
	c := claims{id.UserID, id.TenantID, id.RequestID, id.TraceID, id.Roles, id.Permissions, jwt.StandardClaims{Subject: id.UserID, IssuedAt: now.Unix(), ExpiresAt: now.Add(m.ttl).Unix(), Id: uuid.NewString()}}
	t := jwt.NewWithClaims(jwt.SigningMethodHS256, c)
	access, err = t.SignedString(m.secret)
	if err != nil {
		return
	}
	refresh = hashToken(id.UserID + ":" + id.TenantID + ":" + uuid.NewString() + ":" + now.Add(m.refreshTTL).String())
	return
}
func (m *Manager) Parse(token string) (Identity, error) {
	t, err := jwt.ParseWithClaims(token, &claims{}, func(t *jwt.Token) (any, error) {
		if t.Method != jwt.SigningMethodHS256 {
			return nil, ErrInvalidToken
		}
		return m.secret, nil
	})
	if err != nil || !t.Valid {
		return Identity{}, ErrInvalidToken
	}
	c, ok := t.Claims.(*claims)
	if !ok || c.TenantID == "" {
		return Identity{}, ErrTenantRequired
	}
	return Identity{c.UserID, c.TenantID, c.RequestID, c.TraceID, c.Roles, c.Permissions}, nil
}
func (m *Manager) Authorize(id Identity, tenant, permission string) error {
	if id.TenantID == "" || subtle.ConstantTimeCompare([]byte(id.TenantID), []byte(tenant)) != 1 {
		return ErrTenantRequired
	}
	for _, p := range id.Permissions {
		if p == permission || p == "*" {
			return nil
		}
	}
	return ErrPermissionDenied
}
func hashToken(s string) string { h := sha256.Sum256([]byte(s)); return hex.EncodeToString(h[:]) }

type contextKey struct{}

func WithIdentity(ctx context.Context, id Identity) context.Context {
	return context.WithValue(ctx, contextKey{}, id)
}
func IdentityFromContext(ctx context.Context) (Identity, bool) {
	id, ok := ctx.Value(contextKey{}).(Identity)
	return id, ok
}
func Bearer(header string) string {
	const p = "Bearer "
	if strings.HasPrefix(header, p) {
		return strings.TrimSpace(strings.TrimPrefix(header, p))
	}
	return ""
}
