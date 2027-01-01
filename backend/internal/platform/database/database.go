// Package database abre el pool de PostgreSQL y aplica las migraciones embebidas.
package database

import (
	"context"
	"embed"
	"fmt"
	"io/fs"
	"os"
	"sort"
	"strconv"
	"strings"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
)

//go:embed migrations/*.sql
var migrationsFS embed.FS

// Límites por defecto de cada conexión. Son la última red de seguridad: el
// contexto de la petición cancela antes, pero si algo corre con un contexto sin
// fecha límite, PostgreSQL corta la consulta igual.
const (
	DefaultStatementTimeout = 30 * time.Second
	// Una transacción abierta y olvidada retiene bloqueos (FOR UPDATE) y una conexión.
	DefaultIdleInTxTimeout = 60 * time.Second
)

// Options ajusta el pool. Los valores cero usan los predeterminados.
type Options struct {
	StatementTimeout time.Duration
}

// Open crea el pool y verifica la conexión.
func Open(ctx context.Context, url string, opts Options) (*pgxpool.Pool, error) {
	cfg, err := pgxpool.ParseConfig(url)
	if err != nil {
		return nil, fmt.Errorf("DATABASE_URL inválida: %w", err)
	}
	st := opts.StatementTimeout
	if st <= 0 {
		st = DefaultStatementTimeout
	}
	params := cfg.ConnConfig.RuntimeParams
	if _, set := params["statement_timeout"]; !set { // la URL puede fijarlo explícitamente
		params["statement_timeout"] = strconv.FormatInt(st.Milliseconds(), 10)
	}
	if _, set := params["idle_in_transaction_session_timeout"]; !set {
		params["idle_in_transaction_session_timeout"] = strconv.FormatInt(DefaultIdleInTxTimeout.Milliseconds(), 10)
	}
	// current_date y now()::date deben caer en el mismo día que las fechas que
	// calcula Go. Con TZ=America/Bogota y una base en UTC, de 7 p. m. a
	// medianoche la base ya vive en el día siguiente: los documentos salían
	// emitidos mañana y los reportes del día no los encontraban.
	if tz := sessionTimeZone(os.Getenv("TZ")); tz != "" {
		if _, set := params["timezone"]; !set {
			params["timezone"] = tz
		}
	}
	pool, err := pgxpool.NewWithConfig(ctx, cfg)
	if err != nil {
		return nil, err
	}
	if err := pool.Ping(ctx); err != nil {
		pool.Close()
		return nil, fmt.Errorf("no se pudo conectar a PostgreSQL: %w", err)
	}
	return pool, nil
}

// sessionTimeZone convierte la variable TZ del proceso en la zona de la
// sesión de PostgreSQL: el mismo nombre IANA, si Go lo reconoce. Vacía o
// inválida deja la de la base.
func sessionTimeZone(tz string) string {
	tz = strings.TrimPrefix(strings.TrimSpace(tz), ":")
	if tz == "" || tz == "Local" || strings.HasPrefix(tz, "/") {
		return ""
	}
	if _, err := time.LoadLocation(tz); err != nil {
		return ""
	}
	return tz
}

// Migrate aplica en orden las migraciones que aún no se han ejecutado.
// Usa un advisory lock para que varias réplicas no migren a la vez.
func Migrate(ctx context.Context, pool *pgxpool.Pool) error {
	conn, err := pool.Acquire(ctx)
	if err != nil {
		return err
	}
	defer conn.Release()

	// Esperar el lock de otra réplica o crear un índice sobre una tabla grande
	// puede pasar del statement_timeout normal: en esta conexión no aplica.
	if _, err := conn.Exec(ctx, `SET statement_timeout = 0`); err != nil {
		return err
	}
	if _, err := conn.Exec(ctx, `SELECT pg_advisory_lock(727274)`); err != nil {
		return err
	}
	defer func() {
		// Se libera aunque ctx esté cancelado (SIGTERM durante la migración),
		// con tope propio para no colgar el apagado, y la conexión vuelve al
		// pool con su límite normal.
		uctx, cancel := context.WithTimeout(context.WithoutCancel(ctx), 5*time.Second)
		defer cancel()
		_, _ = conn.Exec(uctx, `SELECT pg_advisory_unlock(727274)`)
		_, _ = conn.Exec(uctx, `RESET statement_timeout`)
	}()

	if _, err := conn.Exec(ctx, `CREATE TABLE IF NOT EXISTS schema_migrations (
		version text PRIMARY KEY, applied_at timestamptz NOT NULL DEFAULT now())`); err != nil {
		return err
	}

	entries, err := fs.ReadDir(migrationsFS, "migrations")
	if err != nil {
		return err
	}
	names := make([]string, 0, len(entries))
	for _, e := range entries {
		if strings.HasSuffix(e.Name(), ".sql") {
			names = append(names, e.Name())
		}
	}
	sort.Strings(names)

	for _, name := range names {
		var exists bool
		if err := conn.QueryRow(ctx, `SELECT EXISTS(SELECT 1 FROM schema_migrations WHERE version=$1)`, name).Scan(&exists); err != nil {
			return err
		}
		if exists {
			continue
		}
		sqlBytes, err := migrationsFS.ReadFile("migrations/" + name)
		if err != nil {
			return err
		}
		err = pgx.BeginFunc(ctx, conn, func(tx pgx.Tx) error {
			if _, err := tx.Exec(ctx, string(sqlBytes)); err != nil {
				return fmt.Errorf("migración %s: %w", name, err)
			}
			_, err := tx.Exec(ctx, `INSERT INTO schema_migrations(version) VALUES ($1)`, name)
			return err
		})
		if err != nil {
			return err
		}
	}
	return nil
}
