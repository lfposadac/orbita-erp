package identity

import (
	"context"
	"encoding/json"
	"net/http"
	"strings"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"

	"orbita/internal/platform/auth"
	"orbita/internal/platform/httpx"
	"orbita/internal/platform/legal"
)

// Derechos del titular y ciclo de vida de los datos (Ley 1581 de 2012, arts. 8
// y 9; RGPD arts. 7, 15, 17 y 20; ISO/IEC 27002:2022 5.33, 5.34 y 8.10; SOC 2
// P4–P6 y C1.2):
//
//   - Consentimientos: se guarda qué versión aceptó cada persona, cuándo y
//     desde qué IP. Si la versión cambia, /me lo indica y la app la vuelve a pedir.
//   - Exportar mis datos: todo lo que Órbita guarda sobre la persona, en JSON.
//   - Exportar la empresa: portabilidad de los datos del negocio (dueño).
//   - Eliminar la empresa: borrado total e irreversible (dueño, con contraseña).
//   - Eliminar un usuario: borrado real; la bitácora conserva el evento sin la
//     identidad (user_id pasa a NULL, lo único que el trigger permite).
//   - Retención: la bitácora y las sesiones vencidas se purgan solas.

// recordConsents guarda la aceptación vigente de cada documento indicado.
func recordConsents(ctx context.Context, q httpx.Querier, tenantID, userID string, kinds ...string) error {
	ip, ua := httpx.Origin(ctx)
	for _, k := range kinds {
		v, ok := legal.Kinds[k]
		if !ok {
			continue
		}
		if _, err := q.Exec(ctx, `INSERT INTO consents(tenant_id,user_id,kind,version,ip,user_agent) VALUES ($1,$2,$3,$4,$5,$6)
			ON CONFLICT (user_id,kind,version) DO NOTHING`, tenantID, userID, k, v, ip, ua); err != nil {
			return err
		}
	}
	return nil
}

// pendingConsents devuelve los documentos cuya versión vigente la persona no ha aceptado.
func (h *Handler) pendingConsents(ctx context.Context, userID string) ([]string, error) {
	rows, err := h.DB.Query(ctx, `SELECT kind FROM consents WHERE user_id=$1 AND
		((kind='terms' AND version=$2) OR (kind='privacy' AND version=$3))`, userID, legal.TermsVersion, legal.PrivacyVersion)
	if err != nil {
		return nil, err
	}
	have, err := pgx.CollectRows(rows, pgx.RowTo[string])
	if err != nil {
		return nil, err
	}
	pending := []string{}
	for _, k := range []string{"terms", "privacy"} {
		found := false
		for _, x := range have {
			found = found || x == k
		}
		if !found {
			pending = append(pending, k)
		}
	}
	return pending, nil
}

// acceptConsents registra la aceptación de la versión vigente (POST /api/me/consents).
func (h *Handler) acceptConsents(w http.ResponseWriter, r *http.Request) {
	p := httpx.Principal(r)
	var req struct {
		Kinds []string `json:"kinds"`
	}
	if err := httpx.Decode(r, &req); err != nil {
		h.Fail(w, r, err)
		return
	}
	if len(req.Kinds) == 0 || len(req.Kinds) > len(legal.Kinds) {
		httpx.Error(w, http.StatusBadRequest, "datos inválidos")
		return
	}
	for _, k := range req.Kinds {
		if _, ok := legal.Kinds[k]; !ok {
			httpx.Error(w, http.StatusBadRequest, "datos inválidos")
			return
		}
	}
	if err := recordConsents(r.Context(), h.DB, p.TenantID, p.UserID, req.Kinds...); err != nil {
		h.Fail(w, r, err)
		return
	}
	h.SecurityEvent(r.Context(), p.TenantID, p.UserID, "consent_accepted", map[string]any{"kinds": req.Kinds})
	w.WriteHeader(http.StatusNoContent)
}

