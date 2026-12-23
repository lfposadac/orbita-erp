package purchases

import (
	"context"
	"errors"
	"fmt"
	"net/http"
	"strings"
	"time"

	"github.com/jackc/pgx/v5"

	"orbita/internal/modules/inventory"
	"orbita/internal/platform/httpx"
)

type Order struct {
	ID           string    `json:"id"`
	Number       string    `json:"number"`
	Status       string    `json:"status"`
	SupplierID   string    `json:"supplier_id"`
	SupplierName string    `json:"supplier_name"`
	IssueDate    string    `json:"issue_date"`
	ExpectedDate *string   `json:"expected_date"`
	Notes        string    `json:"notes"`
	Subtotal     float64   `json:"subtotal"`
	TaxTotal     float64   `json:"tax_total"`
	Total        float64   `json:"total"`
	CreatedAt    time.Time `json:"created_at"`
	Lines        []Line    `json:"lines,omitempty"`
}

type Line struct {
	ID           string  `json:"id"`
	ProductID    string  `json:"product_id"`
	SKU          string  `json:"sku"`
	Description  string  `json:"description"`
	Qty          float64 `json:"qty"`
	ReceivedQty  float64 `json:"received_qty"`
	UnitCost     float64 `json:"unit_cost"`
	TaxRate      float64 `json:"tax_rate"`
	LineSubtotal float64 `json:"line_subtotal"`
	LineTax      float64 `json:"line_tax"`
}

type lineReq struct {
	ProductID   string   `json:"product_id"`
	Description string   `json:"description"`
	Qty         float64  `json:"qty"`
	UnitCost    *float64 `json:"unit_cost"`
	TaxRate     *float64 `json:"tax_rate"`
}

type orderReq struct {
	SupplierID   string    `json:"supplier_id"`
	ExpectedDate *string   `json:"expected_date"`
	Notes        string    `json:"notes"`
	Lines        []lineReq `json:"lines"`
}

type receiveLineReq struct {
	LineID string  `json:"line_id"`
	Qty    float64 `json:"qty"`
}

const orderSelect = `SELECT o.id, o.number, o.status, o.supplier_id, c.name, to_char(o.issue_date,'YYYY-MM-DD'),
	to_char(o.expected_date,'YYYY-MM-DD'), o.notes, o.subtotal::float8, o.tax_total::float8, o.total::float8, o.created_at
	FROM purchase_orders o JOIN contacts c ON c.id=o.supplier_id `

func scanOrder(row pgx.Row) (Order, error) {
	var o Order
	err := row.Scan(&o.ID, &o.Number, &o.Status, &o.SupplierID, &o.SupplierName, &o.IssueDate, &o.ExpectedDate,
		&o.Notes, &o.Subtotal, &o.TaxTotal, &o.Total, &o.CreatedAt)
	return o, err
}

func (h *Handler) list(w http.ResponseWriter, r *http.Request) {
	p := httpx.Principal(r)
	limit, offset := httpx.Paging(r)
	qp := r.URL.Query()
	status, q, supplier := qp.Get("status"), strings.TrimSpace(qp.Get("q")), qp.Get("supplier_id")
	if supplier != "" && !httpx.ValidUUID(supplier) {
		httpx.JSON(w, http.StatusOK, []Order{})
		return
	}
	rows, err := h.DB.Query(r.Context(), orderSelect+`
		WHERE o.tenant_id=$1 AND ($2='' OR o.status=$2)
		  AND ($3='' OR o.number ILIKE '%'||$3||'%' OR c.name ILIKE '%'||$3||'%')
		  AND ($4='' OR o.supplier_id::text=$4)
		ORDER BY o.issue_date DESC, o.created_at DESC LIMIT $5 OFFSET $6`,
		p.TenantID, status, q, supplier, limit, offset)
	if err != nil {
		h.Fail(w, r, err)
		return
	}
	out, err := pgx.CollectRows(rows, func(row pgx.CollectableRow) (Order, error) { return scanOrder(row) })
	if err != nil {
		h.Fail(w, r, err)
		return
	}
	httpx.JSON(w, http.StatusOK, out)
}

