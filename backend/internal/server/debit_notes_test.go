package server_test

import (
	"fmt"
	"net/http"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"orbita/internal/modules/einvoicing"
)

// debitNoteOf cobra intereses sobre una factura: una línea sin IVA.
func (e *env) debitNoteOf(tok, invID string, amount float64) map[string]any {
	return e.expect(e.do("POST", "/api/documents/"+invID+"/debit-notes", tok, map[string]any{
		"reason": "Intereses de mora de 30 días",
		"lines":  []map[string]any{{"description": "Intereses de mora", "qty": 1, "unit_price": amount, "tax_rate": 0}},
	}), 201).obj()
}

func TestDebitNoteIsItsOwnReceivable(t *testing.T) {
	e := setup(t)
	tok := e.newTenant()
	cust := e.contact(tok, "Cliente ND")
	inv := e.invoiceOf(tok, cust, e.product(tok, "ND-1", 1000, 10), 2) // 2 × 1000 + IVA = 2380
	invID := inv["id"].(string)
	receivable := func() float64 {
		return e.expect(e.do("GET", "/api/dashboard", tok, nil), 200).obj()["kpis"].(map[string]any)["receivable"].(float64)
	}
	assert.EqualValues(t, 2380, receivable())

	// Motivo obligatorio y líneas válidas, como en cualquier documento.
	e.expect(e.do("POST", "/api/documents/"+invID+"/debit-notes", tok, map[string]any{"reason": "", "lines": []map[string]any{
		{"description": "Intereses", "qty": 1, "unit_price": 10}}}), 400)
	e.expect(e.do("POST", "/api/documents/"+invID+"/debit-notes", tok, map[string]any{"reason": "Intereses de mora", "lines": []map[string]any{}}), 400)

	nd := e.debitNoteOf(tok, invID, 50)
	assert.Equal(t, "debit_note", nd["kind"])
	assert.Equal(t, "ND-00001", nd["number"])
	assert.Equal(t, "issued", nd["status"])
	assert.Equal(t, invID, nd["source_id"])
	assert.EqualValues(t, 50, nd["total"])
	assert.EqualValues(t, 50, nd["balance"])
	assert.NotEmpty(t, nd["due_date"], "vence con el plazo de la factura")

	// La factura no cambia; lo por cobrar sube con la nota.
	again := e.expect(e.do("GET", "/api/documents/"+invID, tok, nil), 200).obj()
	assert.EqualValues(t, 2380, again["balance"])
	assert.EqualValues(t, 2430, receivable())

	// La nota recibe pagos como una factura y no se paga de más.
	ndID := nd["id"].(string)
	e.expect(e.do("POST", "/api/documents/"+ndID+"/payments", tok, map[string]any{"amount": 60}), 400)
	paid := e.expect(e.do("POST", "/api/documents/"+ndID+"/payments", tok, map[string]any{"amount": 50}), 201).obj()
	assert.Equal(t, "paid", paid["status"])
	assert.EqualValues(t, 2380, receivable())

	// Las ventas del periodo la suman; una factura anulada no admite notas débito.
	other := e.invoiceOf(tok, cust, e.product(tok, "ND-2", 100, 10), 1)
	e.expect(e.do("POST", "/api/documents/"+other["id"].(string)+"/cancel", tok, nil), 200)
	e.expect(e.do("POST", "/api/documents/"+other["id"].(string)+"/debit-notes", tok, map[string]any{"reason": "Intereses de mora",
		"lines": []map[string]any{{"description": "Intereses", "qty": 1, "unit_price": 10}}}), 409)
	// Ni un pedido ni una nota débito reciben notas débito.
	e.expect(e.do("POST", "/api/documents/"+ndID+"/debit-notes", tok, map[string]any{"reason": "Intereses de mora",
		"lines": []map[string]any{{"description": "Intereses", "qty": 1, "unit_price": 10}}}), 409)
	assert.Len(t, e.expect(e.do("GET", "/api/documents?kind=debit_note", tok, nil), 200).list(), 1)
}

