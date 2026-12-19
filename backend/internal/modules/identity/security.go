package identity

import (
	"context"
	"encoding/base64"
	"errors"
	"net/http"
	"time"

	"github.com/jackc/pgx/v5"
	"rsc.io/qr"

	"orbita/internal/platform/auth"
	"orbita/internal/platform/httpx"
	"orbita/internal/platform/mfa"
)

// Seguridad de la cuenta: verificación en dos pasos (TOTP), cambio de
// contraseña y cierre de sesiones. Controles: ISO/IEC 27002:2022 5.17
// (información de autenticación), 8.5 (autenticación segura); SOC 2 CC6.1.

const (
	mfaIssuer     = "Órbita"
	recoveryCount = 10
)

// MFARequired dice si la política de la empresa exige MFA a este rol.
func MFARequired(role auth.Role, requireAdmins bool) bool {
	return requireAdmins && role.CanManage()
}

// --- Segundo paso del inicio de sesión --------------------------------------

func (h *Handler) mfaLogin(w http.ResponseWriter, r *http.Request) {
	var req struct {
		Token        string `json:"mfa_token"`
		Code         string `json:"code"`
		RecoveryCode string `json:"recovery_code"`
	}
	if err := httpx.Decode(r, &req); err != nil {
		h.Fail(w, r, err)
		return
	}
	userID, tenantID, err := h.tokens.ParseMFAChallenge(req.Token)
	if err != nil {
		httpx.Error(w, http.StatusUnauthorized, "la verificación venció; vuelve a iniciar sesión")
		return
	}
	key := "mfa:" + userID
	if h.mfaFailures.Count(key) >= h.mfaFailures.Max() {
		h.SecurityEvent(r.Context(), tenantID, userID, "mfa_locked", nil)
		httpx.Error(w, http.StatusTooManyRequests, "demasiados códigos incorrectos; espera 15 minutos")
		return
	}

	method := "totp"
	ok, err := h.checkSecondFactor(r.Context(), userID, tenantID, req.Code, req.RecoveryCode, &method)
	if err != nil {
		h.Fail(w, r, err)
		return
	}
	if !ok {
		h.mfaFailures.Allow(key)
		h.SecurityEvent(r.Context(), tenantID, userID, "mfa_failed", map[string]any{"method": method})
		httpx.Error(w, http.StatusUnauthorized, "código de verificación incorrecto")
		return
	}
	h.SecurityEvent(r.Context(), tenantID, userID, "login_success", map[string]any{"mfa": true, "method": method})
	if method == "recovery" {
		var left int
		_ = h.DB.QueryRow(r.Context(), `SELECT count(*) FROM mfa_recovery_codes WHERE user_id=$1 AND used_at IS NULL`, userID).Scan(&left)
		h.SecurityEvent(r.Context(), tenantID, userID, "mfa_recovery_used", map[string]any{"remaining": left})
	}
	h.respondAuth(w, r, userID, tenantID, http.StatusOK)
}

// checkSecondFactor valida un código TOTP o un código de recuperación dentro
// de una transacción que bloquea la fila del usuario: dos peticiones
// simultáneas con el mismo código no pueden ganar ambas (anti-repetición).
func (h *Handler) checkSecondFactor(ctx context.Context, userID, tenantID, code, recovery string, method *string) (bool, error) {
	ok := false
	err := pgx.BeginFunc(ctx, h.DB, func(tx pgx.Tx) error {
		var enabled, active bool
		var sealed []byte
		var lastStep int64
		err := tx.QueryRow(ctx, `SELECT mfa_enabled, active, mfa_secret, mfa_last_step FROM users WHERE id=$1 AND tenant_id=$2 FOR UPDATE`,
			userID, tenantID).Scan(&enabled, &active, &sealed, &lastStep)
		if errors.Is(err, pgx.ErrNoRows) {
			return nil
		}
		if err != nil {
			return err
		}
		if !enabled || !active {
			return nil
		}
		if recovery != "" {
			*method = "recovery"
			tag, err := tx.Exec(ctx, `UPDATE mfa_recovery_codes SET used_at=now()
				WHERE id = (SELECT id FROM mfa_recovery_codes WHERE user_id=$1 AND code_hash=$2 AND used_at IS NULL LIMIT 1)`,
				userID, mfa.HashRecovery(recovery))
			ok = err == nil && tag.RowsAffected() == 1
			return err
		}
		secret, err := h.box.Open(sealed, []byte(userID))
		if err != nil {
			return err
		}
		step, valid := mfa.Verify(string(secret), code, time.Now(), lastStep)
		if !valid {
			return nil
		}
		ok = true
		_, err = tx.Exec(ctx, `UPDATE users SET mfa_last_step=$2 WHERE id=$1`, userID, step)
		return err
	})
	return ok, err
}

// --- Activar y desactivar ---------------------------------------------------