// exportMe entrega todo lo que Órbita guarda sobre la persona (derecho de acceso
// y portabilidad). No incluye hashes de contraseña, secretos MFA ni tokens.
func (h *Handler) exportMe(w http.ResponseWriter, r *http.Request) {
	p := httpx.Principal(r)
	var out json.RawMessage
	err := h.DB.QueryRow(r.Context(), `
		SELECT json_build_object(
			'generated_at', now(),
			'user', (SELECT json_build_object('id',u.id,'name',u.name,'email',u.email,'role',u.role,'active',u.active,
				'created_at',u.created_at,'mfa_enabled',u.mfa_enabled,'password_changed_at',u.password_changed_at)
				FROM users u WHERE u.id=$1 AND u.tenant_id=$2),
			'company', (SELECT json_build_object('id',t.id,'name',t.name) FROM tenants t WHERE t.id=$2),
			'consents', (SELECT coalesce(json_agg(json_build_object('kind',kind,'version',version,'accepted_at',accepted_at,
				'ip',host(ip),'user_agent',user_agent) ORDER BY accepted_at), '[]') FROM consents WHERE user_id=$1),
			'sessions', (SELECT coalesce(json_agg(json_build_object('started_at',s.started,'last_used_at',s.last,'expires_at',s.exp,'revoked',s.revoked) ORDER BY s.started DESC), '[]')
				FROM (SELECT min(created_at) started, max(created_at) last, max(family_expires_at) exp, bool_or(revoked_at IS NOT NULL) revoked
				      FROM refresh_tokens WHERE user_id=$1 GROUP BY family_id) s),
			'activity', (SELECT coalesce(json_agg(json_build_object('at',a.created_at,'action',a.action,'entity',a.entity,
				'entity_id',a.entity_id,'ip',host(a.ip),'user_agent',a.user_agent) ORDER BY a.created_at DESC), '[]')
				FROM (SELECT * FROM audit_log WHERE user_id=$1 AND tenant_id=$2 ORDER BY created_at DESC LIMIT 5000) a),
			'assigned_records', json_build_object(
				'contacts', (SELECT count(*) FROM contacts WHERE owner_id=$1 AND tenant_id=$2),
				'deals', (SELECT count(*) FROM deals WHERE owner_id=$1 AND tenant_id=$2),
				'activities', (SELECT count(*) FROM activities WHERE owner_id=$1 AND tenant_id=$2))
		)`, p.UserID, p.TenantID).Scan(&out)
	if err != nil {
		h.Fail(w, r, err)
		return
	}
	h.SecurityEvent(r.Context(), p.TenantID, p.UserID, "personal_data_exported", nil)
	download(w, "orbita-mis-datos.json", out)
}

// exportTables: consulta de cada tabla de negocio de una empresa.
var exportTables = map[string]string{
	"contacts":             `SELECT * FROM contacts WHERE tenant_id=$1`,
	"pipeline_stages":      `SELECT * FROM pipeline_stages WHERE tenant_id=$1`,
	"deals":                `SELECT * FROM deals WHERE tenant_id=$1`,
	"activities":           `SELECT * FROM activities WHERE tenant_id=$1`,
	"products":             `SELECT * FROM products WHERE tenant_id=$1`,
	"documents":            `SELECT * FROM documents WHERE tenant_id=$1`,
	"document_lines":       `SELECT l.* FROM document_lines l JOIN documents d ON d.id=l.document_id WHERE d.tenant_id=$1`,
	"payments":             `SELECT * FROM payments WHERE tenant_id=$1`,
	"stock_movements":      `SELECT * FROM stock_movements WHERE tenant_id=$1`,
	"purchase_orders":      `SELECT * FROM purchase_orders WHERE tenant_id=$1`,
	"purchase_order_lines": `SELECT l.* FROM purchase_order_lines l JOIN purchase_orders o ON o.id=l.order_id WHERE o.tenant_id=$1`,
	"doc_sequences":        `SELECT * FROM doc_sequences WHERE tenant_id=$1`,
	// Sin el PIN del software ni la clave técnica: van cifrados con la clave del
	// servidor y no le sirven a nadie fuera de él.
	"einvoice_profiles": `SELECT tenant_id, nit, dv, legal_name, person_type, tax_level_codes, tax_scheme, address, city, city_code,
		department, department_code, postal_code, phone, email, environment, credit_note_prefix, credit_note_next, debit_note_prefix, debit_note_next, updated_at
		FROM einvoice_profiles WHERE tenant_id=$1`,
	"billing_resolutions": `SELECT id, resolution_number, prefix, from_number, to_number, next_number, valid_from, valid_to, active, created_at
		FROM billing_resolutions WHERE tenant_id=$1`,
	"einvoices": `SELECT * FROM einvoices WHERE tenant_id=$1`,
	"audit_log": `SELECT * FROM audit_log WHERE tenant_id=$1`,
}