func TestDebitNotesAreIsolatedAndNeedWriteAccess(t *testing.T) {
	e := setup(t)
	a, b := e.newTenant(), e.newTenant()
	inv := e.invoiceOf(a, e.contact(a, "Cliente de A"), e.product(a, "ND-A", 100, 5), 2)
	body := map[string]any{"reason": "Gastos de envío", "lines": []map[string]any{{"description": "Flete", "qty": 1, "unit_price": 20}}}

	e.expect(e.do("POST", "/api/documents/"+inv["id"].(string)+"/debit-notes", b, body), 404)
	// Un producto de otra empresa no entra en la nota (IDOR).
	invB := e.invoiceOf(b, e.contact(b, "Cliente de B"), e.product(b, "ND-B", 100, 5), 2)
	prodA := inv["lines"].([]any)[0].(map[string]any)["product_id"].(string)
	e.expect(e.do("POST", "/api/documents/"+invB["id"].(string)+"/debit-notes", b, map[string]any{"reason": "Mayor valor",
		"lines": []map[string]any{{"product_id": prodA, "qty": 1}}}), 400)

	email := fmt.Sprintf("lector%d@test.dev", time.Now().UnixNano())
	e.expect(e.do("POST", "/api/users", a, map[string]any{"name": "Lector", "email": email, "password": "clave-segura-123", "role": "viewer"}), 201)
	viewer := e.expect(e.do("POST", "/api/auth/login", "", map[string]any{"email": email, "password": "clave-segura-123"}), 200).obj()["access_token"].(string)
	e.expect(e.do("POST", "/api/documents/"+inv["id"].(string)+"/debit-notes", viewer, body), http.StatusForbidden)

	e.expect(e.do("POST", "/api/documents/"+inv["id"].(string)+"/debit-notes", a, body), 201)
	assert.Empty(t, e.expect(e.do("GET", "/api/documents?kind=debit_note", b, nil), 200).list())
}

func TestElectronicDebitNoteReferencesTheElectronicInvoice(t *testing.T) {
	e := setup(t)
	tok := e.newTenant()
	e.einvoiceReady(tok, 990000000, 995000000)
	prof := fiscalProfile()
	prof["software_pin"] = testSoftwarePIN
	prof["debit_note_prefix"] = "nd"
	saved := e.expect(e.do("PUT", "/api/einvoicing/profile", tok, prof), 200).obj()["profile"].(map[string]any)
	assert.Equal(t, "ND", saved["debit_note_prefix"])
	assert.EqualValues(t, 1, saved["debit_note_next"])
	bad := fiscalProfile()
	bad["debit_note_prefix"] = "N-D"
	e.expect(e.do("PUT", "/api/einvoicing/profile", tok, bad), 400)

	inv := e.invoice(tok, e.customer(tok, "Cliente con NIT", "860034313-7"))
	nd := e.debitNoteOf(tok, inv, 50000)["id"].(string)
	// Primero la factura electrónica.
	e.expect(e.do("POST", "/api/documents/"+nd+"/einvoice", tok, nil), 409)
	fe := e.expect(e.do("POST", "/api/documents/"+inv+"/einvoice", tok, nil), 201).obj()

	e.expect(e.do("POST", "/api/documents/"+nd+"/einvoice", tok, map[string]any{"concept": 5}), 400)
	note := e.expect(e.do("POST", "/api/documents/"+nd+"/einvoice", tok, map[string]any{"concept": 1}), 201).obj()
	assert.Equal(t, "debit_note", note["doc_type"])
	assert.Equal(t, "ND1", note["number"])
	corr := note["correction"].(map[string]any)
	assert.EqualValues(t, 1, corr["concept"])
	assert.Equal(t, fe["cufe"], corr["invoice_cufe"])

	issued, err := time.Parse(time.RFC3339Nano, note["issued_at"].(string))
	require.NoError(t, err)
	want := einvoicing.Cude(einvoicing.CufeInput{Number: "ND1", IssuedAt: issued, Subtotal: "50000.00", IVA: "0.00",
		Total: "50000.00", IssuerNIT: "800197268", BuyerID: "860034313", Environment: "test"}, testSoftwarePIN)
	assert.Equal(t, want, note["cufe"])

	x := e.expect(e.do("GET", "/api/documents/"+nd+"/einvoice/xml", tok, nil), 200).obj()
	assert.Equal(t, "nota-debito-ND1.xml", x["filename"])
	assert.Contains(t, x["content"], "<DebitNote ")
	assert.Contains(t, x["content"], "<cbc:CustomizationID>30</cbc:CustomizationID>")
	assert.Contains(t, x["content"], `<cbc:UUID schemeName="CUFE-SHA384">`+fe["cufe"].(string)+`</cbc:UUID>`)

	// La numeración de las notas crédito sigue aparte.
	nc := e.creditNoteOf(tok, inv, 1)
	assert.Equal(t, "NC1", e.expect(e.do("POST", "/api/documents/"+nc+"/einvoice", tok, nil), 201).obj()["number"])
	assert.Equal(t, "ND2", e.expect(e.do("POST", "/api/documents/"+e.debitNoteOf(tok, inv, 1000)["id"].(string)+"/einvoice", tok, nil), 201).obj()["number"])
}