// mfaSetup genera un secreto nuevo (pendiente hasta confirmarlo con un código)
// y devuelve el QR. Pide la contraseña: es una acción sensible y una sesión
// abierta en un equipo ajeno no debería bastar (reautenticación).
func (h *Handler) mfaSetup(w http.ResponseWriter, r *http.Request) {
	p := httpx.Principal(r)
	var req struct {
		Password string `json:"password"`
	}
	if err := httpx.Decode(r, &req); err != nil {
		h.Fail(w, r, err)
		return
	}
	email, enabled, ok := h.reauth(w, r, p, req.Password)
	if !ok {
		return
	}
	if enabled {
		httpx.Error(w, http.StatusConflict, "la verificación en dos pasos ya está activa")
		return
	}
	secret, err := mfa.NewSecret()
	if err != nil {
		h.Fail(w, r, err)
		return
	}
	sealed, err := h.box.Seal([]byte(secret), []byte(p.UserID))
	if err != nil {
		h.Fail(w, r, err)
		return
	}
	if _, err := h.DB.Exec(r.Context(), `UPDATE users SET mfa_pending_secret=$3 WHERE id=$1 AND tenant_id=$2`, p.UserID, p.TenantID, sealed); err != nil {
		h.Fail(w, r, err)
		return
	}
	uri := mfa.URI(mfaIssuer, email, secret)
	code, err := qr.Encode(uri, qr.M)
	if err != nil {
		h.Fail(w, r, err)
		return
	}
	code.Scale = 6
	w.Header().Set("Cache-Control", "no-store")
	httpx.JSON(w, http.StatusOK, map[string]string{
		"secret":      secret,
		"otpauth_url": uri,
		"qr":          "data:image/png;base64," + base64.StdEncoding.EncodeToString(code.PNG()),
	})
}

// mfaEnable confirma el secreto pendiente con un código de la app, activa MFA,
// entrega los códigos de recuperación (una sola vez) y cierra las demás
// sesiones: si alguien más tenía acceso, deja de tenerlo.
func (h *Handler) mfaEnable(w http.ResponseWriter, r *http.Request) {
	p := httpx.Principal(r)
	var req struct {
		Code string `json:"code"`
	}
	if err := httpx.Decode(r, &req); err != nil {
		h.Fail(w, r, err)
		return
	}
	var codes []string
	err := pgx.BeginFunc(r.Context(), h.DB, func(tx pgx.Tx) error {
		var pending []byte
		if err := tx.QueryRow(r.Context(), `SELECT mfa_pending_secret FROM users WHERE id=$1 AND tenant_id=$2 FOR UPDATE`,
			p.UserID, p.TenantID).Scan(&pending); err != nil {
			return err
		}
		if pending == nil {
			return httpx.Errf(http.StatusBadRequest, "primero genera el código QR")
		}
		secret, err := h.box.Open(pending, []byte(p.UserID))
		if err != nil {
			return err
		}
		step, ok := mfa.Verify(string(secret), req.Code, time.Now(), 0)
		if !ok {
			return httpx.Errf(http.StatusBadRequest, "código de verificación incorrecto")
		}
		plain, hashes, err := mfa.RecoveryCodes(recoveryCount)
		if err != nil {
			return err
		}
		if _, err := tx.Exec(r.Context(), `UPDATE users SET mfa_secret=mfa_pending_secret, mfa_pending_secret=NULL, mfa_enabled=true, mfa_last_step=$2
			WHERE id=$1`, p.UserID, step); err != nil {
			return err
		}
		if _, err := tx.Exec(r.Context(), `DELETE FROM mfa_recovery_codes WHERE user_id=$1`, p.UserID); err != nil {
			return err
		}
		for _, hsh := range hashes {
			if _, err := tx.Exec(r.Context(), `INSERT INTO mfa_recovery_codes(user_id, code_hash) VALUES ($1,$2)`, p.UserID, hsh); err != nil {
				return err
			}
		}
		codes = plain
		return nil
	})
	if err != nil {
		h.Fail(w, r, err)
		return
	}
	revoked, _ := h.sessions.RevokeUser(r.Context(), p.UserID, p.SessionID)
	h.SecurityEvent(r.Context(), p.TenantID, p.UserID, "mfa_enabled", map[string]any{"other_sessions_revoked": revoked})
	w.Header().Set("Cache-Control", "no-store")
	httpx.JSON(w, http.StatusOK, map[string]any{"recovery_codes": codes})
}

