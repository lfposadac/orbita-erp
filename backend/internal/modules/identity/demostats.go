package identity

import (
	"context"
	"crypto/hmac"
	"crypto/sha256"
	"net/http"
	"strings"
	"time"

	"github.com/jackc/pgx/v5"

	"orbita/internal/platform/httpx"
)

// Métrica de la demo pública: cuántas veces se abre y se entra por día y
// cuántas personas distintas, sin cookies ni IPs guardadas. La persona se reconoce solo
// dentro del mismo día con un HMAC de su IP; esas huellas se borran al cambiar
// de día y únicamente quedan los totales (365 días). Solo funciona con DEMO_MODE.

const demoStatsDays = 365

// countDemoVisit suma un inicio de sesión de la cuenta demo. Nunca hace fallar el login.
func (h *Handler) countDemoVisit(ctx context.Context, email string) {
	if h.DemoEmail == "" || !strings.EqualFold(strings.TrimSpace(email), h.DemoEmail) {
		return
	}
	h.recordDemo(ctx, demoLogin)
}

type demoEvent string

const (
	demoLogin demoEvent = "login" // inicio de sesión con la cuenta demo
	demoOpen  demoEvent = "open"  // la pantalla de inicio de la demo se abrió
)

// recordDemo suma un evento al día en curso y cuenta a la persona una sola vez
// por día y tipo de evento.
func (h *Handler) recordDemo(ctx context.Context, ev demoEvent) {
	if h.DemoEmail == "" || len(h.VisitorKey) == 0 {
		return
	}
	ip, _ := httpx.Origin(ctx)
	ipText, _ := ip.(string)
	now := time.Now()
	day := now.Format(time.DateOnly)
	mac := hmac.New(sha256.New, h.VisitorKey)
	mac.Write([]byte(day + "|" + ipText))
	visitor := mac.Sum(nil)

	// Columnas fijas por tipo de evento: nunca se arman con datos del cliente.
	upsert := `INSERT INTO demo_visits(day, logins, visitors) VALUES ($1, 1, $2)
		ON CONFLICT (day) DO UPDATE SET logins = demo_visits.logins + 1, visitors = demo_visits.visitors + EXCLUDED.visitors`
	if ev == demoOpen {
		upsert = `INSERT INTO demo_visits(day, opens, open_visitors) VALUES ($1, 1, $2)
		ON CONFLICT (day) DO UPDATE SET opens = demo_visits.opens + 1, open_visitors = demo_visits.open_visitors + EXCLUDED.open_visitors`
	}

	ctx, cancel := context.WithTimeout(context.WithoutCancel(ctx), 5*time.Second)
	defer cancel()
	err := pgx.BeginFunc(ctx, h.DB, func(tx pgx.Tx) error {
		tag, err := tx.Exec(ctx, `INSERT INTO demo_visitors(day, kind, visitor) VALUES ($1,$2,$3) ON CONFLICT DO NOTHING`, day, string(ev), visitor)
		if err != nil {
			return err
		}
		if _, err := tx.Exec(ctx, upsert, day, tag.RowsAffected()); err != nil {
			return err
		}
		if _, err := tx.Exec(ctx, `DELETE FROM demo_visitors WHERE day < $1`, day); err != nil {
			return err
		}
		_, err = tx.Exec(ctx, `DELETE FROM demo_visits WHERE day < $1`, now.AddDate(0, 0, -demoStatsDays).Format(time.DateOnly))
		return err
	})
	if err != nil {
		h.Log.Warn("no se pudo contar la visita a la demo", "event", string(ev), "err", err)
	}
}

// demoOpened cuenta que alguien abrió la demo (POST /api/demo/visit, público).
// Responde 204 siempre que la demo esté activa; fuera de la demo, 404.
func (h *Handler) demoOpened(w http.ResponseWriter, r *http.Request) {
	if h.DemoEmail == "" {
		httpx.Error(w, http.StatusNotFound, "no encontrado")
		return
	}
	h.recordDemo(r.Context(), demoOpen)
	w.WriteHeader(http.StatusNoContent)
}

type demoDay struct {
	Day          string `json:"day"`
	Logins       int    `json:"logins"`
	Visitors     int    `json:"visitors"`
	Opens        int    `json:"opens"`
	OpenVisitors int    `json:"open_visitors"`
}

// demoStats entrega los totales por día (GET /api/demo/stats, público y solo en la demo).
func (h *Handler) demoStats(w http.ResponseWriter, r *http.Request) {
	if h.DemoEmail == "" {
		httpx.Error(w, http.StatusNotFound, "no encontrado")
		return
	}
	rows, err := h.DB.Query(r.Context(), `SELECT to_char(day,'YYYY-MM-DD'), logins, visitors, opens, open_visitors FROM demo_visits ORDER BY day DESC LIMIT 90`)
	if err != nil {
		h.Fail(w, r, err)
		return
	}
	days, err := pgx.CollectRows(rows, pgx.RowToStructByPos[demoDay])
	if err != nil {
		h.Fail(w, r, err)
		return
	}
	var logins, opens int
	for _, d := range days {
		logins += d.Logins
		opens += d.Opens
	}
	httpx.JSON(w, http.StatusOK, map[string]any{"days": days, "logins": logins, "opens": opens})
}
