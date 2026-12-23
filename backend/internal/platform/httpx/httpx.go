// Package httpx reúne utilidades HTTP compartidas por todos los módulos:
// respuestas JSON, traducción de errores, validación y aislamiento multi-tenant.
package httpx

import (
	"context"
	"encoding/json"
	"errors"
	"log/slog"
	"net/http"
	"net/mail"
	"regexp"
	"strconv"
	"strings"
	"time"
	"unicode"

	"github.com/go-chi/chi/v5"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"
	"github.com/jackc/pgx/v5/pgxpool"

	"orbita/internal/platform/auth"
)

// Querier lo cumplen tanto *pgxpool.Pool como pgx.Tx, así una misma función
// de consulta sirve dentro o fuera de una transacción.
type Querier interface {
	Exec(ctx context.Context, sql string, args ...any) (pgconn.CommandTag, error)
	Query(ctx context.Context, sql string, args ...any) (pgx.Rows, error)
	QueryRow(ctx context.Context, sql string, args ...any) pgx.Row
}

// Base es lo que cada módulo embebe en su Handler.
type Base struct {
	DB  *pgxpool.Pool
	Log *slog.Logger
}

// APIError es un error de dominio con su código HTTP y un mensaje apto para el usuario.
type APIError struct {
	Status int
	Msg    string
}

func (e *APIError) Error() string { return e.Msg }

func Errf(status int, msg string) error { return &APIError{Status: status, Msg: msg} }

func JSON(w http.ResponseWriter, status int, v any) {
	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(v)
}

// Error responde {"error": msg}. Si el middleware Language negoció inglés,
// el mensaje se traduce aquí, en un único punto.
func Error(w http.ResponseWriter, status int, msg string) {
	JSON(w, status, map[string]string{"error": Translate(w.Header().Get("Content-Language"), msg)})
}

// Fail traduce errores de dominio y de PostgreSQL a respuestas HTTP sin filtrar detalles internos.
func (b Base) Fail(w http.ResponseWriter, r *http.Request, err error) {
	var ae *APIError
	var pe *pgconn.PgError
	switch {
	case errors.As(err, &ae):
		Error(w, ae.Status, ae.Msg)
	case errors.Is(err, pgx.ErrNoRows):
		Error(w, http.StatusNotFound, "no encontrado")
	case errors.As(err, &pe):
		switch pe.Code {
		case "23505":
			Error(w, http.StatusConflict, "ya existe un registro con esos datos")
		case "23503":
			Error(w, http.StatusConflict, "el registro está en uso o referencia algo inexistente")
		case "23514", "22P02", "22003", "22007", "22008":
			Error(w, http.StatusBadRequest, "datos inválidos")
		default:
			b.Log.Error("db error", "err", err, "path", r.URL.Path)
			Error(w, http.StatusInternalServerError, "error interno")
		}
	default:
		b.Log.Error("error", "err", err, "path", r.URL.Path)
		Error(w, http.StatusInternalServerError, "error interno")
	}
}

// Audit registra una acción en audit_log. Nunca hace fallar la operación principal.
func (b Base) Audit(ctx context.Context, q Querier, p auth.Principal, action, entity, id string, data any) {
	raw := []byte("{}")
	if data != nil {
		if j, err := json.Marshal(data); err == nil {
			raw = j
		}
	}
	var eid any
	if ValidUUID(id) {
		eid = id
	}
	ip, ua := origin(ctx)
	ctx, cancel := persistCtx(ctx)
	defer cancel()
	if _, err := q.Exec(ctx, `INSERT INTO audit_log(tenant_id,user_id,action,entity,entity_id,data,ip,user_agent) VALUES ($1,$2,$3,$4,$5,$6,$7,$8)`,
		p.TenantID, p.UserID, action, entity, eid, raw, ip, ua); err != nil {
		b.Log.Warn("audit insert failed", "err", err)
	}
}

// SecurityEvent registra un evento de seguridad (inicio de sesión, MFA,
// contraseña, sesiones) en la bitácora de la empresa, con IP y user agent, y
// en el log estructurado con category=security para el SIEM. Nunca registra
// contraseñas, códigos ni tokens. userID puede ir vacío.
// ISO 27002 8.15 (registro) y 8.16 (monitoreo); SOC 2 CC7.2.
func (b Base) SecurityEvent(ctx context.Context, tenantID, userID, action string, data map[string]any) {
	ip, ua := origin(ctx)
	level := slog.LevelInfo
	if strings.HasSuffix(action, "_failed") || strings.Contains(action, "reuse") || strings.Contains(action, "locked") {
		level = slog.LevelWarn
	}
	b.Log.Log(ctx, level, "evento de seguridad", "category", "security", "action", action, "tenant", tenantID, "user", userID, "ip", ip)
	if tenantID == "" {
		return
	}
	if data == nil {
		data = map[string]any{}
	}
	raw, _ := json.Marshal(data)
	var uid any
	if ValidUUID(userID) {
		uid = userID
	}
	// El evento se guarda aunque el cliente corte la conexión: si no, bastaría
	// con cerrar el socket justo después de un intento fallido para no dejar rastro.
	ctx, cancel := persistCtx(ctx)
	defer cancel()
	if _, err := b.DB.Exec(ctx, `INSERT INTO audit_log(tenant_id,user_id,action,entity,data,ip,user_agent) VALUES ($1,$2,$3,'security',$4,$5,$6)`,
		tenantID, uid, action, raw, ip, ua); err != nil {
		b.Log.Warn("security event insert failed", "err", err)
	}
}

