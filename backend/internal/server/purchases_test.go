package server_test

import (
	"context"
	"fmt"
	"net/http"
	"sync"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// productByID busca un producto en el listado (no hay GET por ID).
func (e *env) productByID(tok, id string) map[string]any {
	e.t.Helper()
	for _, p := range e.expect(e.do("GET", "/api/products?limit=200", tok, nil), 200).list() {
		if p["id"] == id {
			return p
		}
	}
	e.t.Fatalf("producto %s no encontrado", id)
	return nil
}

func lineQty(o map[string]any, i int, field string) float64 {
	return o["lines"].([]any)[i].(map[string]any)[field].(float64)
}

func TestPurchaseOrderFlowUpdatesStockAndCost(t *testing.T) {
	e := setup(t)
	tok := e.newTenant()
	supplier := e.contact(tok, "Distribuidora Andes")
	teclado := e.product(tok, "TEC-COMPRA", 150_000, 10) // costo 0, stock 10

	// Borrador con costo negociado; el IVA sale del producto.
	o := e.expect(e.do("POST", "/api/purchases", tok, map[string]any{"supplier_id": supplier, "expected_date": "2027-01-15",
		"lines": []map[string]any{{"product_id": teclado, "qty": 10, "unit_cost": 90_000}}}), 201).obj()
	id := o["id"].(string)
	assert.Regexp(t, `^OC-\d{5}$`, o["number"])
	assert.Equal(t, "draft", o["status"])
	assert.InDelta(t, 900_000, o["subtotal"], 0.001)
	assert.InDelta(t, 171_000, o["tax_total"], 0.001)
	assert.InDelta(t, 1_071_000, o["total"], 0.001)
	assert.Equal(t, "Distribuidora Andes", o["supplier_name"])

	// Editar en borrador; enviada ya no se edita.
	o = e.expect(e.do("PUT", "/api/purchases/"+id, tok, map[string]any{"supplier_id": supplier,
		"lines": []map[string]any{{"product_id": teclado, "qty": 10, "unit_cost": 100_000}}}), 200).obj()
	e.expect(e.do("PATCH", "/api/purchases/"+id+"/status", tok, map[string]any{"status": "sent"}), 200)
	e.expect(e.do("PUT", "/api/purchases/"+id, tok, map[string]any{"supplier_id": supplier,
		"lines": []map[string]any{{"product_id": teclado, "qty": 1}}}), 409)
	e.expect(e.do("PATCH", "/api/purchases/"+id+"/status", tok, map[string]any{"status": "received"}), 409)

	// Recepción parcial: 4 de 10. Stock 10 → 14 y costo promedio (10×0 + 4×100.000) / 14.
	line := o["lines"].([]any)[0].(map[string]any)["id"].(string)
	o = e.expect(e.do("POST", "/api/purchases/"+id+"/receive", tok, map[string]any{"lines": []map[string]any{{"line_id": line, "qty": 4}}}), 200).obj()
	assert.Equal(t, "partial", o["status"])
	assert.InDelta(t, 4, lineQty(o, 0, "received_qty"), 0.001)
	p := e.productByID(tok, teclado)
	assert.InDelta(t, 14, p["stock"], 0.001)
	assert.InDelta(t, 28_571.43, p["cost"], 0.01)

	// Con mercancía recibida ya no se anula, y no se recibe más de lo pendiente.
	e.expect(e.do("POST", "/api/purchases/"+id+"/cancel", tok, nil), 409)
	e.expect(e.do("POST", "/api/purchases/"+id+"/receive", tok, map[string]any{"lines": []map[string]any{{"line_id": line, "qty": 7}}}), 400)

	// El resto, sin cuerpo: todo lo pendiente.
	o = e.expect(e.do("POST", "/api/purchases/"+id+"/receive", tok, nil), 200).obj()
	assert.Equal(t, "received", o["status"])
	p = e.productByID(tok, teclado)
	assert.InDelta(t, 20, p["stock"], 0.001)
	assert.InDelta(t, 50_000, p["cost"], 0.01) // (14 × 28.571,43 + 6 × 100.000) / 20
	e.expect(e.do("POST", "/api/purchases/"+id+"/receive", tok, nil), 409)

	// El kardex muestra cada entrada con el número de la orden.
	movs := e.expect(e.do("GET", "/api/products/"+teclado+"/movements", tok, nil), 200).list()
	require.GreaterOrEqual(t, len(movs), 3)
	assert.Equal(t, o["number"], movs[0]["document"])
	assert.InDelta(t, 6, movs[0]["qty"], 0.001)

	// Listado con filtros.
	list := e.expect(e.do("GET", "/api/purchases?status=received&supplier_id="+supplier, tok, nil), 200).list()
	require.Len(t, list, 1)
	assert.Empty(t, e.expect(e.do("GET", "/api/purchases?status=draft", tok, nil), 200).list())
}

// Eliminar la empresa (derecho de supresión) también borra sus compras.
func TestDeleteTenantWithPurchases(t *testing.T) {
	e := setup(t)
	email, owner := e.signupUser()
	supplier := e.contact(owner, "Proveedor que se va")
	prod := e.product(owner, "SE-VA", 1_000, 5)
	o := e.expect(e.do("POST", "/api/purchases", owner, map[string]any{"supplier_id": supplier,
		"lines": []map[string]any{{"product_id": prod, "qty": 2, "unit_cost": 500}}}), 201).obj()
	e.expect(e.do("POST", "/api/purchases/"+o["id"].(string)+"/receive", owner, nil), 200)

	var tenant, company string
	require.NoError(t, e.pool.QueryRow(context.Background(), `SELECT t.id, t.name FROM users u JOIN tenants t ON t.id=u.tenant_id
		WHERE lower(u.email)=$1`, email).Scan(&tenant, &company))
	e.expect(e.do("DELETE", "/api/tenant", owner, map[string]any{"password": pw, "confirm": company}), 204)
	var left int
	require.NoError(t, e.pool.QueryRow(context.Background(), `SELECT count(*) FROM purchase_orders WHERE tenant_id=$1`, tenant).Scan(&left))
	assert.Zero(t, left)
}

func TestPurchaseOrderCancelAndValidation(t *testing.T) {
	e := setup(t)
	tok := e.newTenant()
	supplier := e.contact(tok, "Proveedor")
	prod := e.product(tok, "CANC-1", 1000, 0)

	e.expect(e.do("POST", "/api/purchases", tok, map[string]any{"lines": []map[string]any{{"product_id": prod, "qty": 1}}}), 400)      // sin proveedor
	e.expect(e.do("POST", "/api/purchases", tok, map[string]any{"supplier_id": supplier, "lines": []map[string]any{}}), 400)           // sin líneas
	e.expect(e.do("POST", "/api/purchases", tok, map[string]any{"supplier_id": supplier, "lines": []map[string]any{{"qty": 1}}}), 400) // línea sin producto
	e.expect(e.do("POST", "/api/purchases", tok, map[string]any{"supplier_id": supplier, "expected_date": "15/01/2027",
		"lines": []map[string]any{{"product_id": prod, "qty": 1}}}), 400)

	o := e.expect(e.do("POST", "/api/purchases", tok, map[string]any{"supplier_id": supplier, "lines": []map[string]any{{"product_id": prod, "qty": 5}}}), 201).obj()
	id := o["id"].(string)
	o = e.expect(e.do("POST", "/api/purchases/"+id+"/cancel", tok, nil), 200).obj()
	assert.Equal(t, "cancelled", o["status"])
	e.expect(e.do("POST", "/api/purchases/"+id+"/receive", tok, nil), 409)
	e.expect(e.do("POST", "/api/purchases/"+id+"/cancel", tok, nil), 409)
	p := e.productByID(tok, prod)
	assert.InDelta(t, 0, p["stock"], 0.001, "anular no toca el inventario")
}

func TestPurchaseOrdersAreIsolatedBetweenTenants(t *testing.T) {
	e := setup(t)
	a, b := e.newTenant(), e.newTenant()
	supplierA, prodA := e.contact(a, "Proveedor A"), e.product(a, "ISO-A", 1000, 0)
	supplierB, prodB := e.contact(b, "Proveedor B"), e.product(b, "ISO-B", 1000, 0)
	o := e.expect(e.do("POST", "/api/purchases", a, map[string]any{"supplier_id": supplierA, "lines": []map[string]any{{"product_id": prodA, "qty": 3}}}), 201).obj()
	id := o["id"].(string)
	body := map[string]any{"supplier_id": supplierB, "lines": []map[string]any{{"product_id": prodB, "qty": 1}}}

	// B no ve, edita, recibe ni anula órdenes de A.
	e.expect(e.do("GET", "/api/purchases/"+id, b, nil), 404)
	e.expect(e.do("PUT", "/api/purchases/"+id, b, body), 404)
	e.expect(e.do("PATCH", "/api/purchases/"+id+"/status", b, map[string]any{"status": "sent"}), 404)
	e.expect(e.do("POST", "/api/purchases/"+id+"/receive", b, nil), 404)
	e.expect(e.do("POST", "/api/purchases/"+id+"/cancel", b, nil), 404)
	assert.Empty(t, e.expect(e.do("GET", "/api/purchases", b, nil), 200).list())

	// B no puede comprarle al proveedor de A ni comprar productos de A (IDOR).
	e.expect(e.do("POST", "/api/purchases", b, map[string]any{"supplier_id": supplierA, "lines": []map[string]any{{"product_id": prodB, "qty": 1}}}), 400)
	e.expect(e.do("POST", "/api/purchases", b, map[string]any{"supplier_id": supplierB, "lines": []map[string]any{{"product_id": prodA, "qty": 1}}}), 400)

	// Nada cambió en A.
	o = e.expect(e.do("GET", "/api/purchases/"+id, a, nil), 200).obj()
	assert.Equal(t, "draft", o["status"])
	assert.InDelta(t, 0, e.productByID(a, prodA)["stock"], 0.001)
}

func TestPurchaseOrdersViewerIsReadOnly(t *testing.T) {
	e := setup(t)
	owner := e.newTenant()
	supplier, prod := e.contact(owner, "Proveedor"), e.product(owner, "VIEW-1", 1000, 0)
	id := e.expect(e.do("POST", "/api/purchases", owner, map[string]any{"supplier_id": supplier, "lines": []map[string]any{{"product_id": prod, "qty": 1}}}), 201).obj()["id"].(string)
	email := fmt.Sprintf("lector-compras%d@test.dev", time.Now().UnixNano())
	e.expect(e.do("POST", "/api/users", owner, map[string]any{"name": "Lector", "email": email, "password": "clave-segura-123", "role": "viewer"}), 201)
	viewer := e.login(email)["access_token"].(string)

	e.expect(e.do("GET", "/api/purchases/"+id, viewer, nil), 200)
	e.expect(e.do("POST", "/api/purchases", viewer, map[string]any{}), 403)
	e.expect(e.do("POST", "/api/purchases/"+id+"/receive", viewer, nil), 403)
}

// Dos recepciones simultáneas de todo lo pendiente: solo una suma inventario.
func TestConcurrentReceiptsDoNotDoubleCount(t *testing.T) {
	e := setup(t)
	tok := e.newTenant()
	supplier, prod := e.contact(tok, "Proveedor"), e.product(tok, "CONC-1", 1000, 0)
	id := e.expect(e.do("POST", "/api/purchases", tok, map[string]any{"supplier_id": supplier, "lines": []map[string]any{{"product_id": prod, "qty": 5, "unit_cost": 100}}}), 201).obj()["id"].(string)

	var wg sync.WaitGroup
	codes := make([]int, 6)
	for i := range codes {
		wg.Go(func() { codes[i] = e.do("POST", "/api/purchases/"+id+"/receive", tok, nil).code })
	}
	wg.Wait()
	ok := 0
	for _, c := range codes {
		if c == http.StatusOK {
			ok++
		} else {
			assert.Equal(t, http.StatusConflict, c)
		}
	}
	assert.Equal(t, 1, ok)
	assert.InDelta(t, 5, e.productByID(tok, prod)["stock"], 0.001)
}
