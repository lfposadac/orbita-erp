package server_test

import (
	"context"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"orbita/internal/modules/einvoicing"
)

// PIN del software de pruebas (el CUDE lo usa en lugar de la clave técnica).
const testSoftwarePIN = "12345"

// creditNoteOf acredita qty unidades de la primera línea de la factura.
func (e *env) creditNoteOf(tok, invID string, qty float64) string {
	inv := e.expect(e.do("GET", "/api/documents/"+invID, tok, nil), 200).obj()
	return e.expect(e.do("POST", "/api/documents/"+invID+"/credit-notes", tok, map[string]any{
		"reason": "Devolución de un equipo", "lines": []map[string]any{{"line_id": lineID(inv, 0), "qty": qty}}}), 201).obj()["id"].(string)
}

func TestElectronicCreditNoteReferencesTheElectronicInvoice(t *testing.T) {
	e := setup(t)
	tok := e.newTenant()
	e.einvoiceReady(tok, 990000000, 995000000)
	cust := e.customer(tok, "Cliente con NIT", "860034313-7")
	inv := e.invoice(tok, cust) // 2 × 1.000.000 − 10 % + IVA = 2.142.000
	fe := e.expect(e.do("POST", "/api/documents/"+inv+"/einvoice", tok, nil), 201).obj()

	// Sin PIN del software no hay CUDE.
	nc := e.creditNoteOf(tok, inv, 1)
	e.expect(e.do("POST", "/api/documents/"+nc+"/einvoice", tok, nil), 409)
	prof := fiscalProfile()
	prof["software_pin"] = testSoftwarePIN
	s := e.expect(e.do("PUT", "/api/einvoicing/profile", tok, prof), 200)
	assert.NotContains(t, string(s.body), testSoftwarePIN, "el PIN nunca sale por la API")
	assert.Equal(t, true, s.obj()["profile"].(map[string]any)["software_pin_set"])
	// Guardar los datos sin PIN conserva el que había.
	e.expect(e.do("PUT", "/api/einvoicing/profile", tok, fiscalProfile()), 200)

	// Concepto fuera de la tabla de la DIAN.
	e.expect(e.do("POST", "/api/documents/"+nc+"/einvoice", tok, map[string]any{"concept": 9}), 400)

	r := e.expect(e.do("POST", "/api/documents/"+nc+"/einvoice", tok, nil), 201)
	assert.NotContains(t, string(r.body), testSoftwarePIN)
	note := r.obj()
	assert.Equal(t, "credit_note", note["doc_type"])
	assert.Equal(t, "NC1", note["number"])
	assert.Nil(t, note["resolution"])
	corr := note["correction"].(map[string]any)
	assert.EqualValues(t, 1, corr["concept"], "una parte de la factura: devolución parcial")
	assert.Equal(t, fe["number"], corr["invoice_number"])
	assert.Equal(t, fe["cufe"], corr["invoice_cufe"])

	issued, err := time.Parse(time.RFC3339Nano, note["issued_at"].(string))
	require.NoError(t, err)
	// Una unidad: 1.000.000 − 10 % = 900.000; IVA 171.000.
	want := einvoicing.Cude(einvoicing.CufeInput{Number: "NC1", IssuedAt: issued, Subtotal: "900000.00", IVA: "171000.00",
		Total: "1071000.00", IssuerNIT: "800197268", BuyerID: "860034313", Environment: "test"}, testSoftwarePIN)
	assert.Equal(t, want, note["cufe"])

	// La nota muestra su documento electrónico, como la factura.
	doc := e.expect(e.do("GET", "/api/documents/"+nc, tok, nil), 200).obj()
	assert.Equal(t, "NC1", doc["einvoice"].(map[string]any)["number"])

	// Idempotente, y el XML referencia la factura.
	assert.Equal(t, want, e.expect(e.do("POST", "/api/documents/"+nc+"/einvoice", tok, nil), 200).obj()["cufe"])
	x := e.expect(e.do("GET", "/api/documents/"+nc+"/einvoice/xml", tok, nil), 200).obj()
	assert.Equal(t, "nota-credito-NC1.xml", x["filename"])
	assert.Contains(t, x["content"], `<cbc:UUID schemeID="2" schemeName="CUDE-SHA384">`+want+`</cbc:UUID>`)
	assert.Contains(t, x["content"], `<cbc:UUID schemeName="CUFE-SHA384">`+fe["cufe"].(string)+`</cbc:UUID>`)

	// La siguiente nota acredita el resto: anulación, con el número siguiente.
	rest := e.creditNoteOf(tok, inv, 1)
	all := e.expect(e.do("POST", "/api/documents/"+rest+"/einvoice", tok, map[string]any{"concept": 2}), 201).obj()
	assert.Equal(t, "NC2", all["number"])
	assert.EqualValues(t, 2, all["correction"].(map[string]any)["concept"])

	// El PIN queda cifrado en la base.
	var sealed []byte
	require.NoError(t, e.pool.QueryRow(context.Background(), `SELECT software_pin FROM einvoice_profiles p JOIN einvoices e
		ON e.tenant_id=p.tenant_id WHERE e.cufe=$1`, want).Scan(&sealed))
	assert.NotContains(t, string(sealed), testSoftwarePIN)
}

