package server_test

import (
	"context"
	"fmt"
	"io"
	"log/slog"
	"net/http"
	"testing"
	"time"

	"orbita/internal/platform/httpx"
	"orbita/internal/platform/mfa"
)

// Pruebas de los controles de seguridad de la cuenta (ISO/IEC 27002:2022
// 5.17, 8.5, 8.15; SOC 2 CC6.1, CC6.2, CC7.2). Usan PostgreSQL real.

const pw = "clave-segura-123"

func (e *env) signupUser() (email, token string) {
	n := counter.Add(1)
	email = fmt.Sprintf("seg%d-%d@test.dev", n, time.Now().UnixNano())
	r := e.expect(e.do("POST", "/api/auth/signup", "", map[string]any{
		"company": fmt.Sprintf("Taller %d", n), "name": "Ana", "email": email, "password": pw, "accept_terms": true, "accept_privacy": true,
	}), http.StatusCreated)
	return email, r.obj()["access_token"].(string)
}

func (e *env) loginRaw(email, password string) resp {
	return e.do("POST", "/api/auth/login", "", map[string]any{"email": email, "password": password})
}

// enrollMFA activa MFA y devuelve el secreto y los códigos de recuperación.
func (e *env) enrollMFA(token string) (string, []string) {
	setup := e.expect(e.do("POST", "/api/me/mfa/setup", token, map[string]any{"password": pw}), 200).obj()
	secret := setup["secret"].(string)
	code, _ := mfa.Code(secret, time.Now())
	en := e.expect(e.do("POST", "/api/me/mfa/enable", token, map[string]any{"code": code}), 200).obj()
	var codes []string
	for _, c := range en["recovery_codes"].([]any) {
		codes = append(codes, c.(string))
	}
	return secret, codes
}

func TestMFAEnrollmentLoginReplayAndRecovery(t *testing.T) {
	e := setup(t)
	email, tok := e.signupUser()

	e.expect(e.do("POST", "/api/me/mfa/setup", tok, map[string]any{"password": "incorrecta-123"}), 401)
	setup := e.expect(e.do("POST", "/api/me/mfa/setup", tok, map[string]any{"password": pw}), 200).obj()
	if setup["qr"] == nil || setup["otpauth_url"] == nil || len(setup["secret"].(string)) != 32 {
		t.Fatalf("la configuración debe traer QR, URI y secreto: %v", setup)
	}
	e.expect(e.do("POST", "/api/me/mfa/enable", tok, map[string]any{"code": "000000"}), 400)
	secret := setup["secret"].(string)
	code, _ := mfa.Code(secret, time.Now())
	en := e.expect(e.do("POST", "/api/me/mfa/enable", tok, map[string]any{"code": code}), 200).obj()
	recovery := en["recovery_codes"].([]any)
	if len(recovery) != 10 {
		t.Fatalf("debían entregarse 10 códigos de recuperación, llegaron %d", len(recovery))
	}
	var stored []byte
	if err := e.pool.QueryRow(context.Background(), `SELECT mfa_secret FROM users WHERE lower(email)=$1`, email).Scan(&stored); err != nil {
		t.Fatal(err)
	}
	if len(stored) == 0 || string(stored) == secret {
		t.Fatal("el secreto TOTP debe guardarse cifrado, nunca en claro")
	}

	// El login ya no abre sesión: pide el segundo factor.
	first := e.expect(e.loginRaw(email, pw), 200).obj()
	if first["mfa_required"] != true || first["access_token"] != nil {
		t.Fatalf("con MFA el login no debe entregar tokens: %v", first)
	}
	challenge := first["mfa_token"].(string)
	// El token intermedio no sirve como access token (audiencia distinta).
	e.expect(e.do("GET", "/api/me", challenge, nil), 401)

	e.expect(e.do("POST", "/api/auth/mfa", "", map[string]any{"mfa_token": challenge, "code": "123456"}), 401)
	next, _ := mfa.Code(secret, time.Now().Add(30*time.Second)) // el paso actual ya se usó al activar
	ok := e.expect(e.do("POST", "/api/auth/mfa", "", map[string]any{"mfa_token": challenge, "code": next}), 200).obj()
	e.expect(e.do("GET", "/api/me", ok["access_token"].(string), nil), 200)
	// El mismo código no sirve dos veces.
	e.expect(e.do("POST", "/api/auth/mfa", "", map[string]any{"mfa_token": challenge, "code": next}), 401)

	// Código de recuperación: sirve una sola vez.
	rc := recovery[0].(string)
	e.expect(e.do("POST", "/api/auth/mfa", "", map[string]any{"mfa_token": challenge, "recovery_code": rc}), 200)
	e.expect(e.do("POST", "/api/auth/mfa", "", map[string]any{"mfa_token": challenge, "recovery_code": rc}), 401)

	// Desactivar exige contraseña y un segundo factor.
	e.expect(e.do("POST", "/api/me/mfa/disable", tok, map[string]any{"password": pw, "code": "000000"}), 400)
	e.expect(e.do("POST", "/api/me/mfa/disable", tok, map[string]any{"password": pw, "recovery_code": recovery[1].(string)}), 204)
	if e.expect(e.loginRaw(email, pw), 200).obj()["access_token"] == nil {
		t.Fatal("sin MFA el login vuelve a entregar tokens")
	}
}

