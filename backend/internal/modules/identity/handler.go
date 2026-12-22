package identity

import (
	"context"
	"errors"
	"net/http"
	"strings"
	"time"

	"github.com/jackc/pgx/v5"

	"orbita/internal/platform/auth"
	"orbita/internal/platform/httpx"
	"orbita/internal/platform/session"
)

type signupReq struct {
	Company  string `json:"company"`
	Name     string `json:"name"`
	Email    string `json:"email"`
	Password string `json:"password"`
	// Aceptación expresa: términos y autorización de tratamiento de datos
	// (casillas sin marcar por defecto en la interfaz).
	AcceptTerms   bool `json:"accept_terms"`
	AcceptPrivacy bool `json:"accept_privacy"`
}

// authResp entrega el par de tokens. El access token es corto y va en cada
// petición; el refresh token solo se envía a /auth/refresh y /auth/logout.
type authResp struct {
	AccessToken      string    `json:"access_token"`
	TokenType        string    `json:"token_type"`
	ExpiresAt        time.Time `json:"expires_at"`
	RefreshToken     string    `json:"refresh_token"`
	RefreshExpiresAt time.Time `json:"refresh_expires_at"`
	User             meResp    `json:"user"`
}

type meResp struct {
	ID       string  `json:"id"`
	Name     string  `json:"name"`
	Email    string  `json:"email"`
	Role     string  `json:"role"`
	TenantID string  `json:"tenant_id"`
	Company  string  `json:"company"`
	Currency string  `json:"currency"`
	TaxRate  float64 `json:"tax_rate"`
	// MFAEnabled: la persona tiene verificación en dos pasos.
	MFAEnabled bool `json:"mfa_enabled"`
	// RequireMFAAdmins: política de la empresa para dueños y administradores.
	RequireMFAAdmins bool `json:"require_mfa_admins"`
	// MFASetupRequired: la política le exige MFA y aún no la activó; la API
	// solo le deja activarla (ver server.authenticate).
	MFASetupRequired bool `json:"mfa_setup_required"`
	// PendingConsents: documentos legales cuya versión vigente falta aceptar.
	PendingConsents []string `json:"pending_consents"`
}

// validPassword aplica la política de contraseñas (auth.ValidatePassword) y
// la traduce a mensajes para la persona. related: nombre, parte local del
// correo y empresa.
func validPassword(pw string, related ...string) error {
	switch err := auth.ValidatePassword(pw, related...); {
	case err == nil:
		return nil
	case errors.Is(err, auth.ErrPasswordCommon):
		return httpx.Errf(http.StatusBadRequest, "esa contraseña es muy común o fácil de adivinar; elige otra")
	case errors.Is(err, auth.ErrPasswordPersonal):
		return httpx.Errf(http.StatusBadRequest, "la contraseña no puede contener tu nombre, tu correo ni el nombre de la empresa")
	default:
		return httpx.Errf(http.StatusBadRequest, "la contraseña debe tener entre 10 y 72 caracteres")
	}
}

// emailLocal devuelve lo que va antes de @ (el dominio suele ser el de la empresa
// o un proveedor de correo: no aporta a la política).
func emailLocal(email string) string {
	local, _, _ := strings.Cut(email, "@")
	return local
}

var defaultStages = []struct {
	name      string
	prob      int
	won, lost bool
}{
	{"Prospecto", 10, false, false},
	{"Calificado", 30, false, false},
	{"Propuesta", 60, false, false},
	{"Negociación", 80, false, false},
	{"Ganado", 100, true, false},
	{"Perdido", 0, false, true},
}

// CreateTenant crea empresa, usuario dueño y etapas por defecto. También lo usa el seed.
func CreateTenant(ctx context.Context, tx pgx.Tx, company, name, email, password string) (tenantID, userID string, err error) {
	hash, err := auth.HashPassword(password)
	if err != nil {
		return "", "", err
	}
	if err = tx.QueryRow(ctx, `INSERT INTO tenants(name) VALUES ($1) RETURNING id`, company).Scan(&tenantID); err != nil {
		return
	}
	if err = tx.QueryRow(ctx, `INSERT INTO users(tenant_id,name,email,password_hash,role) VALUES ($1,$2,$3,$4,'owner') RETURNING id`,
		tenantID, name, email, hash).Scan(&userID); err != nil {
		return
	}
	for i, st := range defaultStages {
		if _, err = tx.Exec(ctx, `INSERT INTO pipeline_stages(tenant_id,name,position,probability,is_won,is_lost) VALUES ($1,$2,$3,$4,$5,$6)`,
			tenantID, st.name, i, st.prob, st.won, st.lost); err != nil {
			return
		}
	}
	return
}

