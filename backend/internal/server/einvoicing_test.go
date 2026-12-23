package server_test

import (
	"context"
	"errors"
	"fmt"
	"log/slog"
	"net/http"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/mock"
	"github.com/stretchr/testify/require"

	"orbita/internal/modules/einvoicing"
	"orbita/internal/server"
)

// Clave técnica pública del set de pruebas de habilitación de la DIAN.
const testTechKey = "fc8eac422eba16e22ffd8c6f94b3f40a6e38162c"

func fiscalProfile() map[string]any {
	return map[string]any{"nit": "800197268", "dv": "4", "legal_name": "Empresa de Pruebas S.A.S.", "person_type": 1,
		"tax_level_codes": "O-13;O-15", "address": "Cra 43A # 1-50", "city": "Medellín", "city_code": "05001",
		"department": "Antioquia", "department_code": "05", "email": "facturas@pruebas.example", "environment": "test"}
}

func resolution(from, to int64) map[string]any {
	return map[string]any{"resolution_number": "18760000001", "prefix": "SETP", "from_number": from, "to_number": to,
		"valid_from": "2019-01-19", "valid_to": "2030-01-19", "technical_key": testTechKey}
}

// einvoiceReady deja a la empresa lista para emitir: datos fiscales y resolución.
func (e *env) einvoiceReady(tok string, from, to int64) {
	e.expect(e.do("PUT", "/api/einvoicing/profile", tok, fiscalProfile()), 200)
	e.expect(e.do("POST", "/api/einvoicing/resolutions", tok, resolution(from, to)), 201)
}

// invoice crea un pedido con una línea y lo factura; devuelve el ID de la factura.
func (e *env) invoice(tok, customer string) string {
	prod := e.product(tok, fmt.Sprintf("FE-%d", counter.Add(1)), 1_000_000, 100)
	order := e.expect(e.do("POST", "/api/documents", tok, map[string]any{"kind": "order", "contact_id": customer,
		"lines": []map[string]any{{"product_id": prod, "qty": 2, "discount_pct": 10}}}), 201).obj()
	return e.expect(e.do("POST", "/api/documents/"+order["id"].(string)+"/convert", tok, map[string]any{"due_days": 30}), 201).obj()["id"].(string)
}

func (e *env) customer(tok, name, taxID string) string {
	return e.expect(e.do("POST", "/api/contacts", tok, map[string]any{"kind": "company", "name": name, "tax_id": taxID}), 201).obj()["id"].(string)
}

// withProvider reconstruye el handler con un proveedor de facturación propio.
func (e *env) withProvider(p einvoicing.Provider) {
	e.h = server.New(e.cfg, e.pool, slog.New(slog.NewTextHandler(logOut(), nil))).WithEInvoiceProvider(p).Handler()
}

