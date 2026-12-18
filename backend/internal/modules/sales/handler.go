package sales

import (
	"context"
	"fmt"
	"net/http"
	"orbita/internal/modules/inventory"
	"orbita/internal/platform/httpx"
	"strings"
	"time"

	"github.com/jackc/pgx/v5"
)

// ---------- documentos de venta: cotización → pedido → factura ----------

var docPrefix = map[string]string{"quote": "COT", "order": "PED", "invoice": "FAC"}

type Line struct {
	ID          string  `json:"id"`
	ProductID   *string `json:"product_id"`
	SKU         string  `json:"sku"`
	Description string  `json:"description"`
	Qty         float64 `json:"qty"`
	UnitPrice   float64 `json:"unit_price"`
	DiscountPct float64 `json:"discount_pct"`
	TaxRate     float64 `json:"tax_rate"`
	Subtotal    float64 `json:"subtotal"`
	Tax         float64 `json:"tax"`
	Total       float64 `json:"total"`
}

type Payment struct {
	ID        string  `json:"id"`
	Amount    float64 `json:"amount"`
	Method    string  `json:"method"`
	Reference string  `json:"reference"`
	PaidAt    string  `json:"paid_at"`
}

type DocRef struct {
	ID     string `json:"id"`
	Kind   string `json:"kind"`
	Number string `json:"number"`
	Status string `json:"status"`
}

type Document struct {
	ID          string    `json:"id"`
	Kind        string    `json:"kind"`
	Number      string    `json:"number"`
	Status      string    `json:"status"`
	ContactID   string    `json:"contact_id"`
	ContactName string    `json:"contact_name"`
	ContactTax  string    `json:"contact_tax_id"`
	SourceID    *string   `json:"source_id"`
	IssueDate   string    `json:"issue_date"`
	DueDate     *string   `json:"due_date"`
	Notes       string    `json:"notes"`
	Subtotal    float64   `json:"subtotal"`
	TaxTotal    float64   `json:"tax_total"`
	Total       float64   `json:"total"`
	PaidTotal   float64   `json:"paid_total"`
	Balance     float64   `json:"balance"`
	Overdue     bool      `json:"overdue"`
	OwnerName   string    `json:"owner_name"`
	CreatedAt   time.Time `json:"created_at"`
	Lines       []Line    `json:"lines,omitempty"`
	Payments    []Payment `json:"payments,omitempty"`
	Related     []DocRef  `json:"related,omitempty"`
}

const docSelect = `SELECT d.id, d.kind, d.number, d.status, d.contact_id, c.name, c.tax_id, d.source_id,
	to_char(d.issue_date,'YYYY-MM-DD'), to_char(d.due_date,'YYYY-MM-DD'), d.notes,
	d.subtotal::float8, d.tax_total::float8, d.total::float8, d.paid_total::float8,
	(d.kind='invoice' AND d.status IN ('issued','partial') AND d.due_date < current_date),
	COALESCE(u.name,''), d.created_at
	FROM documents d JOIN contacts c ON c.id=d.contact_id LEFT JOIN users u ON u.id=d.owner_id `

func scanDoc(row pgx.Row) (Document, error) {
	var d Document
	err := row.Scan(&d.ID, &d.Kind, &d.Number, &d.Status, &d.ContactID, &d.ContactName, &d.ContactTax, &d.SourceID,
		&d.IssueDate, &d.DueDate, &d.Notes, &d.Subtotal, &d.TaxTotal, &d.Total, &d.PaidTotal, &d.Overdue, &d.OwnerName, &d.CreatedAt)
	d.Balance = httpx.Round2(d.Total - d.PaidTotal)
	return d, err
}