func (h *Handler) signup(w http.ResponseWriter, r *http.Request) {
	if !h.allowSignup {
		httpx.Error(w, http.StatusForbidden, "el registro público está deshabilitado")
		return
	}
	var req signupReq
	if err := httpx.Decode(r, &req); err != nil {
		h.Fail(w, r, err)
		return
	}
	req.Company, req.Name = httpx.Trim(req.Company, 120), httpx.Trim(req.Name, 120)
	req.Email = strings.ToLower(strings.TrimSpace(req.Email))
	if req.Company == "" || req.Name == "" || !httpx.ValidEmail(req.Email) {
		httpx.Error(w, http.StatusBadRequest, "empresa, nombre y un email válido son obligatorios")
		return
	}
	if !req.AcceptTerms || !req.AcceptPrivacy {
		httpx.Error(w, http.StatusBadRequest, "para crear la cuenta debes aceptar los términos y autorizar el tratamiento de tus datos")
		return
	}
	if err := validPassword(req.Password, req.Name, emailLocal(req.Email), req.Company); err != nil {
		h.Fail(w, r, err)
		return
	}
	var tenantID, userID string
	err := pgx.BeginFunc(r.Context(), h.DB, func(tx pgx.Tx) error {
		var err error
		if tenantID, userID, err = CreateTenant(r.Context(), tx, req.Company, req.Name, req.Email, req.Password); err != nil {
			return err
		}
		return recordConsents(r.Context(), tx, tenantID, userID, "terms", "privacy")
	})
	if err != nil {
		h.Fail(w, r, err)
		return
	}
	h.SecurityEvent(r.Context(), tenantID, userID, "signup", nil)
	h.respondAuth(w, r, userID, tenantID, http.StatusCreated)
}

func (h *Handler) login(w http.ResponseWriter, r *http.Request) {
	var req struct {
		Email    string `json:"email"`
		Password string `json:"password"`
	}
	if err := httpx.Decode(r, &req); err != nil {
		h.Fail(w, r, err)
		return
	}
	account := strings.ToLower(strings.TrimSpace(req.Email))
	if h.failures.Count(account) >= h.failures.Max() {
		httpx.Error(w, http.StatusTooManyRequests, "demasiados intentos fallidos para esta cuenta; espera 15 minutos")
		return
	}
	var id, tenantID, hash string
	var active, mfaOn bool
	err := h.DB.QueryRow(r.Context(), `SELECT id, tenant_id, password_hash, active, mfa_enabled FROM users WHERE lower(email)=$1`,
		account).Scan(&id, &tenantID, &hash, &active, &mfaOn)
	if err != nil {
		auth.BurnTime(req.Password)
		h.failures.Allow(account) // también se cuentan correos inexistentes: no revela cuáles existen
		h.SecurityEvent(r.Context(), "", "", "login_failed", nil)
		httpx.Error(w, http.StatusUnauthorized, "credenciales inválidas")
		return
	}
	if !auth.CheckPassword(hash, req.Password) || !active {
		h.failures.Allow(account)
		reason := "password"
		if !active {
			reason = "inactive"
		}
		h.SecurityEvent(r.Context(), tenantID, id, "login_failed", map[string]any{"reason": reason})
		httpx.Error(w, http.StatusUnauthorized, "credenciales inválidas")
		return
	}
	if mfaOn {
		// Contraseña correcta, pero falta el segundo factor: no se abre sesión,
		// se entrega un token de 5 minutos que solo sirve en /auth/mfa.
		challenge, err := h.tokens.IssueMFAChallenge(id, tenantID)
		if err != nil {
			h.Fail(w, r, err)
			return
		}
		w.Header().Set("Cache-Control", "no-store")
		httpx.JSON(w, http.StatusOK, map[string]any{"mfa_required": true, "mfa_token": challenge})
		return
	}
	h.SecurityEvent(r.Context(), tenantID, id, "login_success", map[string]any{"mfa": false})
	h.countDemoVisit(r.Context(), req.Email)
	h.respondAuth(w, r, id, tenantID, http.StatusOK)
}