// exportTenant entrega todos los datos de la empresa en JSON (portabilidad;
// salida sin dependencia del proveedor). Solo el dueño.
func (h *Handler) exportTenant(w http.ResponseWriter, r *http.Request) {
	p := httpx.Principal(r)
	if p.Role != auth.RoleOwner {
		httpx.Error(w, http.StatusForbidden, "solo el dueño de la empresa puede hacer esto")
		return
	}
	out := map[string]json.RawMessage{}
	err := pgx.BeginTxFunc(r.Context(), h.DB, pgx.TxOptions{IsoLevel: pgx.RepeatableRead, AccessMode: pgx.ReadOnly}, func(tx pgx.Tx) error {
		var meta json.RawMessage
		if err := tx.QueryRow(r.Context(), `SELECT json_build_object('generated_at',now(),'company',
			(SELECT json_build_object('id',id,'name',name,'currency',currency,'tax_rate',tax_rate,'created_at',created_at) FROM tenants WHERE id=$1),
			'users', (SELECT coalesce(json_agg(json_build_object('id',id,'name',name,'email',email,'role',role,'active',active,'created_at',created_at) ORDER BY created_at),'[]')
				FROM users WHERE tenant_id=$1))`, p.TenantID).Scan(&meta); err != nil {
			return err
		}
		out["orbita"] = meta
		for t, sel := range exportTables {
			var rows json.RawMessage
			q := `SELECT coalesce(json_agg(x), '[]') FROM (` + sel + `) x` // consultas constantes del código
			if err := tx.QueryRow(r.Context(), q, p.TenantID).Scan(&rows); err != nil {
				return err
			}
			out[t] = rows
		}
		return nil
	})
	if err != nil {
		h.Fail(w, r, err)
		return
	}
	body, err := json.Marshal(out)
	if err != nil {
		h.Fail(w, r, err)
		return
	}
	h.SecurityEvent(r.Context(), p.TenantID, p.UserID, "tenant_exported", nil)
	download(w, "orbita-empresa.json", body)
}

