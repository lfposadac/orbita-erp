package server_test

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"orbita/internal/modules/identity"
	"orbita/internal/platform/config"
)

// Derechos del titular y ciclo de vida de los datos (Ley 1581; RGPD 15, 17, 20;
// ISO/IEC 27002:2022 5.34 y 8.10).

func TestSignupRequiresExpressConsentAndRecordsIt(t *testing.T) {
	e := setup(t)
	base := map[string]any{"company": "Consent", "name": "Rosa", "email": fmt.Sprintf("c%d@test.dev", time.Now().UnixNano()), "password": "tornillo-azul-77"}
	e.expect(e.do("POST", "/api/auth/signup", "", base), 400)
	base["accept_terms"] = true
	e.expect(e.do("POST", "/api/auth/signup", "", base), 400) // falta la autorización de datos
	base["accept_privacy"] = true
	tok := e.expect(e.do("POST", "/api/auth/signup", "", base), 201).obj()["access_token"].(string)

	me := e.expect(e.do("GET", "/api/me", tok, nil), 200).obj()
	if p := me["pending_consents"].([]any); len(p) != 0 {
		t.Fatalf("quien acaba de aceptar no tiene consentimientos pendientes: %v", p)
	}
	var n int
	var ip *string
	if err := e.pool.QueryRow(context.Background(), `SELECT count(*), max(host(ip)) FROM consents WHERE user_id=$1`, me["id"]).Scan(&n, &ip); err != nil {
		t.Fatal(err)
	}
	if n != 2 || ip == nil {
		t.Fatalf("debe quedar prueba de ambos consentimientos con IP: %d %v", n, ip)
	}
}

func TestInvitedUsersMustAcceptLegalDocuments(t *testing.T) {
	e := setup(t)
	owner := e.newTenant()
	email := fmt.Sprintf("inv%d@test.dev", time.Now().UnixNano())
	e.expect(e.do("POST", "/api/users", owner, map[string]any{"name": "Invitado", "email": email, "password": "tornillo-azul-77", "role": "sales"}), 201)
	tok := e.expect(e.loginRaw(email, "tornillo-azul-77"), 200).obj()["access_token"].(string)
	if p := e.expect(e.do("GET", "/api/me", tok, nil), 200).obj()["pending_consents"].([]any); len(p) != 2 {
		t.Fatalf("un usuario creado por el administrador debe aceptar ambos documentos: %v", p)
	}
	e.expect(e.do("POST", "/api/me/consents", tok, map[string]any{"kinds": []string{"marketing"}}), 400)
	e.expect(e.do("POST", "/api/me/consents", tok, map[string]any{"kinds": []string{"terms", "privacy"}}), 204)
	if p := e.expect(e.do("GET", "/api/me", tok, nil), 200).obj()["pending_consents"].([]any); len(p) != 0 {
		t.Fatalf("tras aceptar no quedan pendientes: %v", p)
	}
}

func (e *env) raw(method, path, token string) (int, []byte, http.Header) {
	req := httptest.NewRequest(method, path, nil)
	req.RemoteAddr = fmt.Sprintf("10.1.%d.%d:1234", counter.Add(1)%250, counter.Load()%250)
	if token != "" {
		req.Header.Set("Authorization", "Bearer "+token)
	}
	rec := httptest.NewRecorder()
	e.h.ServeHTTP(rec, req)
	return rec.Code, rec.Body.Bytes(), rec.Header()
}

func TestPersonalDataExportHasNoSecrets(t *testing.T) {
	e := setup(t)
	email, tok := e.signupUser()
	e.enrollMFA(tok)
	code, body, h := e.raw("GET", "/api/me/export", tok)
	if code != 200 || !strings.Contains(h.Get("Content-Disposition"), "attachment") {
		t.Fatalf("la exportación debe descargarse: %d %v", code, h)
	}
	var out map[string]any
	if err := json.Unmarshal(body, &out); err != nil {
		t.Fatal(err)
	}
	if out["user"].(map[string]any)["email"] != email || len(out["consents"].([]any)) != 2 || len(out["sessions"].([]any)) == 0 {
		t.Fatalf("la exportación debe traer perfil, consentimientos y sesiones: %s", body)
	}
	low := strings.ToLower(string(body))
	for _, secret := range []string{"password_hash", "mfa_secret", "token_hash", "code_hash", "$2a$"} {
		if strings.Contains(low, secret) {
			t.Fatalf("la exportación no debe incluir %q", secret)
		}
	}
}