func (h *Handler) loadMe(ctx context.Context, userID, tenantID string) (meResp, error) {
	var m meResp
	err := h.DB.QueryRow(ctx, `
		SELECT u.id, u.name, u.email, u.role, t.id, t.name, t.currency, t.tax_rate::float8, u.mfa_enabled, t.require_mfa_admins
		FROM users u JOIN tenants t ON t.id=u.tenant_id
		WHERE u.id=$1 AND u.tenant_id=$2`, userID, tenantID).
		Scan(&m.ID, &m.Name, &m.Email, &m.Role, &m.TenantID, &m.Company, &m.Currency, &m.TaxRate, &m.MFAEnabled, &m.RequireMFAAdmins)
	if err != nil {
		return m, err
	}
	m.MFASetupRequired = MFARequired(auth.Role(m.Role), m.RequireMFAAdmins) && !m.MFAEnabled
	m.PendingConsents, err = h.pendingConsents(ctx, userID)
	return m, err
}

func (h *Handler) respondAuth(w http.ResponseWriter, r *http.Request, userID, tenantID string, status int) {
	m, err := h.loadMe(r.Context(), userID, tenantID)
	if err != nil {
		h.Fail(w, r, err)
		return
	}
	g, err := h.sessions.Start(r.Context(), m.ID, m.TenantID)
	if err != nil {
		h.Fail(w, r, err)
		return
	}
	h.writeTokens(w, r, m, g, status)
}

func (h *Handler) writeTokens(w http.ResponseWriter, r *http.Request, m meResp, g session.Grant, status int) {
	tok, exp, err := h.tokens.Issue(auth.Principal{UserID: m.ID, TenantID: m.TenantID, Role: auth.Role(m.Role), Name: m.Name, SessionID: g.FamilyID})
	if err != nil {
		h.Fail(w, r, err)
		return
	}
	// Ni proxies ni el navegador deben guardar una respuesta con tokens.
	w.Header().Set("Cache-Control", "no-store")
	w.Header().Set("Pragma", "no-cache")
	httpx.JSON(w, status, authResp{AccessToken: tok, TokenType: "Bearer", ExpiresAt: exp, RefreshToken: g.Refresh, RefreshExpiresAt: g.ExpiresAt, User: m})
}

type refreshReq struct {
	RefreshToken string `json:"refresh_token"`
}

// refresh cambia un refresh token por un par nuevo (rotación). Relee el
// usuario: si fue desactivado, la sesión se cierra en lugar de renovarse.
func (h *Handler) refresh(w http.ResponseWriter, r *http.Request) {
	var req refreshReq
	if err := httpx.Decode(r, &req); err != nil {
		h.Fail(w, r, err)
		return
	}
	g, err := h.sessions.Rotate(r.Context(), req.RefreshToken)
	if err != nil {
		if errors.Is(err, session.ErrReused) {
			h.SecurityEvent(r.Context(), g.TenantID, g.UserID, "refresh_reuse_detected", map[string]any{"action": "session_revoked"})
		}
		if errors.Is(err, session.ErrInvalid) || errors.Is(err, session.ErrReused) {
			httpx.Error(w, http.StatusUnauthorized, "sesión inválida o expirada")
			return
		}
		h.Fail(w, r, err)
		return
	}
	var active bool
	if err := h.DB.QueryRow(r.Context(), `SELECT active FROM users WHERE id=$1 AND tenant_id=$2`, g.UserID, g.TenantID).Scan(&active); err != nil || !active {
		_ = h.sessions.Revoke(r.Context(), g.Refresh)
		httpx.Error(w, http.StatusUnauthorized, "usuario inactivo")
		return
	}
	m, err := h.loadMe(r.Context(), g.UserID, g.TenantID)
	if err != nil {
		h.Fail(w, r, err)
		return
	}
	h.writeTokens(w, r, m, g, http.StatusOK)
}