func loadOrder(ctx context.Context, q httpx.Querier, tenantID, id string) (Order, error) {
	o, err := scanOrder(q.QueryRow(ctx, orderSelect+`WHERE o.id=$1 AND o.tenant_id=$2`, id, tenantID))
	if err != nil {
		return o, err
	}
	rows, err := q.Query(ctx, `SELECT l.id, l.product_id, p.sku, l.description, l.qty::float8, l.received_qty::float8,
		l.unit_cost::float8, l.tax_rate::float8, l.line_subtotal::float8, l.line_tax::float8
		FROM purchase_order_lines l JOIN products p ON p.id=l.product_id WHERE l.order_id=$1 ORDER BY l.position`, id)
	if err != nil {
		return o, err
	}
	o.Lines, err = pgx.CollectRows(rows, func(row pgx.CollectableRow) (Line, error) {
		var l Line
		err := row.Scan(&l.ID, &l.ProductID, &l.SKU, &l.Description, &l.Qty, &l.ReceivedQty, &l.UnitCost, &l.TaxRate, &l.LineSubtotal, &l.LineTax)
		return l, err
	})
	return o, err
}

func (h *Handler) get(w http.ResponseWriter, r *http.Request) {
	p := httpx.Principal(r)
	id, err := httpx.PathID(r)
	if err != nil {
		h.Fail(w, r, err)
		return
	}
	o, err := loadOrder(r.Context(), h.DB, p.TenantID, id)
	if err != nil {
		h.Fail(w, r, err)
		return
	}
	httpx.JSON(w, http.StatusOK, o)
}

// validate revisa el proveedor, la fecha y las líneas, y completa las líneas
// con los datos del catálogo. Todo ID pasa por EnsureOwned o por un filtro de
// tenant: nadie puede comprarle a un contacto ni un producto de otra empresa.
func (h *Handler) validate(ctx context.Context, q httpx.Querier, tenantID string, req *orderReq) error {
	if err := httpx.EnsureOwned(ctx, q, tenantID, "contacts", &req.SupplierID, "proveedor"); err != nil {
		return err
	}
	if req.SupplierID == "" {
		return httpx.Errf(http.StatusBadRequest, "elige el proveedor")
	}
	req.Notes = httpx.Trim(req.Notes, 2000)
	if req.ExpectedDate != nil && *req.ExpectedDate != "" {
		if _, err := time.Parse(time.DateOnly, *req.ExpectedDate); err != nil {
			return httpx.Errf(http.StatusBadRequest, "fecha de entrega inválida (AAAA-MM-DD)")
		}
	} else {
		req.ExpectedDate = nil
	}
	if err := checkLineCount(len(req.Lines)); err != nil {
		return err
	}
	for i := range req.Lines {
		l, n := &req.Lines[i], i+1
		if err := checkLineInput(n, l); err != nil {
			return err
		}
		var prod productDefaults
		err := q.QueryRow(ctx, `SELECT name, cost::float8, tax_rate::float8, active FROM products WHERE id=$1 AND tenant_id=$2`,
			l.ProductID, tenantID).Scan(&prod.Name, &prod.Cost, &prod.TaxRate, &prod.Active)
		if errors.Is(err, pgx.ErrNoRows) {
			return httpx.Errf(http.StatusBadRequest, fmt.Sprintf("línea %d: el producto no existe", n))
		}
		if err != nil {
			return err
		}
		if err := completeLine(n, l, prod); err != nil {
			return err
		}
	}
	return nil
}

func insertLines(ctx context.Context, tx pgx.Tx, orderID string, lines []lineReq) error {
	for i, l := range lines {
		if _, err := tx.Exec(ctx, `INSERT INTO purchase_order_lines(order_id,position,product_id,description,qty,unit_cost,tax_rate)
			VALUES ($1,$2,$3,$4,$5,$6,$7)`, orderID, i+1, l.ProductID, l.Description, l.Qty, *l.UnitCost, *l.TaxRate); err != nil {
			return err
		}
	}
	_, err := tx.Exec(ctx, `UPDATE purchase_orders o SET subtotal=t.sub, tax_total=t.tax, total=t.sub+t.tax, updated_at=now()
		FROM (SELECT COALESCE(sum(line_subtotal),0) sub, COALESCE(sum(line_tax),0) tax FROM purchase_order_lines WHERE order_id=$1) t
		WHERE o.id=$1`, orderID)
	return err
}