func TestTenantExportIsOwnerOnlyAndIsolated(t *testing.T) {
	e := setup(t)
	a, b := e.newTenant(), e.newTenant()
	e.contact(a, "Cliente de A")
	e.contact(b, "Cliente de B")
	// Con datos fiscales, resolución y PIN: sus secretos cifrados tampoco salen.
	e.einvoiceReady(a, 1, 10)
	prof := fiscalProfile()
	prof["software_pin"] = testSoftwarePIN
	e.expect(e.do("PUT", "/api/einvoicing/profile", a, prof), 200)
	code, body, _ := e.raw("GET", "/api/tenant/export", a)
	if code != 200 {
		t.Fatalf("exportación: %d %s", code, body)
	}
	if !strings.Contains(string(body), "Cliente de A") || strings.Contains(string(body), "Cliente de B") {
		t.Fatal("la exportación trae solo los datos de la propia empresa")
	}
	for _, secret := range []string{"password_hash", "mfa_secret", "token_hash", "technical_key", "software_pin"} {
		if strings.Contains(string(body), secret) {
			t.Fatalf("la exportación de la empresa no debe incluir %q", secret)
		}
	}
	email := fmt.Sprintf("adm%d@test.dev", time.Now().UnixNano())
	e.expect(e.do("POST", "/api/users", a, map[string]any{"name": "Admin", "email": email, "password": "tornillo-azul-77", "role": "admin"}), 201)
	adm := e.expect(e.loginRaw(email, "tornillo-azul-77"), 200).obj()["access_token"].(string)
	if code, _, _ := e.raw("GET", "/api/tenant/export", adm); code != 403 {
		t.Fatalf("solo el dueño exporta la empresa, obtuve %d", code)
	}
}

func TestDeleteUserRemovesPersonalDataButKeepsAnonymousAudit(t *testing.T) {
	e := setup(t)
	owner := e.newTenant()
	email := fmt.Sprintf("baja%d@test.dev", time.Now().UnixNano())
	id := e.expect(e.do("POST", "/api/users", owner, map[string]any{"name": "Baja", "email": email, "password": "tornillo-azul-77", "role": "sales"}), 201).obj()["id"].(string)
	user := e.expect(e.loginRaw(email, "tornillo-azul-77"), 200).obj()
	e.contact(user["access_token"].(string), "Contacto del usuario")
	var tenant string
	if err := e.pool.QueryRow(context.Background(), `SELECT tenant_id FROM users WHERE id=$1`, id).Scan(&tenant); err != nil {
		t.Fatal(err)
	}

	e.expect(e.do("DELETE", "/api/users/"+id, user["access_token"].(string), nil), 403) // un vendedor no borra usuarios
	e.expect(e.do("DELETE", "/api/users/"+id, owner, nil), 204)
	e.expect(e.do("GET", "/api/me", user["access_token"].(string), nil), 401)
	e.expect(e.do("POST", "/api/auth/refresh", "", map[string]any{"refresh_token": user["refresh_token"]}), 401)

	var users, orphanEvents int
	ctx := context.Background()
	_ = e.pool.QueryRow(ctx, `SELECT count(*) FROM users WHERE id=$1`, id).Scan(&users)
	_ = e.pool.QueryRow(ctx, `SELECT count(*) FROM audit_log WHERE entity='contact' AND user_id IS NULL AND tenant_id=$1`, tenant).Scan(&orphanEvents)
	if users != 0 || orphanEvents == 0 {
		t.Fatalf("el usuario se borra y sus eventos quedan sin identidad: users=%d eventos=%d", users, orphanEvents)
	}
}