func TestEInvoiceFlow(t *testing.T) {
	e := setup(t)
	tok := e.newTenant()
	cust := e.customer(tok, "Cliente con NIT", "860034313-7")
	inv := e.invoice(tok, cust)

	s := e.expect(e.do("GET", "/api/einvoicing", tok, nil), 200).obj()
	assert.Nil(t, s["profile"])
	assert.Equal(t, "none", s["provider"])
	assert.Equal(t, false, s["provider_configured"])

	// Sin datos fiscales ni resolución no se emite.
	e.expect(e.do("POST", "/api/documents/"+inv+"/einvoice", tok, nil), 409)
	bad := fiscalProfile()
	bad["dv"] = "5"
	e.expect(e.do("PUT", "/api/einvoicing/profile", tok, bad), 400)
	e.expect(e.do("PUT", "/api/einvoicing/profile", tok, fiscalProfile()), 200)
	e.expect(e.do("POST", "/api/documents/"+inv+"/einvoice", tok, nil), 409)
	s = e.expect(e.do("POST", "/api/einvoicing/resolutions", tok, resolution(990000000, 995000000)), 201).obj()
	assert.NotContains(t, s, "technical_key")

	// Emitir: número de la resolución, CUFE reproducible y XML.
	r := e.expect(e.do("POST", "/api/documents/"+inv+"/einvoice", tok, nil), 201)
	assert.NotContains(t, string(r.body), testTechKey, "la clave técnica nunca sale por la API")
	ei := r.obj()
	assert.Equal(t, "SETP990000000", ei["number"])
	assert.Equal(t, "generated", ei["status"])
	assert.Equal(t, "test", ei["environment"])
	assert.Equal(t, "none", ei["provider"])
	issued, err := time.Parse(time.RFC3339Nano, ei["issued_at"].(string))
	require.NoError(t, err)
	// 2 × 1.000.000 con 10 % de descuento = 1.800.000; IVA 19 % = 342.000.
	want := einvoicing.Cufe(einvoicing.CufeInput{Number: "SETP990000000", IssuedAt: issued, Subtotal: "1800000.00", IVA: "342000.00",
		Total: "2142000.00", IssuerNIT: "800197268", BuyerID: "860034313", TechKey: testTechKey, Environment: "test"})
	assert.Equal(t, want, ei["cufe"])
	assert.Equal(t, "https://catalogo-vpfe-hab.dian.gov.co/document/searchqr?documentkey="+want, ei["qr_url"])
	assert.Equal(t, "Empresa de Pruebas S.A.S.", ei["issuer"].(map[string]any)["legal_name"])

	// Idempotente: repetir devuelve la misma, sin gastar otro número.
	again := e.expect(e.do("POST", "/api/documents/"+inv+"/einvoice", tok, nil), 200).obj()
	assert.Equal(t, ei["number"], again["number"])
	assert.Equal(t, ei["cufe"], again["cufe"])

	doc := e.expect(e.do("GET", "/api/documents/"+inv, tok, nil), 200).obj()
	assert.Equal(t, want, doc["einvoice"].(map[string]any)["cufe"])

	x := e.expect(e.do("GET", "/api/documents/"+inv+"/einvoice/xml", tok, nil), 200).obj()
	assert.Equal(t, "factura-SETP990000000.xml", x["filename"])
	assert.Contains(t, x["content"], "<cbc:UUID schemeID=\"2\" schemeName=\"CUFE-SHA384\">"+want+"</cbc:UUID>")
	assert.Contains(t, x["content"], `schemeID="7" schemeName="31">860034313</cbc:CompanyID>`)

	// Una factura electrónica no se anula y sin proveedor no se transmite.
	e.expect(e.do("POST", "/api/documents/"+inv+"/cancel", tok, nil), 409)
	e.expect(e.do("POST", "/api/documents/"+inv+"/einvoice/send", tok, nil), 409)

	res := e.expect(e.do("GET", "/api/einvoicing", tok, nil), 200).obj()["resolutions"].([]any)[0].(map[string]any)
	assert.EqualValues(t, 990000001, res["next_number"])

	// La clave técnica queda cifrada en la base.
	var sealed []byte
	require.NoError(t, e.pool.QueryRow(context.Background(), `SELECT technical_key FROM billing_resolutions WHERE id=$1`, res["id"]).Scan(&sealed))
	assert.NotContains(t, string(sealed), testTechKey)

	// Un pedido no es factura.
	order := e.expect(e.do("GET", "/api/documents?kind=order", tok, nil), 200).list()[0]
	e.expect(e.do("POST", "/api/documents/"+order["id"].(string)+"/einvoice", tok, nil), 409)
}

func TestEInvoiceNumberingIsConsecutiveAndBounded(t *testing.T) {
	e := setup(t)
	tok := e.newTenant()
	e.einvoiceReady(tok, 1, 3)
	good := e.customer(tok, "Cliente bueno", "800197268")
	badDV := e.customer(tok, "Cliente con DV errado", "800197268-5")

	// Un error de datos no gasta número: la transacción se revierte.
	e.expect(e.do("POST", "/api/documents/"+e.invoice(tok, badDV)+"/einvoice", tok, nil), 400)

	var got []string
	for range 3 {
		got = append(got, e.expect(e.do("POST", "/api/documents/"+e.invoice(tok, good)+"/einvoice", tok, nil), 201).obj()["number"].(string))
	}
	assert.Equal(t, []string{"SETP1", "SETP2", "SETP3"}, got)

	r := e.expect(e.do("POST", "/api/documents/"+e.invoice(tok, good)+"/einvoice", tok, nil), 409)
	assert.Contains(t, string(r.body), "agotó")
	state := e.expect(e.do("GET", "/api/einvoicing", tok, nil), 200).obj()["resolutions"].([]any)[0].(map[string]any)["state"].(map[string]any)
	assert.Equal(t, true, state["exhausted"])

	// Una resolución nueva activa reemplaza a la anterior.
	e.expect(e.do("POST", "/api/einvoicing/resolutions", tok, resolution(10, 20)), 201)
	assert.Equal(t, "SETP10", e.expect(e.do("POST", "/api/documents/"+e.invoice(tok, good)+"/einvoice", tok, nil), 201).obj()["number"])
}