func (h *Handler) listDocuments(w http.ResponseWriter, r *http.Request) {
	p := httpx.Principal(r)
	limit, offset := httpx.Paging(r)
	qp := r.URL.Query()
	kind, status, q := qp.Get("kind"), qp.Get("status"), strings.TrimSpace(qp.Get("q"))
	contact := qp.Get("contact_id")
	if contact != "" && !httpx.ValidUUID(contact) {
		httpx.JSON(w, http.StatusOK, []Document{})
		return
	}
	overdue := status == "overdue"
	if overdue {
		status = ""
	}
	rows, err := h.DB.Query(r.Context(), docSelect+`
		WHERE d.tenant_id=$1 AND ($2='' OR d.kind=$2) AND ($3='' OR d.status=$3)
		  AND ($4='' OR d.number ILIKE '%'||$4||'%' OR c.name ILIKE '%'||$4||'%')
		  AND ($5='' OR d.contact_id::text=$5)
		  AND (NOT $6 OR (d.kind='invoice' AND d.status IN ('issued','partial') AND d.due_date < current_date))
		ORDER BY d.issue_date DESC, d.created_at DESC LIMIT $7 OFFSET $8`,
		p.TenantID, kind, status, q, contact, overdue, limit, offset)
	if err != nil {
		h.Fail(w, r, err)
		return
	}
	out, err := pgx.CollectRows(rows, func(row pgx.CollectableRow) (Document, error) { return scanDoc(row) })
	if err != nil {
		h.Fail(w, r, err)
		return
	}
	httpx.JSON(w, http.StatusOK, out)
}

func (h *Handler) loadDocument(ctx context.Context, q httpx.Querier, tenantID, id string) (Document, error) {
	d, err := scanDoc(q.QueryRow(ctx, docSelect+`WHERE d.id=$1 AND d.tenant_id=$2`, id, tenantID))
	if err != nil {
		return d, err
	}
	rows, err := q.Query(ctx, `SELECT l.id, l.product_id, COALESCE(p.sku,''), l.description, l.qty::float8, l.unit_price::float8,
		l.discount_pct::float8, l.tax_rate::float8, l.line_subtotal::float8, l.line_tax::float8
		FROM document_lines l LEFT JOIN products p ON p.id=l.product_id WHERE l.document_id=$1 ORDER BY l.position`, id)
	if err != nil {
		return d, err
	}
	d.Lines, err = pgx.CollectRows(rows, func(row pgx.CollectableRow) (Line, error) {
		var l Line
		err := row.Scan(&l.ID, &l.ProductID, &l.SKU, &l.Description, &l.Qty, &l.UnitPrice, &l.DiscountPct, &l.TaxRate, &l.Subtotal, &l.Tax)
		l.Total = httpx.Round2(l.Subtotal + l.Tax)
		return l, err
	})
	if err != nil {
		return d, err
	}
	rows, err = q.Query(ctx, `SELECT id, amount::float8, method, reference, to_char(paid_at,'YYYY-MM-DD') FROM payments WHERE invoice_id=$1 ORDER BY paid_at, created_at`, id)
	if err != nil {
		return d, err
	}
	d.Payments, err = pgx.CollectRows(rows, func(row pgx.CollectableRow) (Payment, error) {
		var pm Payment
		err := row.Scan(&pm.ID, &pm.Amount, &pm.Method, &pm.Reference, &pm.PaidAt)
		return pm, err
	})
	if err != nil {
		return d, err
	}
	rows, err = q.Query(ctx, `SELECT id, kind, number, status FROM documents
		WHERE tenant_id=$1 AND (source_id=$2 OR id=$3) ORDER BY created_at`, tenantID, id, d.SourceID)
	if err != nil {
		return d, err
	}
	d.Related, err = pgx.CollectRows(rows, func(row pgx.CollectableRow) (DocRef, error) {
		var x DocRef
		err := row.Scan(&x.ID, &x.Kind, &x.Number, &x.Status)
		return x, err
	})
	return d, err
}

func (h *Handler) getDocument(w http.ResponseWriter, r *http.Request) {
	p := httpx.Principal(r)
	id, err := httpx.PathID(r)
	if err != nil {
		h.Fail(w, r, err)
		return
	}
	d, err := h.loadDocument(r.Context(), h.DB, p.TenantID, id)
	if err != nil {
		h.Fail(w, r, err)
		return
	}
	httpx.JSON(w, http.StatusOK, d)
}

type lineReq struct {
	ProductID   *string  `json:"product_id"`
	Description string   `json:"description"`
	Qty         float64  `json:"qty"`
	UnitPrice   *float64 `json:"unit_price"`
	DiscountPct float64  `json:"discount_pct"`
	TaxRate     *float64 `json:"tax_rate"`
}