func TestDeleteTenantIsIrreversibleAndGuarded(t *testing.T) {
	e := setup(t)
	email, owner := e.signupUser()
	e.contact(owner, "Se va con la empresa")
	var tenant string
	if err := e.pool.QueryRow(context.Background(), `SELECT tenant_id FROM users WHERE lower(email)=$1`, email).Scan(&tenant); err != nil {
		t.Fatal(err)
	}
	e.expect(e.do("DELETE", "/api/tenant", owner, map[string]any{"password": pw, "confirm": "otra empresa"}), 400)
	e.expect(e.do("DELETE", "/api/tenant", owner, map[string]any{"password": "incorrecta-123", "confirm": "Taller"}), 400) // nombre no coincide
	var company string
	_ = e.pool.QueryRow(context.Background(), `SELECT name FROM tenants WHERE id=$1`, tenant).Scan(&company)
	e.expect(e.do("DELETE", "/api/tenant", owner, map[string]any{"password": "incorrecta-123", "confirm": company}), 401)
	e.expect(e.do("DELETE", "/api/tenant", owner, map[string]any{"password": pw, "confirm": strings.ToUpper(company)}), 204)

	var left int
	for _, tbl := range []string{"tenants", "users", "contacts", "audit_log", "consents", "refresh_tokens"} {
		col := "tenant_id"
		if tbl == "tenants" {
			col = "id"
		}
		_ = e.pool.QueryRow(context.Background(), fmt.Sprintf(`SELECT count(*) FROM %s WHERE %s=$1`, tbl, col), tenant).Scan(&left)
		if left != 0 {
			t.Fatalf("quedaron %d filas en %s tras eliminar la empresa", left, tbl)
		}
	}
	e.expect(e.loginRaw(email, pw), 401)
}

func TestDemoTenantCannotBeDeleted(t *testing.T) {
	e := setup(t, func(c *config.Config) { c.DemoMode = true })
	purgeDemo := func() {
		_, _ = e.pool.Exec(context.Background(), `BEGIN; SET LOCAL orbita.audit_purge='on'; DELETE FROM tenants WHERE id IN (SELECT tenant_id FROM users WHERE email='demo@orbita.dev'); COMMIT;`)
	}
	purgeDemo()
	t.Cleanup(purgeDemo)
	r := e.expect(e.do("POST", "/api/auth/signup", "", map[string]any{"company": "Demo", "name": "Demo", "email": "demo@orbita.dev",
		"password": "tornillo-azul-77", "accept_terms": true, "accept_privacy": true}), 201).obj()
	e.expect(e.do("DELETE", "/api/tenant", r["access_token"].(string), map[string]any{"password": "tornillo-azul-77", "confirm": "Demo"}), 403)
}

func TestAuditRetentionPurgesOnlyOldEvents(t *testing.T) {
	e := setup(t)
	e.newTenant()
	ctx := context.Background()
	var before int
	_ = e.pool.QueryRow(ctx, `SELECT count(*) FROM audit_log`).Scan(&before)
	n, err := identity.PurgeAudit(ctx, e.pool, 30, time.Now())
	if err != nil {
		t.Fatal(err)
	}
	if n != 0 {
		t.Fatalf("no debía purgar eventos recientes, purgó %d", n)
	}
	if n, err = identity.PurgeAudit(ctx, e.pool, 1, time.Now().AddDate(0, 0, 2)); err != nil || n == 0 {
		t.Fatalf("debía purgar eventos vencidos: n=%d err=%v", n, err)
	}
	// Fuera de la purga, la bitácora sigue siendo de solo inserción.
	e.newTenant()
	if _, err := e.pool.Exec(ctx, `DELETE FROM audit_log`); err == nil {
		t.Fatal("DELETE directo debe seguir bloqueado")
	}
}

func (e *env) loginFrom(email, password, header, ip string) int {
	var buf bytes.Buffer
	_ = json.NewEncoder(&buf).Encode(map[string]string{"email": email, "password": password})
	req := httptest.NewRequest("POST", "/api/auth/login", &buf)
	req.RemoteAddr = "10.29.114.118:5555" // proxy interno, como en Render
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("X-Forwarded-For", ip+", 10.29.114.118")
	if header != "" {
		req.Header.Set(header, ip)
	}
	rec := httptest.NewRecorder()
	e.h.ServeHTTP(rec, req)
	return rec.Code
}