func nextNumber(ctx context.Context, tx pgx.Tx, tenantID string) (string, error) {
	var n int
	err := tx.QueryRow(ctx, `INSERT INTO doc_sequences(tenant_id,kind,next) VALUES ($1,'purchase',2)
		ON CONFLICT (tenant_id,kind) DO UPDATE SET next=doc_sequences.next+1 RETURNING next-1`, tenantID).Scan(&n)
	return docNumber(n), err
}

func (h *Handler) create(w http.ResponseWriter, r *http.Request) {
	p := httpx.Principal(r)
	var req orderReq
	if err := httpx.Decode(r, &req); err != nil {
		h.Fail(w, r, err)
		return
	}
	var o Order
	err := pgx.BeginFunc(r.Context(), h.DB, func(tx pgx.Tx) error {
		if err := h.validate(r.Context(), tx, p.TenantID, &req); err != nil {
			return err
		}
		num, err := nextNumber(r.Context(), tx, p.TenantID)
		if err != nil {
			return err
		}
		var id string
		if err := tx.QueryRow(r.Context(), `INSERT INTO purchase_orders(tenant_id,number,supplier_id,expected_date,notes,owner_id)
			VALUES ($1,$2,$3,$4,$5,$6) RETURNING id`, p.TenantID, num, req.SupplierID, req.ExpectedDate, req.Notes, p.UserID).Scan(&id); err != nil {
			return err
		}
		if err := insertLines(r.Context(), tx, id, req.Lines); err != nil {
			return err
		}
		h.Audit(r.Context(), tx, p, "create", "purchase_order", id, map[string]any{"number": num})
		o, err = loadOrder(r.Context(), tx, p.TenantID, id)
		return err
	})
	if err != nil {
		h.Fail(w, r, err)
		return
	}
	httpx.JSON(w, http.StatusCreated, o)
}

// lock bloquea la orden y devuelve su estado y número.
func lock(ctx context.Context, tx pgx.Tx, tenantID, id string) (status, number string, err error) {
	err = tx.QueryRow(ctx, `SELECT status, number FROM purchase_orders WHERE id=$1 AND tenant_id=$2 FOR UPDATE`, id, tenantID).Scan(&status, &number)
	if errors.Is(err, pgx.ErrNoRows) {
		err = httpx.Errf(http.StatusNotFound, "no encontrado")
	}
	return
}

func (h *Handler) update(w http.ResponseWriter, r *http.Request) {
	p := httpx.Principal(r)
	id, err := httpx.PathID(r)
	if err != nil {
		h.Fail(w, r, err)
		return
	}
	var req orderReq
	if err := httpx.Decode(r, &req); err != nil {
		h.Fail(w, r, err)
		return
	}
	var o Order
	err = pgx.BeginFunc(r.Context(), h.DB, func(tx pgx.Tx) error {
		status, number, err := lock(r.Context(), tx, p.TenantID, id)
		if err != nil {
			return err
		}
		if !editable(status) {
			return httpx.Errf(http.StatusConflict, "solo se edita una orden en borrador ("+number+")")
		}
		if err := h.validate(r.Context(), tx, p.TenantID, &req); err != nil {
			return err
		}
		if _, err := tx.Exec(r.Context(), `UPDATE purchase_orders SET supplier_id=$2, expected_date=$3, notes=$4 WHERE id=$1`,
			id, req.SupplierID, req.ExpectedDate, req.Notes); err != nil {
			return err
		}
		if _, err := tx.Exec(r.Context(), `DELETE FROM purchase_order_lines WHERE order_id=$1`, id); err != nil {
			return err
		}
		if err := insertLines(r.Context(), tx, id, req.Lines); err != nil {
			return err
		}
		h.Audit(r.Context(), tx, p, "update", "purchase_order", id, nil)
		o, err = loadOrder(r.Context(), tx, p.TenantID, id)
		return err
	})
	if err != nil {
		h.Fail(w, r, err)
		return
	}
	httpx.JSON(w, http.StatusOK, o)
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
	var o Order
	err = pgx.BeginFunc(r.Context(), h.DB, func(tx pgx.Tx) error {
		status, _, err := lock(r.Context(), tx, p.TenantID, id)
		if err != nil {
			return err
		}
		if !canSetStatus(status, req.Status) {
			return httpx.Errf(http.StatusConflict, "cambio de estado no permitido")
		}
		if _, err := tx.Exec(r.Context(), `UPDATE purchase_orders SET status=$2, updated_at=now() WHERE id=$1`, id, req.Status); err != nil {
			return err
		}
		h.Audit(r.Context(), tx, p, "status", "purchase_order", id, map[string]any{"from": status, "to": req.Status})
		o, err = loadOrder(r.Context(), tx, p.TenantID, id)
		return err
	})
	if err != nil {
		h.Fail(w, r, err)
		return
	}
	httpx.JSON(w, http.StatusOK, o)
}

