package session

import (
	"bytes"
	"context"
	"sync"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// memStore es un doble en memoria de Store: gracias a que Manager depende de
// la interfaz y no de PostgreSQL, su lógica se prueba sin base de datos.
type memStore struct {
	mu     sync.Mutex
	tokens []Token
	seq    int
}

func (m *memStore) Insert(_ context.Context, t Token) error {
	m.seq++
	t.ID = string(rune('a' + m.seq))
	m.tokens = append(m.tokens, t)
	return nil
}

func (m *memStore) RevokeByHash(_ context.Context, hash []byte, at time.Time) error {
	for _, t := range m.tokens {
		if bytes.Equal(t.Hash, hash) {
			m.revoke(t.FamilyID, at)
		}
	}
	return nil
}

func (m *memStore) revoke(family string, at time.Time) {
	for i := range m.tokens {
		if m.tokens[i].FamilyID == family && m.tokens[i].RevokedAt == nil {
			m.tokens[i].RevokedAt = &at
		}
	}
}

func (m *memStore) FamilyActive(_ context.Context, family string, at time.Time) (bool, error) {
	for _, t := range m.tokens {
		if t.FamilyID == family && t.RevokedAt == nil && at.Before(t.FamilyExpiresAt) {
			return true, nil
		}
	}
	return false, nil
}

func (m *memStore) RevokeUser(_ context.Context, userID, except string, at time.Time) (int64, error) {
	n := int64(0)
	for i := range m.tokens {
		if m.tokens[i].UserID == userID && m.tokens[i].FamilyID != except && m.tokens[i].RevokedAt == nil {
			m.tokens[i].RevokedAt = &at
			n++
		}
	}
	return n, nil
}

func (m *memStore) InTx(_ context.Context, fn func(Tx) error) error {
	m.mu.Lock()
	defer m.mu.Unlock()
	return fn(memTx{m})
}

type memTx struct{ m *memStore }

func (x memTx) LockByHash(_ context.Context, hash []byte) (Token, error) {
	for _, t := range x.m.tokens {
		if bytes.Equal(t.Hash, hash) {
			return t, nil
		}
	}
	return Token{}, ErrNotFound
}

func (x memTx) MarkUsed(_ context.Context, id string, at time.Time) error {
	for i := range x.m.tokens {
		if x.m.tokens[i].ID == id {
			x.m.tokens[i].UsedAt = &at
		}
	}
	return nil
}

func (x memTx) Insert(ctx context.Context, t Token) error { return x.m.Insert(ctx, t) }

func (x memTx) RevokeFamily(_ context.Context, family string, at time.Time) error {
	x.m.revoke(family, at)
	return nil
}

type fakeClock struct{ t time.Time }

func (c *fakeClock) now() time.Time { return c.t }

func newTestManager() (*Manager, *fakeClock) {
	clk := &fakeClock{t: time.Date(2026, 12, 1, 9, 0, 0, 0, time.UTC)}
	return NewManager(&memStore{}, Config{RefreshTTL: time.Hour, MaxLifetime: 3 * time.Hour}, clk.now), clk
}

func TestRotateIssuesNewTokenAndInvalidatesOld(t *testing.T) {
	ctx := context.Background()
	m, _ := newTestManager()
	g, err := m.Start(ctx, "u1", "t1")
	require.NoError(t, err)

	g2, err := m.Rotate(ctx, g.Refresh)
	require.NoError(t, err)
	assert.NotEqual(t, g.Refresh, g2.Refresh)
	assert.Equal(t, g.FamilyID, g2.FamilyID)
	assert.Equal(t, "u1", g2.UserID)
	assert.True(t, m.Active(ctx, g.FamilyID), "la sesión sigue activa")
}

func TestReuseRevokesWholeFamily(t *testing.T) {
	ctx := context.Background()
	m, _ := newTestManager()
	g, err := m.Start(ctx, "u1", "t1")
	require.NoError(t, err)
	g2, err := m.Rotate(ctx, g.Refresh)
	require.NoError(t, err)

	_, err = m.Rotate(ctx, g.Refresh)
	assert.ErrorIs(t, err, ErrReused, "reutilizar el token viejo")
	_, err = m.Rotate(ctx, g2.Refresh)
	assert.ErrorIs(t, err, ErrInvalid, "tras la reutilización, el token nuevo también muere")
	assert.False(t, m.Active(ctx, g.FamilyID), "la familia queda revocada")
}

func TestIdleAndAbsoluteExpiry(t *testing.T) {
	ctx := context.Background()
	m, clk := newTestManager()
	g, err := m.Start(ctx, "u1", "t1")
	require.NoError(t, err)
	clk.t = clk.t.Add(61 * time.Minute)
	_, err = m.Rotate(ctx, g.Refresh)
	assert.ErrorIs(t, err, ErrInvalid, "vence por inactividad")

	g, err = m.Start(ctx, "u1", "t1")
	require.NoError(t, err)
	rotations := 0
	for range 5 { // usarlo cada 50 min no evita el tope absoluto de 3 h
		clk.t = clk.t.Add(50 * time.Minute)
		next, err := m.Rotate(ctx, g.Refresh)
		if err != nil {
			assert.ErrorIs(t, err, ErrInvalid)
			break
		}
		rotations++
		g = next
	}
	assert.Equal(t, 3, rotations, "con 3 h de vida máxima solo caben 3 rotaciones de 50 min")
}

func TestLogoutAndGarbage(t *testing.T) {
	ctx := context.Background()
	m, _ := newTestManager()
	g, err := m.Start(ctx, "u1", "t1")
	require.NoError(t, err)
	require.NoError(t, m.Revoke(ctx, g.Refresh))

	_, err = m.Rotate(ctx, g.Refresh)
	assert.ErrorIs(t, err, ErrInvalid, "token revocado")
	for _, junk := range []string{"", "x", "' OR 1=1 --", string(make([]byte, 43))} {
		_, err := m.Rotate(ctx, junk)
		assert.ErrorIs(t, err, ErrInvalid, "%q", junk)
	}
}

func TestRevokeUserKeepsCurrentSession(t *testing.T) {
	ctx := context.Background()
	m, _ := newTestManager()
	cur, _ := m.Start(ctx, "u1", "t1")
	other, _ := m.Start(ctx, "u1", "t1")
	stranger, _ := m.Start(ctx, "u2", "t1")

	n, err := m.RevokeUser(ctx, "u1", cur.FamilyID)
	require.NoError(t, err)
	assert.Equal(t, int64(1), n)
	assert.True(t, m.Active(ctx, cur.FamilyID), "la sesión actual sigue")
	assert.False(t, m.Active(ctx, other.FamilyID), "la otra sesión de u1 se cierra")
	assert.True(t, m.Active(ctx, stranger.FamilyID), "otro usuario no se ve afectado")
}