// En Render la IP real llega en True-Client-IP (la fija Cloudflare); sin esto
// todos los visitantes se registraban con la IP del proxy interno.
func TestClientIPHeaderFromPlatformIsUsed(t *testing.T) {
	e := setup(t, func(c *config.Config) { c.TrustProxy = true; c.ClientIPHeader = "True-Client-IP" })
	email, _ := e.signupUser()
	if code := e.loginFrom(email, pw, "True-Client-IP", "203.0.113.50"); code != 200 {
		t.Fatalf("login: %d", code)
	}
	var ip string
	if err := e.pool.QueryRow(context.Background(), `SELECT host(a.ip) FROM audit_log a JOIN users u ON u.id=a.user_id
		WHERE lower(u.email)=$1 AND a.action='login_success' ORDER BY a.created_at DESC LIMIT 1`, email).Scan(&ip); err != nil {
		t.Fatal(err)
	}
	if ip != "203.0.113.50" {
		t.Fatalf("debía registrarse la IP del visitante, quedó %s", ip)
	}
}

func TestDemoVisitsAreCountedAnonymously(t *testing.T) {
	e := setup(t, func(c *config.Config) { c.DemoMode = true; c.ClientIPHeader = "True-Client-IP" })
	ctx := context.Background()
	purge := func() {
		_, _ = e.pool.Exec(ctx, `BEGIN; SET LOCAL orbita.audit_purge='on'; DELETE FROM tenants WHERE id IN (SELECT tenant_id FROM users WHERE email='demo@orbita.dev'); COMMIT;`)
		_, _ = e.pool.Exec(ctx, `DELETE FROM demo_visits; DELETE FROM demo_visitors`)
	}
	purge()
	t.Cleanup(purge)
	e.expect(e.do("POST", "/api/auth/signup", "", map[string]any{"company": "Demo", "name": "Demo", "email": "demo@orbita.dev",
		"password": "tornillo-azul-77", "accept_terms": true, "accept_privacy": true}), 201)
	other, _ := e.signupUser()

	for _, ip := range []string{"203.0.113.1", "203.0.113.1", "203.0.113.2"} {
		if code := e.loginFrom("demo@orbita.dev", "tornillo-azul-77", "True-Client-IP", ip); code != 200 {
			t.Fatalf("login demo: %d", code)
		}
	}
	e.loginFrom(other, pw, "True-Client-IP", "203.0.113.3")                           // otra cuenta: no cuenta
	e.loginFrom("demo@orbita.dev", "incorrecta-123", "True-Client-IP", "203.0.113.4") // fallido: no cuenta

	stats := e.expect(e.do("GET", "/api/demo/stats", "", nil), 200).obj() // público
	days := stats["days"].([]any)
	if len(days) != 1 {
		t.Fatalf("un solo día con visitas: %v", stats)
	}
	d := days[0].(map[string]any)
	if d["logins"] != float64(3) || d["visitors"] != float64(2) {
		t.Fatalf("3 entradas de 2 personas, obtuve %v", d)
	}
	// Aperturas de la pantalla de inicio: se cuentan aparte de las entradas.
	for _, ip := range []string{"203.0.113.1", "203.0.113.1", "203.0.113.5"} {
		req := httptest.NewRequest("POST", "/api/demo/visit", nil)
		req.RemoteAddr = "10.29.114.118:5555"
		req.Header.Set("True-Client-IP", ip)
		rec := httptest.NewRecorder()
		e.h.ServeHTTP(rec, req)
		if rec.Code != http.StatusNoContent {
			t.Fatalf("apertura de la demo: %d %s", rec.Code, rec.Body.String())
		}
	}
	stats = e.expect(e.do("GET", "/api/demo/stats", "", nil), 200).obj()
	d = stats["days"].([]any)[0].(map[string]any)
	if d["opens"] != float64(3) || d["open_visitors"] != float64(2) || d["logins"] != float64(3) || d["visitors"] != float64(2) {
		t.Fatalf("3 aperturas de 2 personas sin tocar las entradas, obtuve %v", d)
	}
	if stats["opens"] != float64(3) {
		t.Fatalf("total de aperturas: %v", stats["opens"])
	}

	var raw int
	_ = e.pool.QueryRow(ctx, `SELECT count(*) FROM demo_visitors WHERE position('203.0.113'::bytea in visitor) > 0`).Scan(&raw)
	if raw != 0 {
		t.Fatal("la huella no debe contener la IP")
	}
}

func TestDemoStatsOnlyInDemoMode(t *testing.T) {
	e := setup(t)
	e.expect(e.do("GET", "/api/demo/stats", "", nil), 404)
	e.expect(e.do("POST", "/api/demo/visit", "", nil), 404)
}
