package session

import (
	"context"
	"errors"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
)

// PGStore es la implementación de Store sobre PostgreSQL.
type PGStore struct{ db *pgxpool.Pool }

func NewPGStore(db *pgxpool.Pool) *PGStore { return &PGStore{db: db} }

const insertSQL = `INSERT INTO refresh_tokens(family_id,tenant_id,user_id,token_hash,expires_at,family_expires_at)
	VALUES ($1,$2,$3,$4,$5,$6)`

func (s *PGStore) Insert(ctx context.Context, t Token) error {
	_, err := s.db.Exec(ctx, insertSQL, t.FamilyID, t.TenantID, t.UserID, t.Hash, t.ExpiresAt, t.FamilyExpiresAt)
	return err
}

// RevokeByHash revoca la familia entera del token: cerrar sesión cierra
// también las rotaciones que hubiera en vuelo.
func (s *PGStore) RevokeByHash(ctx context.Context, hash []byte, at time.Time) error {
	_, err := s.db.Exec(ctx, `UPDATE refresh_tokens SET revoked_at=$2
		WHERE revoked_at IS NULL AND family_id = (SELECT family_id FROM refresh_tokens WHERE token_hash=$1)`, hash, at)
	return err
}

func (s *PGStore) RevokeUser(ctx context.Context, userID, exceptFamily string, at time.Time) (int64, error) {
	tag, err := s.db.Exec(ctx, `UPDATE refresh_tokens SET revoked_at=$3
		WHERE user_id=$1 AND revoked_at IS NULL AND ($2 = '' OR family_id <> $2::uuid)`, userID, exceptFamily, at)
	return tag.RowsAffected(), err
}

func (s *PGStore) FamilyActive(ctx context.Context, familyID string, at time.Time) (bool, error) {
	var ok bool
	err := s.db.QueryRow(ctx, `SELECT EXISTS(
		SELECT 1 FROM refresh_tokens WHERE family_id=$1 AND revoked_at IS NULL AND family_expires_at > $2)`, familyID, at).Scan(&ok)
	return ok, err
}

func (s *PGStore) InTx(ctx context.Context, fn func(Tx) error) error {
	tx, err := s.db.Begin(ctx)
	if err != nil {
		return err
	}
	defer func() { _ = tx.Rollback(ctx) }()
	ferr := fn(pgTx{tx})
	if ferr != nil && !errors.Is(ferr, ErrReused) {
		return ferr
	}
	if err := tx.Commit(ctx); err != nil {
		return err
	}
	return ferr
}

type pgTx struct{ tx pgx.Tx }

func (p pgTx) LockByHash(ctx context.Context, hash []byte) (Token, error) {
	var t Token
	err := p.tx.QueryRow(ctx, `SELECT id, family_id, tenant_id, user_id, token_hash, expires_at, family_expires_at, used_at, revoked_at
		FROM refresh_tokens WHERE token_hash=$1 FOR UPDATE`, hash).
		Scan(&t.ID, &t.FamilyID, &t.TenantID, &t.UserID, &t.Hash, &t.ExpiresAt, &t.FamilyExpiresAt, &t.UsedAt, &t.RevokedAt)
	if errors.Is(err, pgx.ErrNoRows) {
		return t, ErrNotFound
	}
	return t, err
}

func (p pgTx) MarkUsed(ctx context.Context, id string, at time.Time) error {
	_, err := p.tx.Exec(ctx, `UPDATE refresh_tokens SET used_at=$2 WHERE id=$1`, id, at)
	return err
}

func (p pgTx) Insert(ctx context.Context, t Token) error {
	_, err := p.tx.Exec(ctx, insertSQL, t.FamilyID, t.TenantID, t.UserID, t.Hash, t.ExpiresAt, t.FamilyExpiresAt)
	return err
}

func (p pgTx) RevokeFamily(ctx context.Context, familyID string, at time.Time) error {
	_, err := p.tx.Exec(ctx, `UPDATE refresh_tokens SET revoked_at=$2 WHERE family_id=$1 AND revoked_at IS NULL`, familyID, at)
	return err
}

// Prune borra sesiones vencidas hace más de un día. Se llama al arrancar.
func (s *PGStore) Prune(ctx context.Context, now time.Time) (int64, error) {
	tag, err := s.db.Exec(ctx, `DELETE FROM refresh_tokens WHERE family_expires_at < $1 OR revoked_at < $1`, now.Add(-24*time.Hour))
	return tag.RowsAffected(), err
}