// logout revoca la sesión en el servidor: el refresh token y, por el sid, el
// access token que siga vigente. Responde 204 aunque el token no exista, para
// no revelar si una sesión es válida.
func (h *Handler) logout(w http.ResponseWriter, r *http.Request) {
	var req refreshReq
	if err := httpx.Decode(r, &req); err != nil {
		h.Fail(w, r, err)
		return
	}
	if err := h.sessions.Revoke(r.Context(), req.RefreshToken); err != nil {
		h.Fail(w, r, err)
		return
	}
	w.WriteHeader(http.StatusNoContent)
}

func (h *Handler) me(w http.ResponseWriter, r *http.Request) {
	p := httpx.Principal(r)
	m, err := h.loadMe(r.Context(), p.UserID, p.TenantID)
	if err != nil {
		h.Fail(w, r, err)
		return
	}
	httpx.JSON(w, http.StatusOK, m)
}

func (h *Handler) updateSettings(w http.ResponseWriter, r *http.Request) {
	p := httpx.Principal(r)
	if !p.Role.CanManage() {
		httpx.Error(w, http.StatusForbidden, "solo owner o admin")
		return
	}
	var req struct {
		Company          string  `json:"company"`
		Currency         string  `json:"currency"`
		TaxRate          float64 `json:"tax_rate"`
		RequireMFAAdmins *bool   `json:"require_mfa_admins"`
	}
	if err := httpx.Decode(r, &req); err != nil {
		h.Fail(w, r, err)
		return
	}
	req.Company = httpx.Trim(req.Company, 120)
	req.Currency = strings.ToUpper(strings.TrimSpace(req.Currency))
	if req.Company == "" || len(req.Currency) != 3 || req.TaxRate < 0 || req.TaxRate > 100 {
		httpx.Error(w, http.StatusBadRequest, "datos de configuración inválidos")
		return
	}
	if _, err := h.DB.Exec(r.Context(), `UPDATE tenants SET name=$2, currency=$3, tax_rate=$4, require_mfa_admins=COALESCE($5, require_mfa_admins) WHERE id=$1`,
		p.TenantID, req.Company, req.Currency, req.TaxRate, req.RequireMFAAdmins); err != nil {
		h.Fail(w, r, err)
		return
	}
	h.Audit(r.Context(), h.DB, p, "update", "settings", "", req)
	h.me(w, r)
}

type userRow struct {
	ID        string    `json:"id"`
	Name      string    `json:"name"`
	Email     string    `json:"email"`
	Role      string    `json:"role"`
	Active    bool      `json:"active"`
	CreatedAt time.Time `json:"created_at"`
}

func (h *Handler) listUsers(w http.ResponseWriter, r *http.Request) {
	p := httpx.Principal(r)
	rows, err := h.DB.Query(r.Context(), `SELECT id,name,email,role,active,created_at FROM users WHERE tenant_id=$1 ORDER BY name`, p.TenantID)
	if err != nil {
		h.Fail(w, r, err)
		return
	}
	out, err := pgx.CollectRows(rows, func(row pgx.CollectableRow) (userRow, error) {
		var u userRow
		err := row.Scan(&u.ID, &u.Name, &u.Email, &u.Role, &u.Active, &u.CreatedAt)
		return u, err
	})
	if err != nil {
		h.Fail(w, r, err)
		return
	}
	httpx.JSON(w, http.StatusOK, out)
}

func (h *Handler) createUser(w http.ResponseWriter, r *http.Request) {
	p := httpx.Principal(r)
	if !p.Role.CanManage() {
		httpx.Error(w, http.StatusForbidden, "solo owner o admin")
		return
	}
	var req struct {
		Name     string `json:"name"`
		Email    string `json:"email"`
		Password string `json:"password"`
		Role     string `json:"role"`
	}
	if err := httpx.Decode(r, &req); err != nil {
		h.Fail(w, r, err)
		return
	}
	req.Name = httpx.Trim(req.Name, 120)
	req.Email = strings.ToLower(strings.TrimSpace(req.Email))
	if req.Name == "" || !httpx.ValidEmail(req.Email) || !auth.ValidRole(req.Role) || req.Role == "owner" {
		httpx.Error(w, http.StatusBadRequest, "nombre, email y rol (admin, sales o viewer) son obligatorios")
		return
	}
	if err := validPassword(req.Password, req.Name, emailLocal(req.Email)); err != nil {
		h.Fail(w, r, err)
		return
	}
	hash, err := auth.HashPassword(req.Password)
	if err != nil {
		h.Fail(w, r, err)
		return
	}
	var u userRow
	err = h.DB.QueryRow(r.Context(), `INSERT INTO users(tenant_id,name,email,password_hash,role) VALUES ($1,$2,$3,$4,$5)
		RETURNING id,name,email,role,active,created_at`, p.TenantID, req.Name, req.Email, hash, req.Role).
		Scan(&u.ID, &u.Name, &u.Email, &u.Role, &u.Active, &u.CreatedAt)
	if err != nil {
		h.Fail(w, r, err)
		return
	}
	h.Audit(r.Context(), h.DB, p, "create", "user", u.ID, map[string]string{"role": u.Role}) // sin correo: minimización
	httpx.JSON(w, http.StatusCreated, u)
}