func TestMFACodesAreRateLimitedPerUser(t *testing.T) {
	e := setup(t)
	email, tok := e.signupUser()
	e.enrollMFA(tok)
	challenge := e.expect(e.loginRaw(email, pw), 200).obj()["mfa_token"].(string)
	for i := 0; i < 5; i++ {
		e.expect(e.do("POST", "/api/auth/mfa", "", map[string]any{"mfa_token": challenge, "code": "000000"}), 401)
	}
	e.expect(e.do("POST", "/api/auth/mfa", "", map[string]any{"mfa_token": challenge, "code": "000000"}), 429)
}

func TestMFAPolicyBlocksAdminsUntilEnrolled(t *testing.T) {
	e := setup(t)
	_, owner := e.signupUser()
	salesEmail := fmt.Sprintf("ventas%d@test.dev", time.Now().UnixNano())
	e.expect(e.do("POST", "/api/users", owner, map[string]any{"name": "Vendedor", "email": salesEmail, "password": "tornillo-azul-77", "role": "sales"}), 201)
	sales := e.expect(e.loginRaw(salesEmail, "tornillo-azul-77"), 200).obj()["access_token"].(string)

	e.expect(e.do("PUT", "/api/settings", owner, map[string]any{"company": "Taller", "currency": "COP", "tax_rate": 19, "require_mfa_admins": true}), 200)

	blocked := e.expect(e.do("GET", "/api/contacts", owner, nil), 403).obj()
	if blocked["code"] != "mfa_setup_required" {
		t.Fatalf("debía pedir activar MFA con un código estable: %v", blocked)
	}
	if e.expect(e.do("GET", "/api/me", owner, nil), 200).obj()["mfa_setup_required"] != true {
		t.Fatal("/me debe indicar que falta activar MFA")
	}
	e.expect(e.do("GET", "/api/contacts", sales, nil), 200) // la política es solo para dueños y administradores

	_, codes := e.enrollMFA(owner)
	e.expect(e.do("GET", "/api/contacts", owner, nil), 200)
	// Con la política activa, no puede desactivarla.
	e.expect(e.do("POST", "/api/me/mfa/disable", owner, map[string]any{"password": pw, "recovery_code": codes[0]}), 403)
}

