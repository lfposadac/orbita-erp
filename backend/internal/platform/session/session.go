// Package session implementa el patrón access token + refresh token.
//
//   - Access token: JWT corto (15 min por defecto) que el cliente guarda solo en
//     memoria. Lo emite un Issuer; la API lo valida sin ir a la base... salvo para
//     comprobar que su sesión (sid) siga activa, así cerrar sesión es inmediato.
//   - Refresh token: 256 bits aleatorios, opacos. En la base solo vive su hash.
//     Rota en cada uso; presentar uno ya usado revoca toda la familia (detección
//     de reutilización, RFC 9700 §4.14.2). Caduca por inactividad (RefreshTTL) y
//     tiene una vida máxima absoluta (MaxLifetime).
//
// Diseño (SOLID): Manager tiene una sola responsabilidad (el ciclo de vida de
// las sesiones) y depende de abstracciones pequeñas —Store para persistir y
// Clock para el tiempo— que las pruebas pueden sustituir.
package session

import (
	"context"
	"crypto/rand"
	"crypto/sha256"
	"encoding/base64"
	"errors"
	"time"
)

var (
	// ErrInvalid: token desconocido, vencido o revocado.
	ErrInvalid = errors.New("sesión inválida o expirada")
	// ErrReused: se presentó un refresh token ya rotado; la familia quedó revocada.
	ErrReused = errors.New("refresh token reutilizado; la sesión se cerró por seguridad")
	// ErrNotFound lo devuelve Tx.LockByHash cuando el token no existe. Cualquier
	// otro error es de la base y se propaga tal cual: un fallo transitorio no
	// debe cerrarle la sesión al usuario.
	ErrNotFound = errors.New("refresh token inexistente")
)

// Token es la fila persistida de un refresh token.
type Token struct {
	ID              string
	FamilyID        string
	TenantID        string
	UserID          string
	Hash            []byte
	ExpiresAt       time.Time
	FamilyExpiresAt time.Time
	UsedAt          *time.Time
	RevokedAt       *time.Time
}

// Tx agrupa las operaciones que deben ser atómicas al rotar un token.
type Tx interface {
	// LockByHash bloquea la fila (FOR UPDATE) para que dos rotaciones
	// simultáneas del mismo token no ganen ambas.
	LockByHash(ctx context.Context, hash []byte) (Token, error)
	MarkUsed(ctx context.Context, id string, at time.Time) error
	Insert(ctx context.Context, t Token) error
	RevokeFamily(ctx context.Context, familyID string, at time.Time) error
}

// Store es la persistencia que necesita Manager (segregación de interfaces:
// nada más que esto).
type Store interface {
	Insert(ctx context.Context, t Token) error
	RevokeByHash(ctx context.Context, hash []byte, at time.Time) error
	FamilyActive(ctx context.Context, familyID string, at time.Time) (bool, error)
	// RevokeUser revoca todas las sesiones de un usuario salvo exceptFamily
	// (vacío = todas). Lo usan el cambio de contraseña y «cerrar las demás sesiones».
	RevokeUser(ctx context.Context, userID, exceptFamily string, at time.Time) (int64, error)
	// InTx ejecuta fn en una transacción y la confirma aunque fn devuelva
	// ErrReused: la revocación de la familia debe quedar guardada.
	InTx(ctx context.Context, fn func(Tx) error) error
}

// Clock permite controlar el tiempo en las pruebas.
type Clock func() time.Time

type Config struct {
	RefreshTTL  time.Duration // caducidad por inactividad
	MaxLifetime time.Duration // vida máxima de la sesión, aunque se use a diario
}

type Manager struct {
	store Store
	now   Clock
	cfg   Config
}

func NewManager(store Store, cfg Config, now Clock) *Manager {
	if now == nil {
		now = time.Now
	}
	return &Manager{store: store, cfg: cfg, now: now}
}

// Grant es lo que obtiene quien inicia o renueva una sesión.
type Grant struct {
	Refresh   string // valor en claro: se entrega una sola vez al cliente
	FamilyID  string
	UserID    string
	TenantID  string
	ExpiresAt time.Time
}

// Start abre una sesión nueva (login o registro).
func (m *Manager) Start(ctx context.Context, userID, tenantID string) (Grant, error) {
	family, err := newID()
	if err != nil {
		return Grant{}, err
	}
	now := m.now()
	return m.issue(ctx, m.store.Insert, family, userID, tenantID, now.Add(m.cfg.MaxLifetime))
}