// mfaDisable exige contraseña y un código vigente (o de recuperación). Si la
// política de la empresa lo exige para su rol, no se permite.
func (h *Handler) mfaDisable(w http.ResponseWriter, r *http.Request) {
	p := httpx.Principal(r)
	var req struct {
		Password     string `json:"password"`
		Code         string `json:"code"`
		RecoveryCode string `json:"recovery_code"`
	}
	if err := httpx.Decode(r, &req); err != nil {
		h.Fail(w, r, err)
		return
	}
	if _, _, ok := h.reauth(w, r, p, req.Password); !ok {
		return
	}
	var requireAdmins bool
	if err := h.DB.QueryRow(r.Context(), `SELECT require_mfa_admins FROM tenants WHERE id=$1`, p.TenantID).Scan(&requireAdmins); err != nil {
		h.Fail(w, r, err)
		return
	}
	if MFARequired(p.Role, requireAdmins) {
		httpx.Error(w, http.StatusForbidden, "tu empresa exige la verificación en dos pasos para tu rol")
		return
	}
	method := "totp"
	ok, err := h.checkSecondFactor(r.Context(), p.UserID, p.TenantID, req.Code, req.RecoveryCode, &method)
	if err != nil {
		h.Fail(w, r, err)
		return
	}
	if !ok {
		h.SecurityEvent(r.Context(), p.TenantID, p.UserID, "mfa_failed", map[string]any{"method": method, "during": "disable"})
		httpx.Error(w, http.StatusBadRequest, "código de verificación incorrecto")
		return
	}
	if _, err := h.DB.Exec(r.Context(), `UPDATE users SET mfa_enabled=false, mfa_secret=NULL, mfa_pending_secret=NULL, mfa_last_step=0 WHERE id=$1`, p.UserID); err != nil {
		h.Fail(w, r, err)
		return
	}
	if _, err := h.DB.Exec(r.Context(), `DELETE FROM mfa_recovery_codes WHERE user_id=$1`, p.UserID); err != nil {
		h.Fail(w, r, err)
		return
	}
	h.SecurityEvent(r.Context(), p.TenantID, p.UserID, "mfa_disabled", nil)
	w.WriteHeader(http.StatusNoContent)
}

// --- Contraseña y sesiones --------------------------------------------------

// changePassword exige la contraseña actual, aplica la política y cierra las
// demás sesiones: si la cambió porque alguien más la conocía, esa persona sale.
func (h *Handler) changePassword(w http.ResponseWriter, r *http.Request) {
	p := httpx.Principal(r)
	var req struct {
		Current string `json:"current_password"`
		New     string `json:"new_password"`
	}
	if err := httpx.Decode(r, &req); err != nil {
		h.Fail(w, r, err)
		return
	}
	email, _, ok := h.reauth(w, r, p, req.Current)
	if !ok {
		return
	}
	if req.New == req.Current {
		httpx.Error(w, http.StatusBadRequest, "la contraseña nueva debe ser distinta de la actual")
		return
	}
	var name, company string
	if err := h.DB.QueryRow(r.Context(), `SELECT u.name, t.name FROM users u JOIN tenants t ON t.id=u.tenant_id WHERE u.id=$1`, p.UserID).Scan(&name, &company); err != nil {
		h.Fail(w, r, err)
		return
	}
	if err := validPassword(req.New, name, emailLocal(email), company); err != nil {
		h.Fail(w, r, err)
		return
	}
	hash, err := auth.HashPassword(req.New)
	if err != nil {
		h.Fail(w, r, err)
		return
	}
	if _, err := h.DB.Exec(r.Context(), `UPDATE users SET password_hash=$2, password_changed_at=now() WHERE id=$1`, p.UserID, hash); err != nil {
		h.Fail(w, r, err)
		return
	}
	revoked, _ := h.sessions.RevokeUser(r.Context(), p.UserID, p.SessionID)
	h.SecurityEvent(r.Context(), p.TenantID, p.UserID, "password_changed", map[string]any{"other_sessions_revoked": revoked})
	httpx.JSON(w, http.StatusOK, map[string]int64{"other_sessions_revoked": revoked})
}

// revokeOtherSessions cierra todas las sesiones de la persona salvo la actual.
func (h *Handler) revokeOtherSessions(w http.ResponseWriter, r *http.Request) {
	p := httpx.Principal(r)
	revoked, err := h.sessions.RevokeUser(r.Context(), p.UserID, p.SessionID)
	if err != nil {
		h.Fail(w, r, err)
		return
	}
	h.SecurityEvent(r.Context(), p.TenantID, p.UserID, "sessions_revoked", map[string]any{"count": revoked})
	httpx.JSON(w, http.StatusOK, map[string]int64{"other_sessions_revoked": revoked})
}

// reauth verifica la contraseña de la persona autenticada antes de una acción
// sensible. Los fallos cuentan para el mismo límite que el login, así una
// sesión robada no sirve para adivinar la contraseña.
func (h *Handler) reauth(w http.ResponseWriter, r *http.Request, p auth.Principal, password string) (email string, mfaEnabled, ok bool) {
	var hash string
	if err := h.DB.QueryRow(r.Context(), `SELECT email, password_hash, mfa_enabled FROM users WHERE id=$1 AND tenant_id=$2`,
		p.UserID, p.TenantID).Scan(&email, &hash, &mfaEnabled); err != nil {
		h.Fail(w, r, err)
		return "", false, false
	}
	if h.failures.Count(email) >= h.failures.Max() {
		httpx.Error(w, http.StatusTooManyRequests, "demasiados intentos fallidos para esta cuenta; espera 15 minutos")
		return "", false, false
	}
	if !auth.CheckPassword(hash, password) {
		h.failures.Allow(email)
		h.SecurityEvent(r.Context(), p.TenantID, p.UserID, "reauth_failed", nil)
		httpx.Error(w, http.StatusUnauthorized, "la contraseña actual no es correcta")
		return "", false, false
	}
	return email, mfaEnabled, true
}