// ErrorCode responde {"error": msg, "code": code}: el código es estable y
// en inglés para que los clientes reaccionen sin depender del texto.
func ErrorCode(w http.ResponseWriter, status int, code, msg string) {
	JSON(w, status, map[string]string{"error": Translate(w.Header().Get("Content-Language"), msg), "code": code})
}

// TenantTax devuelve el IVA por defecto de la empresa.
func (b Base) TenantTax(ctx context.Context, tenantID string) float64 {
	var t float64
	_ = b.DB.QueryRow(ctx, `SELECT tax_rate::float8 FROM tenants WHERE id=$1`, tenantID).Scan(&t)
	return t
}

func Decode(r *http.Request, v any) error {
	if err := json.NewDecoder(r.Body).Decode(v); err != nil {
		return Errf(http.StatusBadRequest, "JSON inválido")
	}
	return nil
}

var uuidRe = regexp.MustCompile(`^[0-9a-fA-F]{8}-[0-9a-fA-F]{4}-[0-9a-fA-F]{4}-[0-9a-fA-F]{4}-[0-9a-fA-F]{12}$`)

func ValidUUID(s string) bool { return uuidRe.MatchString(s) }

func ValidEmail(e string) bool {
	a, err := mail.ParseAddress(e)
	return err == nil && a.Address == e && len(e) <= 254
}

// PathID devuelve el {id} de la ruta, o 404 si no es un UUID.
func PathID(r *http.Request) (string, error) {
	id := chi.URLParam(r, "id")
	if !ValidUUID(id) {
		return "", Errf(http.StatusNotFound, "no encontrado")
	}
	return id, nil
}

// Principal devuelve el usuario autenticado de la petición.
func Principal(r *http.Request) auth.Principal {
	p, _ := auth.From(r.Context())
	return p
}

func Paging(r *http.Request) (limit, offset int) {
	limit, offset = 50, 0
	if v, err := strconv.Atoi(r.URL.Query().Get("limit")); err == nil && v > 0 {
		limit = min(v, 200)
	}
	if v, err := strconv.Atoi(r.URL.Query().Get("offset")); err == nil && v >= 0 {
		offset = v
	}
	return
}

var ownedTables = map[string]bool{
	"contacts": true, "pipeline_stages": true, "users": true, "products": true, "deals": true, "documents": true,
}

// EnsureOwned comprueba que un id referenciado pertenezca al tenant actual.
// Las llaves foráneas no conocen los tenants: sin esto, un usuario podría
// enlazar registros de otra empresa adivinando su UUID (IDOR).
func EnsureOwned(ctx context.Context, q Querier, tenantID, table string, id *string, label string) error {
	if id == nil || *id == "" {
		return nil
	}
	if !ownedTables[table] {
		return errors.New("tabla no permitida")
	}
	if !ValidUUID(*id) {
		return Errf(http.StatusBadRequest, label+" inválido")
	}
	var ok bool
	// security: concatenar el nombre de tabla es seguro aquí: viene de código, no del usuario,
	// y se valida contra la lista blanca ownedTables. El id sí va parametrizado.
	if err := q.QueryRow(ctx, `SELECT EXISTS(SELECT 1 FROM `+table+` WHERE id=$1 AND tenant_id=$2)`, *id, tenantID).Scan(&ok); err != nil {
		return err
	}
	if !ok {
		return Errf(http.StatusBadRequest, label+" no existe")
	}
	return nil
}

// Nullable convierte un *string vacío en NULL para SQL.
func Nullable(s *string) any {
	if s == nil || *s == "" {
		return nil
	}
	return *s
}

// Trim recorta espacios y limita la longitud en runas. Si el corte cae justo
// después de un espacio, también lo quita (lo encontró el fuzzing).
func Trim(s string, max int) string {
	s = strings.TrimSpace(s)
	if r := []rune(s); len(r) > max {
		s = strings.TrimRightFunc(string(r[:max]), unicode.IsSpace)
	}
	return s
}

// InRange indica si v está en [lo, hi]. A diferencia de comparar con < y >,
// rechaza NaN e infinitos: NaN no es menor ni mayor que nada, así que
// `v < lo || v > hi` lo dejaría pasar. JSON no transporta NaN, pero cada capa
// valida por su cuenta (lo encontró el fuzzing).
func InRange(v, lo, hi float64) bool {
	return v >= lo && v <= hi
}

func Round2(f float64) float64 {
	if f < 0 {
		return -float64(int64(-f*100+0.5)) / 100
	}
	return float64(int64(f*100+0.5)) / 100
}

// CollectRows es un atajo sobre pgx.CollectRows con una función de escaneo.
func CollectRows[T any](rows pgx.Rows, scan func(pgx.Row) (T, error)) ([]T, error) {
	out, err := pgx.CollectRows(rows, func(row pgx.CollectableRow) (T, error) { return scan(row) })
	if out == nil {
		out = []T{}
	}
	return out, err
}

// persistCtx desliga la escritura de la bitácora de la cancelación de la
// petición (conserva sus valores) y le pone un tope propio.
func persistCtx(ctx context.Context) (context.Context, context.CancelFunc) {
	return context.WithTimeout(context.WithoutCancel(ctx), 5*time.Second)
}
