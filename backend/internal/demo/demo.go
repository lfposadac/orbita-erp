// Package demo crea la empresa de demostración "Andina Tech Supply".
//
// Usa la propia API en memoria (no SQL directo) para que los datos respeten las
// mismas reglas de negocio que la aplicación: numeración, stock, totales y estados.
// Después solo reescribe fechas para simular seis meses de historia.
package demo

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"math/rand/v2"
	"net/http"
	"net/http/httptest"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
)

// Reset borra la empresa demo (si existe) y la vuelve a crear usando handler,
// que debe ser el router completo de la API.
func Reset(ctx context.Context, pool *pgxpool.Pool, handler http.Handler) (err error) {
	// La bitácora es de solo inserción; borrar la empresa demo (y en cascada su
	// auditoría) es una purga explícita y controlada.
	if err := pgx.BeginFunc(ctx, pool, func(tx pgx.Tx) error {
		if _, err := tx.Exec(ctx, `SET LOCAL orbita.audit_purge = 'on'`); err != nil {
			return err
		}
		_, err := tx.Exec(ctx, `DELETE FROM tenants WHERE id IN (SELECT tenant_id FROM users WHERE lower(email)=$1)`, Email)
		return err
	}); err != nil {
		return err
	}
	defer func() {
		if r := recover(); r != nil {
			var se seedError
			if e, ok := r.(seedError); ok {
				se = e
				err = fmt.Errorf("seed: %w", se.err)
				return
			}
			panic(r)
		}
	}()
	seed(ctx, &client{h: handler}, pool)
	return nil
}

// Exists indica si la empresa demo ya está creada.
func Exists(ctx context.Context, pool *pgxpool.Pool) (bool, error) {
	var ok bool
	err := pool.QueryRow(ctx, `SELECT EXISTS(SELECT 1 FROM users WHERE lower(email)=$1)`, Email).Scan(&ok)
	return ok, err
}

const (
	Email    = "demo@orbita.dev"
	Password = "demo-orbita-2026"
)

type obj = map[string]any

type client struct {
	h     http.Handler
	token string
}

func (c *client) call(method, path string, body any) (obj, error) {
	var buf bytes.Buffer
	if body != nil {
		_ = json.NewEncoder(&buf).Encode(body)
	}
	req := httptest.NewRequest(method, path, &buf)
	req.Header.Set("Content-Type", "application/json")
	if c.token != "" {
		req.Header.Set("Authorization", "Bearer "+c.token)
	}
	rec := httptest.NewRecorder()
	c.h.ServeHTTP(rec, req)
	var out obj
	_ = json.Unmarshal(rec.Body.Bytes(), &out)
	if rec.Code >= 300 {
		return out, fmt.Errorf("%s %s → %d %v", method, path, rec.Code, out["error"])
	}
	return out, nil
}

// must aborta el seed con panic; Seed lo recupera y lo devuelve como error.
func (c *client) must(method, path string, body any) obj {
	out, err := c.call(method, path, body)
	if err != nil {
		panic(seedError{err})
	}
	return out
}

type seedError struct{ err error }