func (h *Handler) updateUser(w http.ResponseWriter, r *http.Request) {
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
	var req struct {
		Role   *string `json:"role"`
		Active *bool   `json:"active"`
	}
	if err := httpx.Decode(r, &req); err != nil {
		h.Fail(w, r, err)
		return
	}
	var curRole string
	if err := h.DB.QueryRow(r.Context(), `SELECT role FROM users WHERE id=$1 AND tenant_id=$2`, id, p.TenantID).Scan(&curRole); err != nil {
		h.Fail(w, r, err)
		return
	}
	if curRole == "owner" || id == p.UserID {
		httpx.Error(w, http.StatusBadRequest, "no puedes modificar al dueño ni tu propio usuario")
		return
	}
	if req.Role != nil && (!auth.ValidRole(*req.Role) || *req.Role == "owner") {
		httpx.Error(w, http.StatusBadRequest, "rol inválido")
		return
	}
	var u userRow
	err = h.DB.QueryRow(r.Context(), `UPDATE users SET role=COALESCE($3,role), active=COALESCE($4,active)
		WHERE id=$1 AND tenant_id=$2 RETURNING id,name,email,role,active,created_at`, id, p.TenantID, req.Role, req.Active).
		Scan(&u.ID, &u.Name, &u.Email, &u.Role, &u.Active, &u.CreatedAt)
	if err != nil {
		h.Fail(w, r, err)
		return
	}
	h.Audit(r.Context(), h.DB, p, "update", "user", id, req)
	if req.Active != nil && !*req.Active {
		// Baja de acceso (ISO 27002 5.18; SOC 2 CC6.2): además de que el
		// middleware ya rechaza a usuarios inactivos, se revocan sus sesiones.
		if _, err := h.sessions.RevokeUser(r.Context(), id, ""); err != nil {
			h.Log.Warn("no se pudieron revocar las sesiones del usuario desactivado", "err", err)
		}
	}
	httpx.JSON(w, http.StatusOK, u)
}

func (h *Handler) listAudit(w http.ResponseWriter, r *http.Request) {
	p := httpx.Principal(r)
	if !p.Role.CanManage() {
		httpx.Error(w, http.StatusForbidden, "solo owner o admin")
		return
	}
	limit, offset := httpx.Paging(r)
	rows, err := h.DB.Query(r.Context(), `
		SELECT a.id, a.action, a.entity, COALESCE(a.entity_id::text,''), a.data, a.created_at, COALESCE(u.name,''), COALESCE(host(a.ip),'')
		FROM audit_log a LEFT JOIN users u ON u.id=a.user_id
		WHERE a.tenant_id=$1 ORDER BY a.id DESC LIMIT $2 OFFSET $3`, p.TenantID, limit, offset)
	if err != nil {
		h.Fail(w, r, err)
		return
	}
	type entry struct {
		ID        int64          `json:"id"`
		Action    string         `json:"action"`
		Entity    string         `json:"entity"`
		EntityID  string         `json:"entity_id"`
		Data      map[string]any `json:"data"`
		CreatedAt time.Time      `json:"created_at"`
		User      string         `json:"user"`
		IP        string         `json:"ip,omitempty"`
	}
	out, err := pgx.CollectRows(rows, func(row pgx.CollectableRow) (entry, error) {
		var e entry
		err := row.Scan(&e.ID, &e.Action, &e.Entity, &e.EntityID, &e.Data, &e.CreatedAt, &e.User, &e.IP)
		return e, err
	})
	if err != nil {
		h.Fail(w, r, err)
		return
	}
	httpx.JSON(w, http.StatusOK, out)
}
