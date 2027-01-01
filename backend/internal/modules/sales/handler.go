package sales

import (
	"context"
	"errors"
	"fmt"
	"net/http"
	"orbita/internal/modules/inventory"
	"orbita/internal/platform/httpx"
	"strings"
	"time"

	"github.com/jackc/pgx/v5"
)

// ---------- documentos de venta: cotización → pedido → factura ----------
// Las reglas (qué se permite en cada estado) están en rules.go.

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
	// CreditedQty es lo ya acreditado de esta línea en notas crédito (solo facturas).
	CreditedQty float64 `json:"credited_qty"`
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
	ID          string  `json:"id"`
	Kind        string  `json:"kind"`
	Number      string  `json:"number"`
	Status      string  `json:"status"`
	ContactID   string  `json:"contact_id"`
	ContactName string  `json:"contact_name"`
	ContactTax  string  `json:"contact_tax_id"`
	SourceID    *string `json:"source_id"`
	IssueDate   string  `json:"issue_date"`
	DueDate     *string `json:"due_date"`
	Notes       string  `json:"notes"`
	Subtotal    float64 `json:"subtotal"`
	TaxTotal    float64 `json:"tax_total"`
	Total       float64 `json:"total"`
	PaidTotal   float64 `json:"paid_total"`
	// CreditedTotal es la suma de las notas crédito de una factura.
	CreditedTotal float64 `json:"credited_total"`
	// Balance es lo que falta por cobrar; negativo es un saldo a favor del cliente.
	Balance   float64   `json:"balance"`
	Overdue   bool      `json:"overdue"`
	OwnerName string    `json:"owner_name"`
	CreatedAt time.Time `json:"created_at"`
	Lines     []Line    `json:"lines,omitempty"`
	Payments  []Payment `json:"payments,omitempty"`
	Related   []DocRef  `json:"related,omitempty"`
	// EInvoice es el resumen de la factura o nota crédito electrónica, si ya se generó (módulo einvoicing).
	EInvoice *EInvoiceRef `json:"einvoice,omitempty"`
}

type EInvoiceRef struct {
	Number      string `json:"number"`
	CUFE        string `json:"cufe"`
	Status      string `json:"status"`
	Environment string `json:"environment"`
}

const docSelect = `SELECT d.id, d.kind, d.number, d.status, d.contact_id, c.name, c.tax_id, d.source_id,
	to_char(d.issue_date,'YYYY-MM-DD'), to_char(d.due_date,'YYYY-MM-DD'), d.notes,
	d.subtotal::float8, d.tax_total::float8, d.total::float8, d.paid_total::float8, d.credited_total::float8,
	(d.kind IN ('invoice','debit_note') AND d.status IN ('issued','partial') AND d.due_date < current_date),
	COALESCE(u.name,''), d.created_at
	FROM documents d JOIN contacts c ON c.id=d.contact_id LEFT JOIN users u ON u.id=d.owner_id `