type docReq struct {
	Kind      string    `json:"kind"`
	ContactID string    `json:"contact_id"`
	IssueDate string    `json:"issue_date"`
	DueDate   string    `json:"due_date"`
	Notes     string    `json:"notes"`
	Lines     []lineReq `json:"lines"`
}

// prepareLines valida las líneas y completa descripción, precio e IVA desde el producto.
func prepareLines(ctx context.Context, q httpx.Querier, tenantID string, defaultTax float64, lines []lineReq) error {
	if len(lines) == 0 || len(lines) > 200 {
		return httpx.Errf(http.StatusBadRequest, "el documento debe tener entre 1 y 200 líneas")
	}
	for i := range lines {
		l := &lines[i]
		l.Description = httpx.Trim(l.Description, 500)
		if l.Qty <= 0 || l.Qty > 1e9 {
			return httpx.Errf(http.StatusBadRequest, fmt.Sprintf("línea %d: la cantidad debe ser mayor que cero", i+1))
		}
		if l.DiscountPct < 0 || l.DiscountPct > 100 {
			return httpx.Errf(http.StatusBadRequest, fmt.Sprintf("línea %d: descuento inválido", i+1))
		}
		if l.ProductID != nil && *l.ProductID != "" {
			if !httpx.ValidUUID(*l.ProductID) {
				return httpx.Errf(http.StatusBadRequest, fmt.Sprintf("línea %d: producto inválido", i+1))
			}
			var name string
			var price, tax float64
			var active bool
			err := q.QueryRow(ctx, `SELECT name, unit_price::float8, tax_rate::float8, active FROM products WHERE id=$1 AND tenant_id=$2`,
				*l.ProductID, tenantID).Scan(&name, &price, &tax, &active)
			if err != nil {
				return httpx.Errf(http.StatusBadRequest, fmt.Sprintf("línea %d: el producto no existe", i+1))
			}
			if !active {
				return httpx.Errf(http.StatusBadRequest, fmt.Sprintf("línea %d: el producto %s está inactivo", i+1, name))
			}
			if l.Description == "" {
				l.Description = name
			}
			if l.UnitPrice == nil {
				l.UnitPrice = &price
			}
			if l.TaxRate == nil {
				l.TaxRate = &tax
			}
		} else {
			l.ProductID = nil
		}
		if l.Description == "" {
			return httpx.Errf(http.StatusBadRequest, fmt.Sprintf("línea %d: falta la descripción", i+1))
		}
		if l.UnitPrice == nil || *l.UnitPrice < 0 || *l.UnitPrice > 1e12 {
			return httpx.Errf(http.StatusBadRequest, fmt.Sprintf("línea %d: precio inválido", i+1))
		}
		if l.TaxRate == nil {
			l.TaxRate = &defaultTax
		}
		if *l.TaxRate < 0 || *l.TaxRate > 100 {
			return httpx.Errf(http.StatusBadRequest, fmt.Sprintf("línea %d: IVA inválido", i+1))
		}
	}
	return nil
}

func insertLines(ctx context.Context, tx pgx.Tx, docID string, lines []lineReq) error {
	for i, l := range lines {
		if _, err := tx.Exec(ctx, `INSERT INTO document_lines(document_id,position,product_id,description,qty,unit_price,discount_pct,tax_rate)
			VALUES ($1,$2,$3,$4,$5,$6,$7,$8)`, docID, i, httpx.Nullable(l.ProductID), l.Description, l.Qty, *l.UnitPrice, l.DiscountPct, *l.TaxRate); err != nil {
			return err
		}
	}
	return recalcTotals(ctx, tx, docID)
}

func recalcTotals(ctx context.Context, tx pgx.Tx, docID string) error {
	_, err := tx.Exec(ctx, `UPDATE documents d SET subtotal=t.sub, tax_total=t.tax, total=t.sub+t.tax, updated_at=now()
		FROM (SELECT COALESCE(sum(line_subtotal),0) sub, COALESCE(sum(line_tax),0) tax FROM document_lines WHERE document_id=$1) t
		WHERE d.id=$1`, docID)
	return err
}