func TestEInvoiceConcurrentEmissionsGetDistinctNumbers(t *testing.T) {
	e := setup(t)
	tok := e.newTenant()
	e.einvoiceReady(tok, 100, 199)
	cust := e.customer(tok, "Cliente", "")
	const n = 6
	ids := make([]string, n)
	for i := range ids {
		ids[i] = e.invoice(tok, cust)
	}
	numbers := make(chan string, n)
	var wg sync.WaitGroup
	for _, id := range ids {
		wg.Go(func() {
			r := e.do("POST", "/api/documents/"+id+"/einvoice", tok, nil)
			if r.code == http.StatusCreated {
				numbers <- r.obj()["number"].(string)
			}
		})
	}
	wg.Wait()
	close(numbers)
	seen := map[string]bool{}
	for num := range numbers {
		assert.False(t, seen[num], "número repetido %s", num)
		seen[num] = true
	}
	assert.Len(t, seen, n)
	for i := range n {
		assert.True(t, seen[fmt.Sprintf("SETP%d", 100+i)], "falta SETP%d: la numeración no debe dejar huecos", 100+i)
	}
}

func TestEInvoicingIsIsolatedAndRoleChecked(t *testing.T) {
	e := setup(t)
	a, b := e.newTenant(), e.newTenant()
	e.einvoiceReady(a, 1, 50)
	inv := e.invoice(a, e.customer(a, "Cliente A", ""))
	e.expect(e.do("POST", "/api/documents/"+inv+"/einvoice", a, nil), 201)
	resID := e.expect(e.do("GET", "/api/einvoicing", a, nil), 200).obj()["resolutions"].([]any)[0].(map[string]any)["id"].(string)

	e.expect(e.do("GET", "/api/documents/"+inv+"/einvoice", b, nil), 404)
	e.expect(e.do("GET", "/api/documents/"+inv+"/einvoice/xml", b, nil), 404)
	e.expect(e.do("POST", "/api/documents/"+inv+"/einvoice", b, nil), 404)
	e.expect(e.do("PATCH", "/api/einvoicing/resolutions/"+resID, b, map[string]any{"active": false}), 404)
	assert.Empty(t, e.expect(e.do("GET", "/api/einvoicing", b, nil), 200).obj()["resolutions"])

	// Ventas emite pero no configura; solo lectura no emite.
	email := fmt.Sprintf("vendedor-fe%d@test.dev", time.Now().UnixNano())
	e.expect(e.do("POST", "/api/users", a, map[string]any{"name": "Vende", "email": email, "password": "clave-segura-123", "role": "sales"}), 201)
	sales := e.login(email)["access_token"].(string)
	e.expect(e.do("GET", "/api/einvoicing", sales, nil), 403)
	e.expect(e.do("PUT", "/api/einvoicing/profile", sales, fiscalProfile()), 403)
	e.expect(e.do("POST", "/api/documents/"+e.invoice(a, e.customer(a, "Otro", ""))+"/einvoice", sales, nil), 201)
	e.expect(e.do("GET", "/api/documents/"+inv+"/einvoice", sales, nil), 200)

	email = fmt.Sprintf("lector-fe%d@test.dev", time.Now().UnixNano())
	e.expect(e.do("POST", "/api/users", a, map[string]any{"name": "Lee", "email": email, "password": "clave-segura-123", "role": "viewer"}), 201)
	viewer := e.login(email)["access_token"].(string)
	e.expect(e.do("POST", "/api/documents/"+e.invoice(a, e.customer(a, "Tercero", ""))+"/einvoice", viewer, nil), 403)

	// Desactivar la resolución impide emitir.
	e.expect(e.do("PATCH", "/api/einvoicing/resolutions/"+resID, a, map[string]any{"active": false}), 200)
	e.expect(e.do("POST", "/api/documents/"+e.invoice(a, e.customer(a, "Cuarto", ""))+"/einvoice", a, nil), 409)
}