func scanDoc(row pgx.Row) (Document, error) {
	var d Document
	err := row.Scan(&d.ID, &d.Kind, &d.Number, &d.Status, &d.ContactID, &d.ContactName, &d.ContactTax, &d.SourceID,
		&d.IssueDate, &d.DueDate, &d.Notes, &d.Subtotal, &d.TaxTotal, &d.Total, &d.PaidTotal, &d.CreditedTotal, &d.Overdue, &d.OwnerName, &d.CreatedAt)
	d.Balance = balance(d.Total, d.PaidTotal+d.CreditedTotal)
	if d.Kind == KindCreditNote {
		d.Balance = 0 // una nota crédito no se cobra
	}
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
		  AND (NOT $6 OR (d.kind IN ('invoice','debit_note') AND d.status IN ('issued','partial') AND d.due_date < current_date))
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
		l.discount_pct::float8, l.tax_rate::float8, l.line_subtotal::float8, l.line_tax::float8,
		(SELECT COALESCE(sum(c.qty),0)::float8 FROM document_lines c WHERE c.source_line_id=l.id)
		FROM document_lines l LEFT JOIN products p ON p.id=l.product_id WHERE l.document_id=$1 ORDER BY l.position`, id)
	if err != nil {
		return d, err
	}
	d.Lines, err = pgx.CollectRows(rows, func(row pgx.CollectableRow) (Line, error) {
		var l Line
		err := row.Scan(&l.ID, &l.ProductID, &l.SKU, &l.Description, &l.Qty, &l.UnitPrice, &l.DiscountPct, &l.TaxRate, &l.Subtotal, &l.Tax, &l.CreditedQty)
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
	if err != nil || (d.Kind != KindInvoice && d.Kind != KindCreditNote && d.Kind != KindDebitNote) {
		return d, err
	}
	var e EInvoiceRef
	err = q.QueryRow(ctx, `SELECT number, cufe, status, environment FROM einvoices WHERE document_id=$1 AND tenant_id=$2`, id, tenantID).
		Scan(&e.Number, &e.CUFE, &e.Status, &e.Environment)
	switch {
	case errors.Is(err, pgx.ErrNoRows):
		return d, nil
	case err != nil:
		return d, err
	}
	d.EInvoice = &e
	return d, nil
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
	if err := checkLineCount(len(lines)); err != nil {
		return err
	}
	for i := range lines {
		l, n := &lines[i], i+1
		if err := checkLineInput(n, l); err != nil {
			return err
		}
		var prod *productDefaults
		if l.ProductID != nil {
			var p productDefaults
			err := q.QueryRow(ctx, `SELECT name, unit_price::float8, tax_rate::float8, active FROM products WHERE id=$1 AND tenant_id=$2`,
				*l.ProductID, tenantID).Scan(&p.Name, &p.Price, &p.TaxRate, &p.Active)
			if err != nil {
				return httpx.Errf(http.StatusBadRequest, fmt.Sprintf("línea %d: el producto no existe", n))
			}
			prod = &p
		}
		if err := completeLine(n, l, prod, defaultTax); err != nil {
			return err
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
	return docNumber(kind, n), err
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
	status, err := initialStatus(req.Kind)
	if err != nil {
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
		if req.Kind == KindOrder {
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
		if !editable(kind, status) {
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
		if !canSetStatus(kind, status, req.Status) {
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
	req.DueDays = dueDays(req.DueDays)
	var doc Document
	err = pgx.BeginFunc(r.Context(), h.DB, func(tx pgx.Tx) error {
		kind, status, number, err := lockDoc(r.Context(), tx, p.TenantID, id)
		if err != nil {
			return err
		}
		conv, err := conversionFor(kind, status, number)
		if err != nil {
			return err
		}
		num, err := nextNumber(r.Context(), tx, p.TenantID, conv.Target)
		if err != nil {
			return err
		}
		var newID string
		if err := tx.QueryRow(r.Context(), `INSERT INTO documents(tenant_id,kind,number,status,contact_id,source_id,issue_date,due_date,notes,owner_id)
			SELECT tenant_id, $3, $4, $5, contact_id, id, current_date,
			       CASE WHEN $6 THEN current_date + $7::int END, notes, $8
			FROM documents WHERE id=$1 AND tenant_id=$2 RETURNING id`,
			id, p.TenantID, conv.Target, num, conv.TargetStatus, conv.HasDueDate, req.DueDays, p.UserID).Scan(&newID); err != nil {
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
		if conv.MovesStock {
			if err := inventory.MoveStock(r.Context(), tx, p, newID, -1, "pedido "+num); err != nil {
				return err
			}
		}
		if _, err := tx.Exec(r.Context(), `UPDATE documents SET status=$2, updated_at=now() WHERE id=$1`, id, conv.SourceStatus); err != nil {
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
		action, err := cancellationFor(kind, status, number)
		if err != nil {
			return err
		}
		switch action {
		case cancelOrder:
			if err := inventory.MoveStock(r.Context(), tx, p, id, +1, "anulación "+number); err != nil {
				return err
			}
			if _, err := tx.Exec(r.Context(), `UPDATE documents SET status='cancelled', updated_at=now() WHERE id=$1`, id); err != nil {
				return err
			}
		case voidInvoice:
			// Ante la DIAN una factura electrónica ya existe: no se anula, se corrige con una nota crédito.
			var electronic bool
			if err := tx.QueryRow(r.Context(), `SELECT EXISTS(SELECT 1 FROM einvoices WHERE document_id=$1)`, id).Scan(&electronic); err != nil {
				return err
			}
			if electronic {
				return httpx.Errf(http.StatusConflict, "la factura ya se emitió como factura electrónica: no se anula, se corrige con una nota crédito")
			}
			if _, err := tx.Exec(r.Context(), `UPDATE documents SET status='void', updated_at=now() WHERE id=$1`, id); err != nil {
				return err
			}
			if _, err := tx.Exec(r.Context(), `UPDATE documents SET status='confirmed', updated_at=now()
				WHERE id=(SELECT source_id FROM documents WHERE id=$1) AND kind='order' AND status='invoiced'`, id); err != nil {
				return err
			}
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
	req.Amount, req.Method, err = normalizePayment(req.Amount, req.Method)
	if err != nil {
		h.Fail(w, r, err)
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
		if err := checkPayable(kind, status); err != nil {
			return err
		}
		var total, paid, credited float64
		if err := tx.QueryRow(r.Context(), `SELECT total::float8, paid_total::float8, credited_total::float8 FROM documents WHERE id=$1`, id).
			Scan(&total, &paid, &credited); err != nil {
			return err
		}
		// Lo acreditado con notas crédito ya no se cobra.
		newStatus, err := applyPayment(total-credited, paid, req.Amount)
		if err != nil {
			return err
		}
		if _, err := tx.Exec(r.Context(), `INSERT INTO payments(tenant_id,invoice_id,amount,method,reference,paid_at)
			VALUES ($1,$2,$3,$4,$5,COALESCE($6::date,current_date))`, p.TenantID, id, req.Amount, req.Method, httpx.Trim(req.Reference, maxPaymentRefLn), paidAt); err != nil {
			return err
		}
		if _, err := tx.Exec(r.Context(), `UPDATE documents SET paid_total=paid_total+$2, status=$3, updated_at=now() WHERE id=$1`,
			id, req.Amount, newStatus); err != nil {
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

// createCreditNote corrige una factura con una nota crédito: acredita
// cantidades de sus líneas (con el mismo precio, descuento e IVA), puede
// devolver la mercancía al inventario y deja la factura con su nuevo saldo.
// La factura no cambia; ante la DIAN una factura electrónica solo se corrige así.
func (h *Handler) createCreditNote(w http.ResponseWriter, r *http.Request) {
	p := httpx.Principal(r)
	id, err := httpx.PathID(r)
	if err != nil {
		h.Fail(w, r, err)
		return
	}
	var req struct {
		Reason  string          `json:"reason"`
		Restock bool            `json:"restock"`
		Lines   []creditRequest `json:"lines"`
	}
	if err := httpx.Decode(r, &req); err != nil {
		h.Fail(w, r, err)
		return
	}
	reason, err := checkCreditReason(req.Reason)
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
		if err := checkCreditable(kind, status, number); err != nil {
			return err
		}
		// Lo que queda por acreditar de cada línea. La factura está bloqueada,
		// así que dos notas a la vez no acreditan la misma cantidad.
		rows, err := tx.Query(r.Context(), `SELECT l.id::text, (l.qty - COALESCE((SELECT sum(c.qty) FROM document_lines c WHERE c.source_line_id=l.id),0))::float8
			FROM document_lines l WHERE l.document_id=$1`, id)
		if err != nil {
			return err
		}
		remaining := map[string]float64{}
		var lineID string
		var left float64
		if _, err := pgx.ForEachRow(rows, []any{&lineID, &left}, func() error { remaining[lineID] = left; return nil }); err != nil {
			return err
		}
		if err := checkCreditLines(req.Lines, remaining); err != nil {
			return err
		}

		num, err := nextNumber(r.Context(), tx, p.TenantID, KindCreditNote)
		if err != nil {
			return err
		}
		var ncID string
		if err := tx.QueryRow(r.Context(), `INSERT INTO documents(tenant_id,kind,number,status,contact_id,source_id,issue_date,notes,owner_id)
			SELECT tenant_id,$3,$4,$5,contact_id,id,current_date,$6,$7 FROM documents WHERE id=$1 AND tenant_id=$2 RETURNING id`,
			id, p.TenantID, KindCreditNote, num, StatusIssued, reason, p.UserID).Scan(&ncID); err != nil {
			return err
		}
		for i, l := range req.Lines {
			if _, err := tx.Exec(r.Context(), `INSERT INTO document_lines(document_id,position,product_id,description,qty,unit_price,discount_pct,tax_rate,source_line_id)
				SELECT $1,$2,product_id,description,$3,unit_price,discount_pct,tax_rate,id FROM document_lines WHERE id=$4 AND document_id=$5`,
				ncID, i, l.Qty, l.LineID, id); err != nil {
				return err
			}
		}
		if err := recalcTotals(r.Context(), tx, ncID); err != nil {
			return err
		}
		if req.Restock {
			if err := inventory.MoveStock(r.Context(), tx, p, ncID, +1, "nota crédito "+num); err != nil {
				return err
			}
		}
		var total, paid, credited float64
		if err := tx.QueryRow(r.Context(), `UPDATE documents SET credited_total=(SELECT COALESCE(sum(total),0) FROM documents
			WHERE source_id=$1 AND kind='credit_note'), updated_at=now() WHERE id=$1
			RETURNING total::float8, paid_total::float8, credited_total::float8`, id).Scan(&total, &paid, &credited); err != nil {
			return err
		}
		if _, err := tx.Exec(r.Context(), `UPDATE documents SET status=$2 WHERE id=$1`, id, invoiceStatusAfter(total, paid, credited)); err != nil {
			return err
		}
		h.Audit(r.Context(), tx, p, "create", KindCreditNote, ncID, map[string]any{"number": num, "invoice": number, "restock": req.Restock})
		doc, err = h.loadDocument(r.Context(), tx, p.TenantID, ncID)
		return err
	})
	if err != nil {
		h.Fail(w, r, err)
		return
	}
	httpx.JSON(w, http.StatusCreated, doc)
}

// createDebitNote cobra sobre una factura lo que no se facturó: intereses,
// gastos por cobrar o un mayor valor. Las líneas son nuevas (como en una
// cotización) y la nota queda como su propia cuenta por cobrar, con el mismo
// plazo de la factura contado desde hoy. La factura no cambia.
func (h *Handler) createDebitNote(w http.ResponseWriter, r *http.Request) {
	p := httpx.Principal(r)
	id, err := httpx.PathID(r)
	if err != nil {
		h.Fail(w, r, err)
		return
	}
	var req struct {
		Reason string    `json:"reason"`
		Lines  []lineReq `json:"lines"`
	}
	if err := httpx.Decode(r, &req); err != nil {
		h.Fail(w, r, err)
		return
	}
	reason, err := checkDebitReason(req.Reason)
	if err != nil {
		h.Fail(w, r, err)
		return
	}
	if err := prepareLines(r.Context(), h.DB, p.TenantID, h.TenantTax(r.Context(), p.TenantID), req.Lines); err != nil {
		h.Fail(w, r, err)
		return
	}
	var doc Document
	err = pgx.BeginFunc(r.Context(), h.DB, func(tx pgx.Tx) error {
		kind, status, number, err := lockDoc(r.Context(), tx, p.TenantID, id)
		if err != nil {
			return err
		}
		if err := checkDebitable(kind, status, number); err != nil {
			return err
		}
		num, err := nextNumber(r.Context(), tx, p.TenantID, KindDebitNote)
		if err != nil {
			return err
		}
		var ndID string
		if err := tx.QueryRow(r.Context(), `INSERT INTO documents(tenant_id,kind,number,status,contact_id,source_id,issue_date,due_date,notes,owner_id)
			SELECT tenant_id,$3,$4,$5,contact_id,id,current_date,current_date + GREATEST(COALESCE(due_date - issue_date, 0), 0),$6,$7
			FROM documents WHERE id=$1 AND tenant_id=$2 RETURNING id`,
			id, p.TenantID, KindDebitNote, num, StatusIssued, reason, p.UserID).Scan(&ndID); err != nil {
			return err
		}
		if err := insertLines(r.Context(), tx, ndID, req.Lines); err != nil {
			return err
		}
		h.Audit(r.Context(), tx, p, "create", KindDebitNote, ndID, map[string]any{"number": num, "invoice": number})
		doc, err = h.loadDocument(r.Context(), tx, p.TenantID, ndID)
		return err
	})
	if err != nil {
		h.Fail(w, r, err)
		return
	}
	httpx.JSON(w, http.StatusCreated, doc)
}