func nextNumber(ctx context.Context, tx pgx.Tx, tenantID, kind string) (string, error) {
	var n int
	err := tx.QueryRow(ctx, `INSERT INTO doc_sequences(tenant_id,kind,next) VALUES ($1,$2,2)
		ON CONFLICT (tenant_id,kind) DO UPDATE SET next=doc_sequences.next+1 RETURNING next-1`, tenantID, kind).Scan(&n)
	return fmt.Sprintf("%s-%05d", docPrefix[kind], n), err
}

func parseDate(s string, label string) (any, error) {
	if s == "" {
		return nil, nil
	}
	t, err := time.Parse("2006-01-02", s)
	if err != nil {
		return nil, httpx.Errf(http.StatusBadRequest, label+" inválida (AAAA-MM-DD)")
	}
	return t, nil
}

func (h *Handler) createDocument(w http.ResponseWriter, r *http.Request) {
	p := httpx.Principal(r)
	var req docReq
	if err := httpx.Decode(r, &req); err != nil {
		h.Fail(w, r, err)
		return
	}
	if req.Kind != "quote" && req.Kind != "order" {
		httpx.Error(w, http.StatusBadRequest, "solo se crean cotizaciones o pedidos; las facturas salen de un pedido")
		return
	}
	issue, err := parseDate(req.IssueDate, "fecha de emisión")
	if err != nil {
		h.Fail(w, r, err)
		return
	}
	due, err := parseDate(req.DueDate, "fecha de vencimiento")
	if err != nil {
		h.Fail(w, r, err)
		return
	}
	if req.ContactID == "" {
		httpx.Error(w, http.StatusBadRequest, "el cliente es obligatorio")
		return
	}
	if err := httpx.EnsureOwned(r.Context(), h.DB, p.TenantID, "contacts", &req.ContactID, "cliente"); err != nil {
		h.Fail(w, r, err)
		return
	}
	if err := prepareLines(r.Context(), h.DB, p.TenantID, h.TenantTax(r.Context(), p.TenantID), req.Lines); err != nil {
		h.Fail(w, r, err)
		return
	}
	status := map[string]string{"quote": "draft", "order": "confirmed"}[req.Kind]
	var doc Document
	err = pgx.BeginFunc(r.Context(), h.DB, func(tx pgx.Tx) error {
		num, err := nextNumber(r.Context(), tx, p.TenantID, req.Kind)
		if err != nil {
			return err
		}
		var id string
		if err := tx.QueryRow(r.Context(), `INSERT INTO documents(tenant_id,kind,number,status,contact_id,issue_date,due_date,notes,owner_id)
			VALUES ($1,$2,$3,$4,$5,COALESCE($6::date,current_date),$7,$8,$9) RETURNING id`,
			p.TenantID, req.Kind, num, status, req.ContactID, issue, due, httpx.Trim(req.Notes, 3000), p.UserID).Scan(&id); err != nil {
			return err
		}
		if err := insertLines(r.Context(), tx, id, req.Lines); err != nil {
			return err
		}
		if req.Kind == "order" {
			if err := inventory.MoveStock(r.Context(), tx, p, id, -1, "pedido "+num); err != nil {
				return err
			}
		}
		h.Audit(r.Context(), tx, p, "create", req.Kind, id, map[string]string{"number": num})
		doc, err = h.loadDocument(r.Context(), tx, p.TenantID, id)
		return err
	})
	if err != nil {
		h.Fail(w, r, err)
		return
	}
	httpx.JSON(w, http.StatusCreated, doc)
}

// lockDoc lee kind y estado del documento con bloqueo de fila.
func lockDoc(ctx context.Context, tx pgx.Tx, tenantID, id string) (kind, status, number string, err error) {
	err = tx.QueryRow(ctx, `SELECT kind, status, number FROM documents WHERE id=$1 AND tenant_id=$2 FOR UPDATE`, id, tenantID).
		Scan(&kind, &status, &number)
	return
}