func TestDeleteTenantWithEInvoices(t *testing.T) {
	e := setup(t)
	email, owner := e.signupUser()
	e.einvoiceReady(owner, 1, 10)
	e.expect(e.do("POST", "/api/documents/"+e.invoice(owner, e.customer(owner, "Cliente", ""))+"/einvoice", owner, nil), 201)
	var tenant, company string
	require.NoError(t, e.pool.QueryRow(context.Background(), `SELECT t.id, t.name FROM users u JOIN tenants t ON t.id=u.tenant_id
		WHERE lower(u.email)=$1`, email).Scan(&tenant, &company))
	e.expect(e.do("DELETE", "/api/tenant", owner, map[string]any{"password": pw, "confirm": company}), 204)
	var left int
	require.NoError(t, e.pool.QueryRow(context.Background(), `SELECT (SELECT count(*) FROM einvoices WHERE tenant_id=$1)
		+ (SELECT count(*) FROM billing_resolutions WHERE tenant_id=$1) + (SELECT count(*) FROM einvoice_profiles WHERE tenant_id=$1)`,
		tenant).Scan(&left))
	assert.Zero(t, left)
}

// fakeProvider es un proveedor tecnológico simulado con testify/mock.
type fakeProvider struct{ mock.Mock }

func (f *fakeProvider) Name() string { return "fake" }

func (f *fakeProvider) Send(ctx context.Context, s einvoicing.Submission) (einvoicing.Receipt, error) {
	args := f.Called(s.Number, s.CUFE, s.Environment)
	return args.Get(0).(einvoicing.Receipt), args.Error(1)
}

func TestEInvoiceIsTransmittedThroughTheProvider(t *testing.T) {
	e := setup(t)
	fake := &fakeProvider{}
	e.withProvider(fake)
	tok := e.newTenant()
	e.einvoiceReady(tok, 1, 10)
	cust := e.customer(tok, "Cliente", "")
	assert.Equal(t, true, e.expect(e.do("GET", "/api/einvoicing", tok, nil), 200).obj()["provider_configured"])

	// Aceptada a la primera; el XML que recibe el proveedor lleva el mismo CUFE.
	fake.On("Send", "SETP1", mock.MatchedBy(func(c string) bool { return len(c) == 96 }), "test").
		Return(einvoicing.Receipt{Status: "accepted", Reference: "track-1", Message: "Procesado correctamente"}, nil).Once()
	ok := e.expect(e.do("POST", "/api/documents/"+e.invoice(tok, cust)+"/einvoice", tok, nil), 201).obj()
	assert.Equal(t, "accepted", ok["status"])
	assert.Equal(t, "track-1", ok["provider_ref"])
	assert.Equal(t, "fake", ok["provider"])

	// El proveedor falla: queda generada, con aviso, y se reintenta sin cambiar número ni CUFE.
	fake.On("Send", "SETP2", mock.Anything, "test").Return(einvoicing.Receipt{}, errors.New("timeout")).Once()
	inv := e.invoice(tok, cust)
	failed := e.expect(e.do("POST", "/api/documents/"+inv+"/einvoice", tok, nil), 201).obj()
	assert.Equal(t, "generated", failed["status"])
	assert.True(t, strings.Contains(failed["message"].(string), "reintenta"))

	fake.On("Send", "SETP2", failed["cufe"], "test").Return(einvoicing.Receipt{Status: "rejected", Message: "FAD06: dirección"}, nil).Once()
	rej := e.expect(e.do("POST", "/api/documents/"+inv+"/einvoice/send", tok, nil), 200).obj()
	assert.Equal(t, "rejected", rej["status"])
	assert.Equal(t, failed["cufe"], rej["cufe"])

	fake.On("Send", "SETP2", failed["cufe"], "test").Return(einvoicing.Receipt{Status: "accepted"}, nil).Once()
	assert.Equal(t, "accepted", e.expect(e.do("POST", "/api/documents/"+inv+"/einvoice/send", tok, nil), 200).obj()["status"])
	e.expect(e.do("POST", "/api/documents/"+inv+"/einvoice/send", tok, nil), 409) // ya aceptada
	fake.AssertExpectations(t)
}