// receive registra mercancía recibida: suma inventario (con costo promedio) y
// deja la orden recibida o parcial. Todo en una transacción con la orden y
// cada producto bloqueados.
func (h *Handler) receive(w http.ResponseWriter, r *http.Request) {
	p := httpx.Principal(r)
	id, err := httpx.PathID(r)
	if err != nil {
		h.Fail(w, r, err)
		return
	}
	var req struct {
		Lines []receiveLineReq `json:"lines"`
	}
	if r.ContentLength != 0 {
		if err := httpx.Decode(r, &req); err != nil {
			h.Fail(w, r, err)
			return
		}
	}
	var o Order
	err = pgx.BeginFunc(r.Context(), h.DB, func(tx pgx.Tx) error {
		status, number, err := lock(r.Context(), tx, p.TenantID, id)
		if err != nil {
			return err
		}
		if err := checkReceivable(status, number); err != nil {
			return err
		}
		rows, err := tx.Query(r.Context(), `SELECT id, product_id, qty::float8, received_qty::float8, unit_cost::float8
			FROM purchase_order_lines WHERE order_id=$1 ORDER BY product_id, position`, id)
		if err != nil {
			return err
		}
		lines, err := pgx.CollectRows(rows, func(row pgx.CollectableRow) (pendingLine, error) {
			var l pendingLine
			err := row.Scan(&l.ID, &l.ProductID, &l.Qty, &l.ReceivedQty, &l.UnitCost)
			return l, err
		})
		if err != nil {
			return err
		}
		plan, err := planReceipt(lines, req.Lines)
		if err != nil {
			return err
		}
		// Las líneas van ordenadas por producto: los bloqueos se toman siempre en
		// el mismo orden y dos recepciones simultáneas no se bloquean entre sí.
		for _, rc := range plan {
			if _, err := tx.Exec(r.Context(), `UPDATE purchase_order_lines SET received_qty=received_qty+$2 WHERE id=$1`, rc.Line.ID, rc.Qty); err != nil {
				return err
			}
			if _, err := inventory.ReceiveStock(r.Context(), tx, p, rc.Line.ProductID, rc.Qty, rc.Line.UnitCost, "compra "+number, id); err != nil {
				return err
			}
		}
		next := statusAfterReceipt(lines, plan)
		if _, err := tx.Exec(r.Context(), `UPDATE purchase_orders SET status=$2, updated_at=now() WHERE id=$1`, id, next); err != nil {
			return err
		}
		h.Audit(r.Context(), tx, p, "receive", "purchase_order", id, map[string]any{"lines": len(plan), "status": next})
		o, err = loadOrder(r.Context(), tx, p.TenantID, id)
		return err
	})
	if err != nil {
		h.Fail(w, r, err)
		return
	}
	httpx.JSON(w, http.StatusOK, o)
}

func (h *Handler) cancel(w http.ResponseWriter, r *http.Request) {
	p := httpx.Principal(r)
	id, err := httpx.PathID(r)
	if err != nil {
		h.Fail(w, r, err)
		return
	}
	var o Order
	err = pgx.BeginFunc(r.Context(), h.DB, func(tx pgx.Tx) error {
		status, number, err := lock(r.Context(), tx, p.TenantID, id)
		if err != nil {
			return err
		}
		if err := checkCancellable(status, number); err != nil {
			return err
		}
		if _, err := tx.Exec(r.Context(), `UPDATE purchase_orders SET status='cancelled', updated_at=now() WHERE id=$1`, id); err != nil {
			return err
		}
		h.Audit(r.Context(), tx, p, "cancel", "purchase_order", id, nil)
		o, err = loadOrder(r.Context(), tx, p.TenantID, id)
		return err
	})
	if err != nil {
		h.Fail(w, r, err)
		return
	}
	httpx.JSON(w, http.StatusOK, o)
}