func (h *Handler) updateDocument(w http.ResponseWriter, r *http.Request) {
	p := httpx.Principal(r)
	id, err := httpx.PathID(r)
	if err != nil {
		h.Fail(w, r, err)
		return
	}
	var req docReq
	if err := httpx.Decode(r, &req); err != nil {
		h.Fail(w, r, err)
		return
	}
	issue, err := parseDate(req.IssueDate, "fecha de emisión")
	if err != nil {
		h.Fail(w, r, err)
		return
	}
	due, err := parseDate(req.DueDate, "fecha de vencimiento")
	if err != nil {
		h.Fail(w, r, err)
		return
	}
	if err := httpx.EnsureOwned(r.Context(), h.DB, p.TenantID, "contacts", &req.ContactID, "cliente"); err != nil || req.ContactID == "" {
		if err == nil {
			err = httpx.Errf(http.StatusBadRequest, "el cliente es obligatorio")
		}
		h.Fail(w, r, err)
		return
	}
	if err := prepareLines(r.Context(), h.DB, p.TenantID, h.TenantTax(r.Context(), p.TenantID), req.Lines); err != nil {
		h.Fail(w, r, err)
		return
	}
	var doc Document
	err = pgx.BeginFunc(r.Context(), h.DB, func(tx pgx.Tx) error {
		kind, status, _, err := lockDoc(r.Context(), tx, p.TenantID, id)
		if err != nil {
			return err
		}
		if kind != "quote" || (status != "draft" && status != "sent") {
			return httpx.Errf(http.StatusConflict, "solo se editan cotizaciones en borrador o enviadas")
		}
		if _, err := tx.Exec(r.Context(), `UPDATE documents SET contact_id=$2, issue_date=COALESCE($3::date,issue_date), due_date=$4, notes=$5 WHERE id=$1`,
			id, req.ContactID, issue, due, httpx.Trim(req.Notes, 3000)); err != nil {
			return err
		}
		if _, err := tx.Exec(r.Context(), `DELETE FROM document_lines WHERE document_id=$1`, id); err != nil {
			return err
		}
		if err := insertLines(r.Context(), tx, id, req.Lines); err != nil {
			return err
		}
		h.Audit(r.Context(), tx, p, "update", "quote", id, nil)
		doc, err = h.loadDocument(r.Context(), tx, p.TenantID, id)
		return err
	})
	if err != nil {
		h.Fail(w, r, err)
		return
	}
	httpx.JSON(w, http.StatusOK, doc)
}

// transiciones manuales permitidas: kind -> estado actual -> estados destino
var manualTransitions = map[string]map[string][]string{
	"quote": {"draft": {"sent", "accepted", "rejected"}, "sent": {"accepted", "rejected", "draft"}, "rejected": {"draft"}},
	"order": {"confirmed": {"delivered"}},
}

func (h *Handler) setStatus(w http.ResponseWriter, r *http.Request) {
	p := httpx.Principal(r)
	id, err := httpx.PathID(r)
	if err != nil {
		h.Fail(w, r, err)
		return
	}
	var req struct {
		Status string `json:"status"`
	}
	if err := httpx.Decode(r, &req); err != nil {
		h.Fail(w, r, err)
		return
	}
	var doc Document
	err = pgx.BeginFunc(r.Context(), h.DB, func(tx pgx.Tx) error {
		kind, status, _, err := lockDoc(r.Context(), tx, p.TenantID, id)
		if err != nil {
			return err
		}
		allowed := false
		for _, st := range manualTransitions[kind][status] {
			if st == req.Status {
				allowed = true
			}
		}
		if !allowed {
			return httpx.Errf(http.StatusConflict, fmt.Sprintf("no se puede pasar de %s a %s", status, req.Status))
		}
		if _, err := tx.Exec(r.Context(), `UPDATE documents SET status=$2, updated_at=now() WHERE id=$1`, id, req.Status); err != nil {
			return err
		}
		h.Audit(r.Context(), tx, p, "status", kind, id, map[string]string{"from": status, "to": req.Status})
		doc, err = h.loadDocument(r.Context(), tx, p.TenantID, id)
		return err
	})
	if err != nil {
		h.Fail(w, r, err)
		return
	}
	httpx.JSON(w, http.StatusOK, doc)
}