// Rotate cambia un refresh token válido por uno nuevo de la misma familia.
func (m *Manager) Rotate(ctx context.Context, raw string) (Grant, error) {
	hash, ok := hashOf(raw)
	if !ok {
		return Grant{}, ErrInvalid
	}
	var g Grant
	err := m.store.InTx(ctx, func(tx Tx) error {
		now := m.now()
		t, err := tx.LockByHash(ctx, hash)
		if errors.Is(err, ErrNotFound) {
			return ErrInvalid
		}
		if err != nil {
			return err
		}
		if t.RevokedAt != nil {
			return ErrInvalid
		}
		if t.UsedAt != nil {
			// Alguien ya lo rotó: o el cliente legítimo o un atacante tiene
			// una copia. No hay forma de saber quién, así que se cierra todo.
			// Se devuelve de quién era la sesión para registrar el evento.
			g = Grant{FamilyID: t.FamilyID, UserID: t.UserID, TenantID: t.TenantID}
			if err := tx.RevokeFamily(ctx, t.FamilyID, now); err != nil {
				return err
			}
			return ErrReused
		}
		if !now.Before(t.ExpiresAt) || !now.Before(t.FamilyExpiresAt) {
			return ErrInvalid
		}
		if err := tx.MarkUsed(ctx, t.ID, now); err != nil {
			return err
		}
		g, err = m.issue(ctx, tx.Insert, t.FamilyID, t.UserID, t.TenantID, t.FamilyExpiresAt)
		return err
	})
	return g, err
}

// Revoke cierra la sesión del refresh token (logout). Es idempotente.
func (m *Manager) Revoke(ctx context.Context, raw string) error {
	hash, ok := hashOf(raw)
	if !ok {
		return nil
	}
	return m.store.RevokeByHash(ctx, hash, m.now())
}

// RevokeUser cierra las sesiones de un usuario excepto exceptFamily (la
// actual, para que quien cambia su contraseña no se quede fuera).
func (m *Manager) RevokeUser(ctx context.Context, userID, exceptFamily string) (int64, error) {
	return m.store.RevokeUser(ctx, userID, exceptFamily, m.now())
}

// Active indica si la sesión (familia) sigue abierta. Lo usa el middleware de
// autenticación para que un logout invalide también el access token vigente.
func (m *Manager) Active(ctx context.Context, familyID string) bool {
	ok, err := m.store.FamilyActive(ctx, familyID, m.now())
	return err == nil && ok
}

func (m *Manager) issue(ctx context.Context, insert func(context.Context, Token) error, family, userID, tenantID string, familyEnd time.Time) (Grant, error) {
	raw, hash, err := newSecret()
	if err != nil {
		return Grant{}, err
	}
	exp := m.now().Add(m.cfg.RefreshTTL)
	if exp.After(familyEnd) {
		exp = familyEnd
	}
	t := Token{FamilyID: family, TenantID: tenantID, UserID: userID, Hash: hash, ExpiresAt: exp, FamilyExpiresAt: familyEnd}
	if err := insert(ctx, t); err != nil {
		return Grant{}, err
	}
	return Grant{Refresh: raw, FamilyID: family, UserID: userID, TenantID: tenantID, ExpiresAt: exp}, nil
}

// newSecret genera 32 bytes aleatorios (256 bits) y su hash. SHA-256 basta
// (no hace falta bcrypt): el secreto tiene entropía completa, no es una
// contraseña que se pueda adivinar por diccionario.
func newSecret() (raw string, hash []byte, err error) {
	b := make([]byte, 32)
	if _, err = rand.Read(b); err != nil {
		return "", nil, err
	}
	raw = base64.RawURLEncoding.EncodeToString(b)
	h := sha256.Sum256([]byte(raw))
	return raw, h[:], nil
}

func hashOf(raw string) ([]byte, bool) {
	// 32 bytes en base64url sin relleno = 43 caracteres. Se descarta lo demás
	// antes de tocar la base.
	if len(raw) != 43 {
		return nil, false
	}
	if _, err := base64.RawURLEncoding.DecodeString(raw); err != nil {
		return nil, false
	}
	h := sha256.Sum256([]byte(raw))
	return h[:], true
}

func newID() (string, error) {
	b := make([]byte, 16)
	if _, err := rand.Read(b); err != nil {
		return "", err
	}
	b[6] = (b[6] & 0x0f) | 0x40 // UUID v4
	b[8] = (b[8] & 0x3f) | 0x80
	const hex = "0123456789abcdef"
	out := make([]byte, 36)
	j := 0
	for i, c := range b {
		if i == 4 || i == 6 || i == 8 || i == 10 {
			out[j] = '-'
			j++
		}
		out[j], out[j+1] = hex[c>>4], hex[c&0x0f]
		j += 2
	}
	return string(out), nil
}