func TestElectronicCreditNoteNeedsAnElectronicInvoice(t *testing.T) {
	e := setup(t)
	tok := e.newTenant()
	e.einvoiceReady(tok, 1, 10)
	prof := fiscalProfile()
	prof["software_pin"] = testSoftwarePIN
	e.expect(e.do("PUT", "/api/einvoicing/profile", tok, prof), 200)

	// La factura no es electrónica: la nota tampoco puede serlo.
	inv := e.invoice(tok, e.customer(tok, "Cliente", ""))
	nc := e.creditNoteOf(tok, inv, 1)
	e.expect(e.do("POST", "/api/documents/"+nc+"/einvoice", tok, nil), 409)

	// Una factura electrónica de pruebas no se corrige en producción.
	e.expect(e.do("POST", "/api/documents/"+inv+"/einvoice", tok, nil), 201)
	prod := fiscalProfile()
	prod["environment"] = "production"
	e.expect(e.do("PUT", "/api/einvoicing/profile", tok, prod), 200)
	e.expect(e.do("POST", "/api/documents/"+nc+"/einvoice", tok, nil), 409)
}

func TestElectronicCreditNotesAreIsolated(t *testing.T) {
	e := setup(t)
	a, b := e.newTenant(), e.newTenant()
	for _, tok := range []string{a, b} {
		e.einvoiceReady(tok, 1, 10)
		prof := fiscalProfile()
		prof["software_pin"] = testSoftwarePIN
		e.expect(e.do("PUT", "/api/einvoicing/profile", tok, prof), 200)
	}
	inv := e.invoice(a, e.customer(a, "Cliente A", ""))
	e.expect(e.do("POST", "/api/documents/"+inv+"/einvoice", a, nil), 201)
	nc := e.creditNoteOf(a, inv, 1)

	// B no emite, no ve ni descarga la nota de A.
	e.expect(e.do("POST", "/api/documents/"+nc+"/einvoice", b, nil), 404)
	e.expect(e.do("POST", "/api/documents/"+nc+"/einvoice", a, nil), 201)
	e.expect(e.do("GET", "/api/documents/"+nc+"/einvoice", b, nil), 404)
	e.expect(e.do("GET", "/api/documents/"+nc+"/einvoice/xml", b, nil), 404)

	// Cada empresa numera sus notas por su lado.
	invB := e.invoice(b, e.customer(b, "Cliente B", ""))
	e.expect(e.do("POST", "/api/documents/"+invB+"/einvoice", b, nil), 201)
	assert.Equal(t, "NC1", e.expect(e.do("POST", "/api/documents/"+e.creditNoteOf(b, invB, 1)+"/einvoice", b, nil), 201).obj()["number"])
}
