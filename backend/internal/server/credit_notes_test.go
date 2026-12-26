package server_test

import (
	"fmt"
	"net/http"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// invoice crea un pedido de qty unidades del producto y lo factura.
func (e *env) invoiceOf(tok, cust, prod string, qty float64) map[string]any {
	order := e.expect(e.do("POST", "/api/documents", tok, map[string]any{"kind": "order", "contact_id": cust,
		"lines": []map[string]any{{"product_id": prod, "qty": qty}}}), 201).obj()
	return e.expect(e.do("POST", "/api/documents/"+order["id"].(string)+"/convert", tok, nil), 201).obj()
}

func lineID(doc map[string]any, i int) string {
	return doc["lines"].([]any)[i].(map[string]any)["id"].(string)
}

func (e *env) stockOf(tok, prod string) float64 {
	for _, p := range e.expect(e.do("GET", "/api/products", tok, nil), 200).list() {
		if p["id"] == prod {
			return p["stock"].(float64)
		}
	}
	e.t.Fatal("producto no encontrado")
	return 0
}

func TestCreditNoteReturnsGoodsAndReducesTheBalance(t *testing.T) {
	e := setup(t)
	tok := e.newTenant()
	cust := e.contact(tok, "Cliente NC")
	prod := e.product(tok, "NC-1", 1000, 10)

	inv := e.invoiceOf(tok, cust, prod, 4) // 4 × 1000 + IVA 19 % = 4760
	invID := inv["id"].(string)
	require.Equal(t, 6.0, e.stockOf(tok, prod))

	// Devolución de una unidad: 1190, vuelve al inventario.
	nc := e.expect(e.do("POST", "/api/documents/"+invID+"/credit-notes", tok, map[string]any{
		"reason": "Devolución por garantía", "restock": true,
		"lines": []map[string]any{{"line_id": lineID(inv, 0), "qty": 1}}}), 201).obj()
	assert.Equal(t, "credit_note", nc["kind"])
	assert.Equal(t, "NC-00001", nc["number"])
	assert.Equal(t, 1190.0, nc["total"])
	assert.Equal(t, invID, nc["source_id"])
	assert.Equal(t, 7.0, e.stockOf(tok, prod), "la devolución entra al inventario")

	got := e.expect(e.do("GET", "/api/documents/"+invID, tok, nil), 200).obj()
	assert.Equal(t, "partial", got["status"])
	assert.Equal(t, 1190.0, got["credited_total"])
	assert.Equal(t, 3570.0, got["balance"])
	assert.Equal(t, 1.0, got["lines"].([]any)[0].(map[string]any)["credited_qty"])

	// Un pago no puede superar lo que queda tras la nota.
	e.expect(e.do("POST", "/api/documents/"+invID+"/payments", tok, map[string]any{"amount": 3571}), 400)
	paid := e.expect(e.do("POST", "/api/documents/"+invID+"/payments", tok, map[string]any{"amount": 3570}), 201).obj()
	assert.Equal(t, "paid", paid["status"])

	// Una nota sobre una factura pagada deja saldo a favor del cliente; sin
	// devolver mercancía (descuento posterior), el inventario no se mueve.
	e.expect(e.do("POST", "/api/documents/"+invID+"/credit-notes", tok, map[string]any{
		"reason": "Descuento comercial posterior", "lines": []map[string]any{{"line_id": lineID(inv, 0), "qty": 1}}}), 201)
	got = e.expect(e.do("GET", "/api/documents/"+invID, tok, nil), 200).obj()
	assert.Equal(t, "paid", got["status"])
	assert.Equal(t, -1190.0, got["balance"], "saldo a favor del cliente")
	assert.Equal(t, 7.0, e.stockOf(tok, prod))

	// No se acredita más de lo facturado, y el total deja la factura acreditada.
	e.expect(e.do("POST", "/api/documents/"+invID+"/credit-notes", tok, map[string]any{
		"reason": "Devolución total", "lines": []map[string]any{{"line_id": lineID(inv, 0), "qty": 3}}}), 400)
	e.expect(e.do("POST", "/api/documents/"+invID+"/credit-notes", tok, map[string]any{
		"reason": "Devolución total", "lines": []map[string]any{{"line_id": lineID(inv, 0), "qty": 2}}}), 201)
	got = e.expect(e.do("GET", "/api/documents/"+invID, tok, nil), 200).obj()
	assert.Equal(t, "credited", got["status"])
	e.expect(e.do("POST", "/api/documents/"+invID+"/credit-notes", tok, map[string]any{
		"reason": "Otra más", "lines": []map[string]any{{"line_id": lineID(inv, 0), "qty": 1}}}), 409)

	// Las ventas del mes son netas: 4760 facturados menos 4760 acreditados.
	dash := e.expect(e.do("GET", "/api/dashboard", tok, nil), 200).obj()
	assert.Equal(t, 0.0, dash["kpis"].(map[string]any)["sales_month"])

	// Una nota crédito no se anula, no se paga ni recibe otra nota.
	ncID := nc["id"].(string)
	e.expect(e.do("POST", "/api/documents/"+ncID+"/cancel", tok, nil), 409)
	e.expect(e.do("POST", "/api/documents/"+ncID+"/payments", tok, map[string]any{"amount": 1}), 409)
	e.expect(e.do("POST", "/api/documents/"+ncID+"/credit-notes", tok, map[string]any{
		"reason": "Nota de nota", "lines": []map[string]any{{"line_id": lineID(nc, 0), "qty": 1}}}), 409)
}

func TestCreditNoteValidation(t *testing.T) {
	e := setup(t)
	tok := e.newTenant()
	cust := e.contact(tok, "Cliente NC")
	prod := e.product(tok, "NC-2", 500, 10)
	inv := e.invoiceOf(tok, cust, prod, 2)
	path := "/api/documents/" + inv["id"].(string) + "/credit-notes"
	line := lineID(inv, 0)

	for name, body := range map[string]map[string]any{
		"sin motivo":     {"reason": " ", "lines": []map[string]any{{"line_id": line, "qty": 1}}},
		"sin líneas":     {"reason": "Devolución", "lines": []map[string]any{}},
		"línea ajena":    {"reason": "Devolución", "lines": []map[string]any{{"line_id": "00000000-0000-0000-0000-000000000000", "qty": 1}}},
		"cantidad cero":  {"reason": "Devolución", "lines": []map[string]any{{"line_id": line, "qty": 0}}},
		"línea repetida": {"reason": "Devolución", "lines": []map[string]any{{"line_id": line, "qty": 1}, {"line_id": line, "qty": 1}}},
	} {
		t.Run(name, func(t *testing.T) { e.expect(e.do("POST", path, tok, body), 400) })
	}

	// Un pedido o una cotización no reciben notas crédito.
	order := e.expect(e.do("POST", "/api/documents", tok, map[string]any{"kind": "order", "contact_id": cust,
		"lines": []map[string]any{{"product_id": prod, "qty": 1}}}), 201).obj()
	e.expect(e.do("POST", "/api/documents/"+order["id"].(string)+"/credit-notes", tok, map[string]any{
		"reason": "Devolución", "lines": []map[string]any{{"line_id": lineID(order, 0), "qty": 1}}}), 409)

	// Una factura anulada tampoco.
	void := e.invoiceOf(tok, cust, prod, 1)
	e.expect(e.do("POST", "/api/documents/"+void["id"].(string)+"/cancel", tok, nil), 200)
	e.expect(e.do("POST", "/api/documents/"+void["id"].(string)+"/credit-notes", tok, map[string]any{
		"reason": "Devolución", "lines": []map[string]any{{"line_id": lineID(void, 0), "qty": 1}}}), 409)
}

func TestCreditNotesAreIsolatedAndNeedWriteAccess(t *testing.T) {
	e := setup(t)
	a, b := e.newTenant(), e.newTenant()
	inv := e.invoiceOf(a, e.contact(a, "Cliente de A"), e.product(a, "NC-A", 100, 5), 2)
	body := map[string]any{"reason": "Devolución", "lines": []map[string]any{{"line_id": lineID(inv, 0), "qty": 1}}}

	// La empresa B no ve la factura de A ni puede acreditarla.
	e.expect(e.do("POST", "/api/documents/"+inv["id"].(string)+"/credit-notes", b, body), 404)
	// Tampoco sirve usar una línea de A en una factura propia (IDOR).
	invB := e.invoiceOf(b, e.contact(b, "Cliente de B"), e.product(b, "NC-B", 100, 5), 2)
	e.expect(e.do("POST", "/api/documents/"+invB["id"].(string)+"/credit-notes", b, body), 400)

	// Un lector no emite notas crédito.
	email := fmt.Sprintf("lector%d@test.dev", time.Now().UnixNano())
	e.expect(e.do("POST", "/api/users", a, map[string]any{"name": "Lector", "email": email, "password": "clave-segura-123", "role": "viewer"}), 201)
	viewer := e.expect(e.do("POST", "/api/auth/login", "", map[string]any{"email": email, "password": "clave-segura-123"}), 200).obj()["access_token"].(string)
	e.expect(e.do("POST", "/api/documents/"+inv["id"].(string)+"/credit-notes", viewer, body), http.StatusForbidden)

	// Las notas de A no aparecen en los listados de B.
	e.expect(e.do("POST", "/api/documents/"+inv["id"].(string)+"/credit-notes", a, body), 201)
	assert.Len(t, e.expect(e.do("GET", "/api/documents?kind=credit_note", a, nil), 200).list(), 1)
	assert.Empty(t, e.expect(e.do("GET", "/api/documents?kind=credit_note", b, nil), 200).list())
}