// deleteTenant borra la empresa y todo lo que contiene, de forma irreversible.
// Exige rol dueño, contraseña y escribir el nombre de la empresa (evita borrados
// por error o por una sesión abandonada).
func (h *Handler) deleteTenant(w http.ResponseWriter, r *http.Request) {
	p := httpx.Principal(r)
	if p.Role != auth.RoleOwner {
		httpx.Error(w, http.StatusForbidden, "solo el dueño de la empresa puede hacer esto")
		return
	}
	var req struct {
		Password string `json:"password"`
		Confirm  string `json:"confirm"`
	}
	if err := httpx.Decode(r, &req); err != nil {
		h.Fail(w, r, err)
		return
	}
	var company string
	var isDemo bool
	if err := h.DB.QueryRow(r.Context(), `SELECT t.name, EXISTS(SELECT 1 FROM users WHERE tenant_id=t.id AND lower(email)=$2)
		FROM tenants t WHERE t.id=$1`, p.TenantID, strings.ToLower(h.DemoEmail)).Scan(&company, &isDemo); err != nil {
		h.Fail(w, r, err)
		return
	}
	if isDemo && h.DemoEmail != "" {
		httpx.Error(w, http.StatusForbidden, "la empresa de la demo pública no se puede eliminar")
		return
	}
	if !strings.EqualFold(strings.TrimSpace(req.Confirm), strings.TrimSpace(company)) {
		httpx.Error(w, http.StatusBadRequest, "escribe el nombre exacto de la empresa para confirmar")
		return
	}
	if _, _, ok := h.reauth(w, r, p, req.Password); !ok {
		return
	}
	err := pgx.BeginFunc(r.Context(), h.DB, func(tx pgx.Tx) error {
		if _, err := tx.Exec(r.Context(), `SET LOCAL orbita.audit_purge = 'on'`); err != nil {
			return err
		}
		_, err := tx.Exec(r.Context(), `DELETE FROM tenants WHERE id=$1`, p.TenantID)
		return err
	})
	if err != nil {
		h.Fail(w, r, err)
		return
	}
	// La empresa ya no existe: el evento queda solo en el log del servidor.
	h.SecurityEvent(r.Context(), "", p.UserID, "tenant_deleted", map[string]any{"tenant_id": p.TenantID})
	w.WriteHeader(http.StatusNoContent)
}

// deleteUser borra a un usuario de la empresa (derecho de supresión). Sus
// registros quedan sin responsable y la bitácora conserva los eventos sin
// identificarlo. El dueño no se borra así: se elimina la empresa completa.
func (h *Handler) deleteUser(w http.ResponseWriter, r *http.Request) {
	p := httpx.Principal(r)
	if !p.Role.CanManage() {
		httpx.Error(w, http.StatusForbidden, "solo owner o admin")
		return
	}
	id, err := httpx.PathID(r)
	if err != nil {
		h.Fail(w, r, err)
		return
	}
	var role string
	if err := h.DB.QueryRow(r.Context(), `SELECT role FROM users WHERE id=$1 AND tenant_id=$2`, id, p.TenantID).Scan(&role); err != nil {
		h.Fail(w, r, err)
		return
	}
	if role == "owner" || id == p.UserID {
		httpx.Error(w, http.StatusBadRequest, "no puedes modificar al dueño ni tu propio usuario")
		return
	}
	if role == "admin" && p.Role != auth.RoleOwner {
		httpx.Error(w, http.StatusForbidden, "solo el dueño de la empresa puede hacer esto")
		return
	}
	if _, err := h.DB.Exec(r.Context(), `DELETE FROM users WHERE id=$1 AND tenant_id=$2`, id, p.TenantID); err != nil {
		h.Fail(w, r, err)
		return
	}
	h.Audit(r.Context(), h.DB, p, "delete", "user", id, nil)
	w.WriteHeader(http.StatusNoContent)
}

func download(w http.ResponseWriter, name string, body []byte) {
	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	w.Header().Set("Content-Disposition", `attachment; filename="`+name+`"`)
	w.Header().Set("Cache-Control", "no-store")
	w.WriteHeader(http.StatusOK)
	_, _ = w.Write(body)
}

// PurgeAudit borra eventos de la bitácora más antiguos que days (retención,
// ISO 27002 8.10 y 8.15). days <= 0 desactiva la purga.
func PurgeAudit(ctx context.Context, db *pgxpool.Pool, days int, now time.Time) (int64, error) {
	if days <= 0 {
		return 0, nil
	}
	var n int64
	err := pgx.BeginFunc(ctx, db, func(tx pgx.Tx) error {
		if _, err := tx.Exec(ctx, `SET LOCAL orbita.audit_purge = 'on'`); err != nil {
			return err
		}
		tag, err := tx.Exec(ctx, `DELETE FROM audit_log WHERE created_at < $1`, now.AddDate(0, 0, -days))
		n = tag.RowsAffected()
		return err
	})
	return n, err
}