// convertDocument: cotización → pedido (descuenta stock) y pedido → factura.
func (h *Handler) convertDocument(w http.ResponseWriter, r *http.Request) {
	p := httpx.Principal(r)
	id, err := httpx.PathID(r)
	if err != nil {
		h.Fail(w, r, err)
		return
	}
	var req struct {
		DueDays int `json:"due_days"`
	}
	_ = httpx.Decode(r, &req) // el cuerpo es opcional
	if req.DueDays <= 0 || req.DueDays > 365 {
		req.DueDays = 30
	}
	var doc Document
	err = pgx.BeginFunc(r.Context(), h.DB, func(tx pgx.Tx) error {
		kind, status, number, err := lockDoc(r.Context(), tx, p.TenantID, id)
		if err != nil {
			return err
		}
		var target, newStatus, srcStatus string
		switch {
		case kind == "quote" && (status == "draft" || status == "sent" || status == "accepted"):
			target, newStatus, srcStatus = "order", "confirmed", "converted"
		case kind == "order" && (status == "confirmed" || status == "delivered"):
			target, newStatus, srcStatus = "invoice", "issued", "invoiced"
		default:
			return httpx.Errf(http.StatusConflict, fmt.Sprintf("el documento %s (%s) no se puede convertir", number, status))
		}
		num, err := nextNumber(r.Context(), tx, p.TenantID, target)
		if err != nil {
			return err
		}
		var newID string
		if err := tx.QueryRow(r.Context(), `INSERT INTO documents(tenant_id,kind,number,status,contact_id,source_id,issue_date,due_date,notes,owner_id)
			SELECT tenant_id, $3, $4, $5, contact_id, id, current_date,
			       CASE WHEN $3='invoice' THEN current_date + $6::int END, notes, $7
			FROM documents WHERE id=$1 AND tenant_id=$2 RETURNING id`,
			id, p.TenantID, target, num, newStatus, req.DueDays, p.UserID).Scan(&newID); err != nil {
			return err
		}
		if _, err := tx.Exec(r.Context(), `INSERT INTO document_lines(document_id,position,product_id,description,qty,unit_price,discount_pct,tax_rate)
			SELECT $2, position, product_id, description, qty, unit_price, discount_pct, tax_rate FROM document_lines WHERE document_id=$1`,
			id, newID); err != nil {
			return err
		}
		if err := recalcTotals(r.Context(), tx, newID); err != nil {
			return err
		}
		if target == "order" {
			if err := inventory.MoveStock(r.Context(), tx, p, newID, -1, "pedido "+num); err != nil {
				return err
			}
		}
		if _, err := tx.Exec(r.Context(), `UPDATE documents SET status=$2, updated_at=now() WHERE id=$1`, id, srcStatus); err != nil {
			return err
		}
		h.Audit(r.Context(), tx, p, "convert", kind, id, map[string]string{"from": number, "to": num})
		doc, err = h.loadDocument(r.Context(), tx, p.TenantID, newID)
		return err
	})
	if err != nil {
		h.Fail(w, r, err)
		return
	}
	httpx.JSON(w, http.StatusCreated, doc)
}

