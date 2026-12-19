package session

import (
	"bytes"
	"context"
	"errors"
	"sync"
	"testing"
	"time"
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
	return Token{}, errors.New("no existe")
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
	if err != nil {
		t.Fatal(err)
	}
	g2, err := m.Rotate(ctx, g.Refresh)
	if err != nil {
		t.Fatal(err)
	}
	if g2.Refresh == g.Refresh || g2.FamilyID != g.FamilyID || g2.UserID != "u1" {
		t.Fatalf("rotación incorrecta: %+v", g2)
	}
	if !m.Active(ctx, g.FamilyID) {
		t.Fatal("la sesión debería seguir activa")
	}
}

func TestReuseRevokesWholeFamily(t *testing.T) {
	ctx := context.Background()
	m, _ := newTestManager()
	g, _ := m.Start(ctx, "u1", "t1")
	g2, _ := m.Rotate(ctx, g.Refresh)
	if _, err := m.Rotate(ctx, g.Refresh); !errors.Is(err, ErrReused) {
		t.Fatalf("reutilizar el token viejo debería dar ErrReused, dio %v", err)
	}
	if _, err := m.Rotate(ctx, g2.Refresh); !errors.Is(err, ErrInvalid) {
		t.Fatalf("tras la reutilización, el token nuevo también debe morir, dio %v", err)
	}
	if m.Active(ctx, g.FamilyID) {
		t.Fatal("la familia debería quedar revocada")
	}
}

func TestIdleAndAbsoluteExpiry(t *testing.T) {
	ctx := context.Background()
	m, clk := newTestManager()
	g, _ := m.Start(ctx, "u1", "t1")
	clk.t = clk.t.Add(61 * time.Minute)
	if _, err := m.Rotate(ctx, g.Refresh); !errors.Is(err, ErrInvalid) {
		t.Fatalf("tras la inactividad debería vencer, dio %v", err)
	}

	g, _ = m.Start(ctx, "u1", "t1")
	for i := 0; i < 5; i++ { // usarlo cada 50 min no evita el tope absoluto de 3 h
		clk.t = clk.t.Add(50 * time.Minute)
		next, err := m.Rotate(ctx, g.Refresh)
		if err != nil {
			if i < 3 {
				t.Fatalf("rotación %d falló antes del tope: %v", i, err)
			}
			return
		}
		g = next
	}
	t.Fatal("la sesión superó su vida máxima")
}

func TestLogoutAndGarbage(t *testing.T) {
	ctx := context.Background()
	m, _ := newTestManager()
	g, _ := m.Start(ctx, "u1", "t1")
	if err := m.Revoke(ctx, g.Refresh); err != nil {
		t.Fatal(err)
	}
	if _, err := m.Rotate(ctx, g.Refresh); !errors.Is(err, ErrInvalid) {
		t.Fatalf("token revocado debería ser inválido, dio %v", err)
	}
	for _, junk := range []string{"", "x", "' OR 1=1 --", string(make([]byte, 43))} {
		if _, err := m.Rotate(ctx, junk); !errors.Is(err, ErrInvalid) {
			t.Fatalf("%q debería ser inválido", junk)
		}
	}
}

func TestRevokeUserKeepsCurrentSession(t *testing.T) {
	ctx := context.Background()
	m, _ := newTestManager()
	cur, _ := m.Start(ctx, "u1", "t1")
	other, _ := m.Start(ctx, "u1", "t1")
	stranger, _ := m.Start(ctx, "u2", "t1")
	if n, _ := m.RevokeUser(ctx, "u1", cur.FamilyID); n != 1 {
		t.Fatalf("debía revocar 1 sesión, revocó %d", n)
	}
	if !m.Active(ctx, cur.FamilyID) || m.Active(ctx, other.FamilyID) || !m.Active(ctx, stranger.FamilyID) {
		t.Fatal("solo la otra sesión de u1 debía cerrarse")
	}
}