func seed(ctx context.Context, c *client, pool *pgxpool.Pool) {
	rng := rand.New(rand.NewPCG(42, 2026)) // #nosec G404 -- determinista a propósito: datos demo reproducibles, no seguridad
	day := func(t time.Time) string { return t.Format("2006-01-02") }
	today := time.Now()

	auth := c.must("POST", "/api/auth/signup", obj{
		"company": "Andina Tech Supply", "name": "Valentina Ríos", "email": Email, "password": Password, "accept_terms": true, "accept_privacy": true,
	})
	c.token = auth["access_token"].(string)

	sellers := []string{auth["user"].(obj)["id"].(string)}
	for _, u := range []struct{ name, email, role string }{
		{"Santiago Mejía", "santiago@orbita.dev", "sales"},
		{"Camila Torres", "camila@orbita.dev", "sales"},
		{"Andrés Gómez", "andres@orbita.dev", "viewer"},
	} {
		created := c.must("POST", "/api/users", obj{"name": u.name, "email": u.email, "password": Password, "role": u.role})
		if u.role == "sales" {
			sellers = append(sellers, created["id"].(string))
		}
	}
	pick := func(xs []string) string { return xs[rng.IntN(len(xs))] }

	// ---- productos
	type prod struct {
		sku, name   string
		price, cost float64
		stock, min  float64
		track       bool
	}
	products := []prod{
		{"LAP-14P", "Portátil 14\" Core i5 16GB", 3200000, 2550000, 120, 10, true},
		{"LAP-15R", "Portátil 15\" Ryzen 7 32GB", 4350000, 3480000, 80, 8, true},
		{"MON-24", "Monitor 24\" IPS Full HD", 690000, 480000, 200, 20, true},
		{"MON-27", "Monitor 27\" QHD", 1150000, 820000, 90, 10, true},
		{"KBD-MX", "Teclado inalámbrico", 160000, 95000, 300, 30, true},
		{"MSE-ERG", "Mouse ergonómico", 120000, 70000, 300, 30, true},
		{"DOC-USBC", "Docking station USB-C", 480000, 330000, 100, 15, true},
		{"HDS-BT", "Diadema Bluetooth con micrófono", 290000, 180000, 150, 20, true},
		{"WEB-4K", "Cámara web 4K", 380000, 250000, 60, 10, true},
		{"SSD-1T", "SSD NVMe 1 TB", 390000, 270000, 140, 20, true},
		{"RAM-16", "Memoria RAM 16 GB DDR5", 260000, 180000, 140, 20, true},
		{"SW-24", "Switch 24 puertos gigabit", 1350000, 980000, 40, 5, true},
		{"AP-WIFI6", "Access point WiFi 6", 720000, 510000, 70, 10, true},
		{"UPS-1K", "UPS 1 kVA", 890000, 640000, 45, 6, true},
		{"CBL-C6", "Cable UTP Cat6 (caja 305 m)", 520000, 360000, 50, 8, true},
		{"IMP-LAS", "Impresora láser multifuncional", 1480000, 1090000, 35, 5, true},
		{"TON-26", "Tóner negro alto rendimiento", 290000, 180000, 70, 25, true},
		{"SIL-ERG", "Silla ergonómica", 1250000, 870000, 40, 6, true},
		{"SRV-INST", "Servicio de instalación (hora)", 120000, 0, 0, 0, false},
		{"SOP-ANUAL", "Soporte técnico anual", 2400000, 0, 0, 0, false},
	}
	var productIDs []string
	for _, p := range products {
		out := c.must("POST", "/api/products", obj{
			"sku": p.sku, "name": p.name, "unit_price": p.price, "cost": p.cost,
			"initial_stock": p.stock, "min_stock": p.min, "track_stock": p.track,
		})
		productIDs = append(productIDs, out["id"].(string))
	}

	// ---- clientes
	companies := []struct{ name, nit, city, source string }{
		{"Constructora Altamira S.A.S.", "900123456-8", "Medellín", "referido"},
		{"Clínica Santa Lucía", "900234567-3", "Bogotá", "web"},
		{"Colegio Los Robles", "800345678-6", "Envigado", "feria"},
		{"Logística Pacífico S.A.S.", "901456789-8", "Cali", "web"},
		{"Agencia Creativa Nómada", "901567890-0", "Medellín", "redes"},
		{"Café Origen", "901678901-1", "Pereira", "referido"},
		{"Rivera & Asociados Abogados", "900789012-1", "Bogotá", "referido"},
		{"Hotel Mirador del Valle", "900890123-1", "Cali", "llamada"},
		{"Farmacias Vida", "800901234-5", "Barranquilla", "web"},
		{"Inmobiliaria Horizonte", "901012345-6", "Bucaramanga", "redes"},
		{"Universidad Tecnológica del Norte", "890123456-2", "Barranquilla", "licitación"},
		{"Transportes El Cóndor", "900112233-5", "Medellín", "llamada"},
		{"Estudio Contable Gómez", "901223344-4", "Bogotá", "referido"},
		{"Fundación Semillas", "900334455-6", "Medellín", "feria"},
		{"Textiles Andinos S.A.", "890445566-6", "Itagüí", "web"},
	}
	people := []string{"Laura Restrepo", "Juan Pablo Arango", "Natalia Cárdenas", "Felipe Ospina", "Daniela Vélez",
		"Mateo Herrera", "Sara Montoya", "Tomás Zapata", "Isabela Duque", "Sebastián Rojas", "Manuela Pérez", "Julián Castaño"}
	var customerIDs []string
	for i, co := range companies {
		out := c.must("POST", "/api/contacts", obj{
			"kind": "company", "name": co.name, "tax_id": co.nit, "city": co.city, "source": co.source,
			"email": fmt.Sprintf("compras%d@ejemplo.com", i+1), "phone": fmt.Sprintf("+57 60%d %03d %04d", 1+i%8, rng.IntN(1000), rng.IntN(10000)),
			"owner_id": pick(sellers), "tags": []string{[]string{"pyme", "corporativo", "educación", "salud"}[i%4]},
		})
		customerIDs = append(customerIDs, out["id"].(string))
		if i < len(people) {
			c.must("POST", "/api/contacts", obj{
				"kind": "person", "name": people[i], "company_id": out["id"], "city": co.city,
				"email": fmt.Sprintf("contacto%d@ejemplo.com", i+1), "phone": fmt.Sprintf("+57 3%02d %03d %04d", 10+rng.IntN(20), rng.IntN(1000), rng.IntN(10000)),
				"owner_id": pick(sellers),
			})
		}
	}

	setDates := func(docID string, issue time.Time, dueDays int) {
		_, err := pool.Exec(ctx, `UPDATE documents SET issue_date=$2::date, due_date=CASE WHEN kind='invoice' THEN $2::date + $3::int ELSE due_date END,
			created_at=$2::timestamptz WHERE id=$1`, docID, day(issue), dueDays)
		if err != nil {
			panic(seedError{err})
		}
	}
	randomLines := func() []obj {
		n := 1 + rng.IntN(4)
		seen := map[int]bool{}
		var lines []obj
		for len(lines) < n {
			i := rng.IntN(len(productIDs))
			if seen[i] {
				continue
			}
			seen[i] = true
			qty := float64(1 + rng.IntN(6))
			if products[i].sku == "SRV-INST" {
				qty = float64(4 + rng.IntN(12))
			}
			disc := []float64{0, 0, 0, 5, 10}[rng.IntN(5)]
			lines = append(lines, obj{"product_id": productIDs[i], "qty": qty, "discount_pct": disc})
		}
		return lines
	}

	// ---- seis meses de ventas: cotización → pedido → factura → pagos
	for m := 5; m >= 0; m-- {
		perMonth := 7 + rng.IntN(5) + (5-m)/2
		for k := 0; k < perMonth; k++ {
			issue := time.Date(today.Year(), today.Month(), 1, 0, 0, 0, 0, time.Local).AddDate(0, -m, rng.IntN(27))
			if issue.After(today) {
				issue = today.AddDate(0, 0, -rng.IntN(3))
			}
			c.token = auth["access_token"].(string)
			quote, err := c.call("POST", "/api/documents", obj{"kind": "quote", "contact_id": pick(customerIDs), "lines": randomLines()})
			if err != nil {
				continue
			}
			_, _ = pool.Exec(ctx, `UPDATE documents SET owner_id=$2 WHERE id=$1`, quote["id"], pick(sellers))
			setDates(quote["id"].(string), issue.AddDate(0, 0, -3), 0)
			order, err := c.call("POST", "/api/documents/"+quote["id"].(string)+"/convert", nil)
			if err != nil {
				continue // sin stock suficiente: la cotización queda abierta
			}
			setDates(order["id"].(string), issue.AddDate(0, 0, -1), 0)
			if m == 0 && rng.IntN(3) == 0 {
				continue // algunos pedidos del mes aún sin facturar
			}
			inv := c.must("POST", "/api/documents/"+order["id"].(string)+"/convert", obj{"due_days": 30})
			invID := inv["id"].(string)
			_, _ = pool.Exec(ctx, `UPDATE documents d SET owner_id=q.owner_id FROM documents q WHERE q.id=$2 AND d.id IN ($1,$3)`,
				invID, quote["id"], order["id"])
			setDates(invID, issue, 30)
			total := inv["total"].(float64)
			due := issue.AddDate(0, 0, 30)
			roll := rng.IntN(10)
			switch {
			case due.Before(today) && roll < 8, !due.Before(today) && roll < 3:
				c.must("POST", "/api/documents/"+invID+"/payments", obj{"amount": total, "method": pick([]string{"transfer", "transfer", "card", "cash"})})
				_, _ = pool.Exec(ctx, `UPDATE payments SET paid_at=$2::date + $3::int WHERE invoice_id=$1`, invID, day(issue), 5+rng.IntN(25))
			case roll < 9:
				c.must("POST", "/api/documents/"+invID+"/payments", obj{"amount": float64(int(total*0.4/1000)) * 1000, "method": "transfer"})
				_, _ = pool.Exec(ctx, `UPDATE payments SET paid_at=$2::date + 10 WHERE invoice_id=$1`, invID, day(issue))
			}
		}
	}
	// cotizaciones abiertas recientes
	for k := 0; k < 6; k++ {
		q, err := c.call("POST", "/api/documents", obj{"kind": "quote", "contact_id": pick(customerIDs), "lines": randomLines(),
			"notes": "Validez de la oferta: 15 días."})
		if err == nil && k%2 == 0 {
			_, _ = c.call("POST", "/api/documents/"+q["id"].(string)+"/status", obj{"status": "sent"})
		}
	}

	// ---- compras: proveedores y órdenes en distintos estados
	productBySKU := map[string]string{}
	for i, p := range products {
		productBySKU[p.sku] = productIDs[i]
	}
	var supplierIDs []string
	for i, s := range []struct{ name, nit, city string }{
		{"Mayorista Tecnológico del Caribe S.A.S.", "901998877-3", "Barranquilla"},
		{"Distribuidora Periféricos Andes", "900887766-4", "Bogotá"},
		{"Importaciones Redes y Energía", "901776655-2", "Medellín"},
	} {
		out := c.must("POST", "/api/contacts", obj{"kind": "company", "name": s.name, "tax_id": s.nit, "city": s.city,
			"email": fmt.Sprintf("ventas%d@proveedor.ejemplo.com", i+1), "tags": []string{"proveedor"}})
		supplierIDs = append(supplierIDs, out["id"].(string))
	}
	type poLine struct {
		sku       string
		qty, cost float64
	}
	purchases := []struct {
		supplier int
		days     int // antigüedad
		lines    []poLine
		receive  float64 // fracción recibida; -1 = borrador
	}{
		{0, 40, []poLine{{"LAP-14P", 20, 2500000}, {"MON-24", 40, 470000}}, 1},
		{1, 25, []poLine{{"KBD-MX", 80, 92000}, {"MSE-ERG", 80, 68000}}, 1},
		{2, 9, []poLine{{"DOC-USBC", 30, 325000}, {"HDS-BT", 20, 176000}}, 0.4},
		{1, 3, []poLine{{"WEB-4K", 25, 245000}}, 0},
		{0, 0, []poLine{{"LAP-15R", 10, 3450000}, {"MON-27", 10, 810000}}, -1},
	}
	for _, po := range purchases {
		var lines []obj
		for _, l := range po.lines {
			lines = append(lines, obj{"product_id": productBySKU[l.sku], "qty": l.qty, "unit_cost": l.cost, "tax_rate": 19})
		}
		order, err := c.call("POST", "/api/purchases", obj{"supplier_id": supplierIDs[po.supplier], "lines": lines,
			"expected_date": day(today.AddDate(0, 0, 7-po.days)), "notes": "Entregar en la bodega principal."})
		if err != nil {
			continue
		}
		id := order["id"].(string)
		_, _ = pool.Exec(ctx, `UPDATE purchase_orders SET issue_date=$2::date WHERE id=$1`, id, day(today.AddDate(0, 0, -po.days)))
		if po.receive < 0 {
			continue
		}
		_, _ = c.call("PATCH", "/api/purchases/"+id+"/status", obj{"status": "sent"})
		if po.receive == 0 {
			continue
		}
		var recv []obj
		for _, l := range order["lines"].([]any) {
			line := l.(obj)
			recv = append(recv, obj{"line_id": line["id"], "qty": float64(int(line["qty"].(float64) * po.receive))})
		}
		_, _ = c.call("POST", "/api/purchases/"+id+"/receive", obj{"lines": recv})
	}

	// algunas mermas para que el reporte de stock bajo tenga contenido
	for _, p := range c.mustList("/api/products?limit=200") {
		switch p["sku"] {
		case "TON-26", "WEB-4K", "UPS-1K":
			if over := p["stock"].(float64) - p["min_stock"].(float64) + 2; over > 0 {
				_, _ = c.call("POST", "/api/products/"+p["id"].(string)+"/adjust", obj{"qty": -over, "reason": "merma / ajuste de inventario"})
			}
		}
	}

	// ---- facturación electrónica, en el ambiente de pruebas de la DIAN con su
	// resolución y clave técnica públicas del set de habilitación. Las facturas
	// electrónicas se emiten hoy (el CUFE lleva la fecha y hora de emisión);
	// una queda sin emitir para probar el botón. La primera tiene una nota
	// crédito electrónica y la segunda una nota débito electrónica por
	// intereses (el PIN del software es de demostración).
	c.must("PUT", "/api/einvoicing/profile", obj{"software_pin": "12345", "credit_note_prefix": "NC",
		"nit": "901888777", "dv": "3", "legal_name": "Andina Tech Supply S.A.S.", "person_type": 1, "tax_level_codes": "O-13;O-15",
		"address": "Cra 43A # 7-50, oficina 1201", "city": "Medellín", "city_code": "05001", "department": "Antioquia",
		"department_code": "05", "postal_code": "050021", "email": "facturacion@andinatech.example", "environment": "test",
	})
	c.must("POST", "/api/einvoicing/resolutions", obj{
		"resolution_number": "18760000001", "prefix": "SETP", "from_number": 990000000, "to_number": 995000000,
		"valid_from": "2019-01-19", "valid_to": "2030-01-19", "technical_key": "fc8eac422eba16e22ffd8c6f94b3f40a6e38162c",
	})
	for k := range 3 {
		order := c.must("POST", "/api/documents", obj{"kind": "order", "contact_id": customerIDs[k], "lines": randomLines()})
		inv := c.must("POST", "/api/documents/"+order["id"].(string)+"/convert", obj{"due_days": 30})
		if k < 2 {
			c.must("POST", "/api/documents/"+inv["id"].(string)+"/einvoice", obj{})
		}
		if k == 0 {
			line := inv["lines"].([]any)[0].(map[string]any)
			nc := c.must("POST", "/api/documents/"+inv["id"].(string)+"/credit-notes", obj{
				"reason": "Devolución de un equipo por garantía", "restock": true,
				"lines": []obj{{"line_id": line["id"], "qty": 1}},
			})
			c.must("POST", "/api/documents/"+nc["id"].(string)+"/einvoice", obj{})
		}
		if k == 1 {
			nd := c.must("POST", "/api/documents/"+inv["id"].(string)+"/debit-notes", obj{
				"reason": "Intereses por pago fuera de plazo",
				"lines":  []obj{{"description": "Intereses de mora", "qty": 1, "unit_price": 38500, "tax_rate": 0}},
			})
			c.must("POST", "/api/documents/"+nd["id"].(string)+"/einvoice", obj{"concept": 1})
		}
	}

	// ---- pipeline
	stages := c.mustList("/api/stages")
	stageID := func(i int) string { return stages[i]["id"].(string) }
	deals := []struct {
		title string
		value float64
		stage int
		days  int
	}{
		{"Renovación de 40 portátiles", 128000000, 3, 20}, {"Red WiFi 6 sede norte", 18500000, 2, 35},
		{"Dotación sala de juntas", 9800000, 1, 40}, {"Soporte anual 2027", 14400000, 3, 15},
		{"Laboratorio de cómputo (30 equipos)", 96000000, 2, 60}, {"Cableado estructurado bodega", 22000000, 1, 45},
		{"Monitores para call center", 34500000, 0, 70}, {"Impresoras por sede", 11800000, 0, 50},
		{"UPS para servidores", 7100000, 2, 25}, {"Sillas ergonómicas oficina", 15000000, 1, 30},
		{"Kit teletrabajo 25 personas", 27500000, 4, -20}, {"Switches núcleo", 16200000, 4, -45},
		{"Portátiles gerencia", 21750000, 4, -75}, {"Migración de red", 38000000, 5, -30},
		{"Equipos punto de venta", 12400000, 5, -60}, {"Cámaras web aulas", 6840000, 4, -10},
	}
	for i, d := range deals {
		out := c.must("POST", "/api/deals", obj{
			"title": d.title, "value": d.value, "stage_id": stageID(d.stage), "contact_id": customerIDs[i%len(customerIDs)],
			"owner_id": pick(sellers), "expected_close": day(today.AddDate(0, 0, d.days)),
		})
		if d.days < 0 {
			_, _ = pool.Exec(ctx, `UPDATE deals SET closed_at=$2::date, created_at=$2::date - 40 WHERE id=$1`, out["id"], day(today.AddDate(0, 0, d.days)))
		}
	}

	// ---- actividades
	acts := []struct {
		kind, subject string
		days          int
		done          bool
	}{
		{"call", "Llamar a compras para confirmar cantidades", 1, false},
		{"meeting", "Demo de equipos para la junta directiva", 3, false},
		{"task", "Enviar ficha técnica de access points", 0, false},
		{"email", "Seguimiento a cotización enviada", -2, false},
		{"call", "Revisar factura vencida con tesorería", -5, false},
		{"meeting", "Visita técnica para cableado", 6, false},
		{"task", "Preparar propuesta laboratorio de cómputo", 4, false},
		{"note", "El cliente prefiere entregas los martes", -8, true},
		{"call", "Confirmar recepción de pedido", -12, true},
		{"task", "Actualizar lista de precios 2027", 10, false},
	}
	for i, a := range acts {
		out, err := c.call("POST", "/api/activities", obj{"kind": a.kind, "subject": a.subject,
			"due_at": today.AddDate(0, 0, a.days).Format(time.RFC3339), "contact_id": customerIDs[i%len(customerIDs)]})
		if err == nil && a.done {
			_, _ = c.call("PATCH", "/api/activities/"+out["id"].(string), obj{"done": true})
		}
	}
	_, _ = pool.Exec(ctx, `UPDATE audit_log SET created_at = now() - (random() * interval '30 days') WHERE created_at > now() - interval '1 minute'`)
}

func (c *client) mustList(path string) []obj {
	req := httptest.NewRequest("GET", path, nil)
	req.Header.Set("Authorization", "Bearer "+c.token)
	rec := httptest.NewRecorder()
	c.h.ServeHTTP(rec, req)
	var out []obj
	if err := json.Unmarshal(rec.Body.Bytes(), &out); err != nil {
		panic(err)
	}
	return out
}