func TestPasswordChangeRevokesOtherSessions(t *testing.T) {
	e := setup(t)
	email, a := e.signupUser()
	b := e.expect(e.loginRaw(email, pw), 200).obj()

	e.expect(e.do("POST", "/api/me/password", a, map[string]any{"current_password": "otra-cosa-999", "new_password": "tornillo-azul-cafetal"}), 401)
	e.expect(e.do("POST", "/api/me/password", a, map[string]any{"current_password": pw, "new_password": "1234567890"}), 400)
	e.expect(e.do("POST", "/api/me/password", a, map[string]any{"current_password": pw, "new_password": "ana-y-su-gato-1"}), 200)

	e.expect(e.do("GET", "/api/me", a, nil), 200) // la sesión actual sigue
	e.expect(e.do("GET", "/api/me", b["access_token"].(string), nil), 401)
	e.expect(e.do("POST", "/api/auth/refresh", "", map[string]any{"refresh_token": b["refresh_token"]}), 401)
	e.expect(e.loginRaw(email, pw), 401)
	e.expect(e.loginRaw(email, "ana-y-su-gato-1"), 200)
}

func TestSignupRejectsCommonAndPersonalPasswords(t *testing.T) {
	e := setup(t)
	for _, p := range []string{"password123", "qwertyuiop", "marcela-2026!"} {
		e.expect(e.do("POST", "/api/auth/signup", "", map[string]any{
			"company": "Prueba", "name": "Marcela Díaz", "email": fmt.Sprintf("m%d@test.dev", time.Now().UnixNano()), "password": p, "accept_terms": true, "accept_privacy": true,
		}), 400)
	}
}

func TestSecurityEventsAreLoggedAndAuditIsAppendOnly(t *testing.T) {
	e := setup(t)
	email, tok := e.signupUser()
	e.expect(e.loginRaw(email, "incorrecta-123"), 401)
	e.expect(e.loginRaw(email, pw), 200)

	entries := e.expect(e.do("GET", "/api/audit", tok, nil), 200).list()
	seen := map[string]bool{}
	for _, m := range entries {
		if m["entity"] == "security" {
			seen[m["action"].(string)] = true
			if m["ip"] == nil || m["ip"] == "" {
				t.Errorf("el evento %v debe registrar la IP", m["action"])
			}
		}
	}
	for _, want := range []string{"signup", "login_failed", "login_success"} {
		if !seen[want] {
			t.Errorf("falta el evento de seguridad %q en la bitácora", want)
		}
	}
	// Otra empresa no ve estos eventos.
	for _, m := range e.expect(e.do("GET", "/api/audit", e.newTenant(), nil), 200).list() {
		if m["entity"] == "security" && m["action"] == "login_failed" {
			t.Fatal("la bitácora no debe cruzar empresas")
		}
	}

	ctx := context.Background()
	if _, err := e.pool.Exec(ctx, `UPDATE audit_log SET action='borrado' WHERE action='login_failed'`); err == nil {
		t.Fatal("audit_log no debe permitir UPDATE")
	}
	if _, err := e.pool.Exec(ctx, `DELETE FROM audit_log WHERE action='login_failed'`); err == nil {
		t.Fatal("audit_log no debe permitir DELETE")
	}
	if _, err := e.pool.Exec(ctx, `TRUNCATE audit_log`); err == nil {
		t.Fatal("audit_log no debe permitir TRUNCATE")
	}
}

// Un cliente que corta la conexión justo después de un intento no borra su rastro.
func TestSecurityEventSurvivesClientDisconnect(t *testing.T) {
	e := setup(t)
	email, _ := e.signupUser()
	var tenant, user string
	if err := e.pool.QueryRow(context.Background(), `SELECT tenant_id, id FROM users WHERE lower(email)=$1`, email).Scan(&tenant, &user); err != nil {
		t.Fatal(err)
	}
	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	base := httpx.Base{DB: e.pool, Log: slog.New(slog.NewTextHandler(io.Discard, nil))}
	base.SecurityEvent(ctx, tenant, user, "login_failed", map[string]any{"prueba": "desconexion"})
	var n int
	_ = e.pool.QueryRow(context.Background(), `SELECT count(*) FROM audit_log WHERE tenant_id=$1 AND data->>'prueba'='desconexion'`, tenant).Scan(&n)
	if n != 1 {
		t.Fatal("el evento debe guardarse aunque la petición se cancele")
	}
}