// cancelDocument: anula un pedido (devuelve stock) o una factura sin pagos (el pedido vuelve a facturable).
func (h *Handler) cancelDocument(w http.ResponseWriter, r *http.Request) {
	p := httpx.Principal(r)
	id, err := httpx.PathID(r)
	if err != nil {
		h.Fail(w, r, err)
		return
	}
	var doc Document
	err = pgx.BeginFunc(r.Context(), h.DB, func(tx pgx.Tx) error {
		kind, status, number, err := lockDoc(r.Context(), tx, p.TenantID, id)
		if err != nil {
			return err
		}
		switch {
		case kind == "order" && (status == "confirmed" || status == "delivered"):
			if err := inventory.MoveStock(r.Context(), tx, p, id, +1, "anulación "+number); err != nil {
				return err
			}
			if _, err := tx.Exec(r.Context(), `UPDATE documents SET status='cancelled', updated_at=now() WHERE id=$1`, id); err != nil {
				return err
			}
		case kind == "invoice" && status == "issued":
			if _, err := tx.Exec(r.Context(), `UPDATE documents SET status='void', updated_at=now() WHERE id=$1`, id); err != nil {
				return err
			}
			if _, err := tx.Exec(r.Context(), `UPDATE documents SET status='confirmed', updated_at=now()
				WHERE id=(SELECT source_id FROM documents WHERE id=$1) AND kind='order' AND status='invoiced'`, id); err != nil {
				return err
			}
		case kind == "invoice" && (status == "partial" || status == "paid"):
			return httpx.Errf(http.StatusConflict, "la factura tiene pagos registrados; no se puede anular")
		default:
			return httpx.Errf(http.StatusConflict, fmt.Sprintf("el documento %s (%s) no se puede anular", number, status))
		}
		h.Audit(r.Context(), tx, p, "cancel", kind, id, map[string]string{"number": number})
		doc, err = h.loadDocument(r.Context(), tx, p.TenantID, id)
		return err
	})
	if err != nil {
		h.Fail(w, r, err)
		return
	}
	httpx.JSON(w, http.StatusOK, doc)
}

func (h *Handler) addPayment(w http.ResponseWriter, r *http.Request) {
	p := httpx.Principal(r)
	id, err := httpx.PathID(r)
	if err != nil {
		h.Fail(w, r, err)
		return
	}
	var req struct {
		Amount    float64 `json:"amount"`
		Method    string  `json:"method"`
		Reference string  `json:"reference"`
		PaidAt    string  `json:"paid_at"`
	}
	if err := httpx.Decode(r, &req); err != nil {
		h.Fail(w, r, err)
		return
	}
	req.Amount = httpx.Round2(req.Amount)
	if req.Amount <= 0 {
		httpx.Error(w, http.StatusBadRequest, "el monto debe ser mayor que cero")
		return
	}
	switch req.Method {
	case "cash", "transfer", "card", "other":
	case "":
		req.Method = "transfer"
	default:
		httpx.Error(w, http.StatusBadRequest, "método de pago inválido")
		return
	}
	paidAt, err := parseDate(req.PaidAt, "fecha de pago")
	if err != nil {
		h.Fail(w, r, err)
		return
	}
	var doc Document
	err = pgx.BeginFunc(r.Context(), h.DB, func(tx pgx.Tx) error {
		kind, status, number, err := lockDoc(r.Context(), tx, p.TenantID, id)
		if err != nil {
			return err
		}
		if kind != "invoice" || (status != "issued" && status != "partial") {
			return httpx.Errf(http.StatusConflict, "solo se registran pagos en facturas pendientes")
		}
		var balance float64
		if err := tx.QueryRow(r.Context(), `SELECT (total-paid_total)::float8 FROM documents WHERE id=$1`, id).Scan(&balance); err != nil {
			return err
		}
		if req.Amount > httpx.Round2(balance)+0.001 {
			return httpx.Errf(http.StatusBadRequest, fmt.Sprintf("el pago supera el saldo pendiente (%.2f)", balance))
		}
		if _, err := tx.Exec(r.Context(), `INSERT INTO payments(tenant_id,invoice_id,amount,method,reference,paid_at)
			VALUES ($1,$2,$3,$4,$5,COALESCE($6::date,current_date))`, p.TenantID, id, req.Amount, req.Method, httpx.Trim(req.Reference, 120), paidAt); err != nil {
			return err
		}
		if _, err := tx.Exec(r.Context(), `UPDATE documents SET paid_total=paid_total+$2,
			status = CASE WHEN paid_total+$2 >= total THEN 'paid' ELSE 'partial' END, updated_at=now() WHERE id=$1`, id, req.Amount); err != nil {
			return err
		}
		h.Audit(r.Context(), tx, p, "payment", "invoice", id, map[string]any{"number": number, "amount": req.Amount})
		doc, err = h.loadDocument(r.Context(), tx, p.TenantID, id)
		return err
	})
	if err != nil {
		h.Fail(w, r, err)
		return
	}
	httpx.JSON(w, http.StatusCreated, doc)
}
