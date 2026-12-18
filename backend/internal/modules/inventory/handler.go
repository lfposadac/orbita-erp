package inventory

import (
	"context"
	"fmt"
	"net/http"
	"strings"
	"time"

	"github.com/jackc/pgx/v5"

	"orbita/internal/platform/auth"
	"orbita/internal/platform/httpx"
)

// ---------- productos e inventario ----------

type Product struct {
	ID          string    `json:"id"`
	SKU         string    `json:"sku"`
	Name        string    `json:"name"`
	Description string    `json:"description"`
	UnitPrice   float64   `json:"unit_price"`
	Cost        float64   `json:"cost"`
	TaxRate     float64   `json:"tax_rate"`
	TrackStock  bool      `json:"track_stock"`
	Stock       float64   `json:"stock"`
	MinStock    float64   `json:"min_stock"`
	Active      bool      `json:"active"`
	LowStock    bool      `json:"low_stock"`
	CreatedAt   time.Time `json:"created_at"`
}

const productSelect = `SELECT id, sku, name, description, unit_price::float8, cost::float8, tax_rate::float8, track_stock,
	stock::float8, min_stock::float8, active, (track_stock AND stock <= min_stock), created_at FROM products `

func scanProduct(row pgx.Row) (Product, error) {
	var p Product
	err := row.Scan(&p.ID, &p.SKU, &p.Name, &p.Description, &p.UnitPrice, &p.Cost, &p.TaxRate, &p.TrackStock,
		&p.Stock, &p.MinStock, &p.Active, &p.LowStock, &p.CreatedAt)
	return p, err
}

func (h *Handler) listProducts(w http.ResponseWriter, r *http.Request) {
	p := httpx.Principal(r)
	limit, offset := httpx.Paging(r)
	q := strings.TrimSpace(r.URL.Query().Get("q"))
	low := r.URL.Query().Get("low") == "1"
	rows, err := h.DB.Query(r.Context(), productSelect+`
		WHERE tenant_id=$1 AND ($2='' OR name ILIKE '%'||$2||'%' OR sku ILIKE '%'||$2||'%')
		  AND (NOT $3 OR (track_stock AND stock <= min_stock))
		ORDER BY active DESC, name LIMIT $4 OFFSET $5`, p.TenantID, q, low, limit, offset)
	if err != nil {
		h.Fail(w, r, err)
		return
	}
	out, err := pgx.CollectRows(rows, func(row pgx.CollectableRow) (Product, error) { return scanProduct(row) })
	if err != nil {
		h.Fail(w, r, err)
		return
	}
	httpx.JSON(w, http.StatusOK, out)
}

type productReq struct {
	SKU         string   `json:"sku"`
	Name        string   `json:"name"`
	Description string   `json:"description"`
	UnitPrice   float64  `json:"unit_price"`
	Cost        float64  `json:"cost"`
	TaxRate     *float64 `json:"tax_rate"`
	TrackStock  *bool    `json:"track_stock"`
	MinStock    float64  `json:"min_stock"`
	Active      *bool    `json:"active"`
	InitialQty  float64  `json:"initial_stock"`
}

func validateProduct(req *productReq, defaultTax float64) error {
	req.SKU = strings.ToUpper(httpx.Trim(req.SKU, 60))
	req.Name, req.Description = httpx.Trim(req.Name, 200), httpx.Trim(req.Description, 2000)
	if req.SKU == "" || req.Name == "" {
		return httpx.Errf(http.StatusBadRequest, "SKU y nombre son obligatorios")
	}
	if req.UnitPrice < 0 || req.Cost < 0 || req.MinStock < 0 || req.InitialQty < 0 || req.UnitPrice > 1e12 {
		return httpx.Errf(http.StatusBadRequest, "precios y cantidades no pueden ser negativos")
	}
	if req.TaxRate == nil {
		req.TaxRate = &defaultTax
	}
	if *req.TaxRate < 0 || *req.TaxRate > 100 {
		return httpx.Errf(http.StatusBadRequest, "IVA inválido")
	}
	t := true
	if req.TrackStock == nil {
		req.TrackStock = &t
	}
	if req.Active == nil {
		req.Active = &t
	}
	return nil
}

func (h *Handler) createProduct(w http.ResponseWriter, r *http.Request) {
	p := httpx.Principal(r)
	var req productReq
	if err := httpx.Decode(r, &req); err != nil {
		h.Fail(w, r, err)
		return
	}
	if err := validateProduct(&req, h.TenantTax(r.Context(), p.TenantID)); err != nil {
		h.Fail(w, r, err)
		return
	}
	var prod Product
	err := pgx.BeginFunc(r.Context(), h.DB, func(tx pgx.Tx) error {
		var id string
		err := tx.QueryRow(r.Context(), `INSERT INTO products(tenant_id,sku,name,description,unit_price,cost,tax_rate,track_stock,stock,min_stock,active)
			VALUES ($1,$2,$3,$4,$5,$6,$7,$8,$9,$10,$11) RETURNING id`,
			p.TenantID, req.SKU, req.Name, req.Description, req.UnitPrice, req.Cost, *req.TaxRate, *req.TrackStock,
			req.InitialQty, req.MinStock, *req.Active).Scan(&id)
		if err != nil {
			return err
		}
		if req.InitialQty > 0 {
			if _, err := tx.Exec(r.Context(), `INSERT INTO stock_movements(tenant_id,product_id,qty,reason,user_id) VALUES ($1,$2,$3,'initial',$4)`,
				p.TenantID, id, req.InitialQty, p.UserID); err != nil {
				return err
			}
		}
		h.Audit(r.Context(), tx, p, "create", "product", id, map[string]string{"sku": req.SKU})
		prod, err = scanProduct(tx.QueryRow(r.Context(), productSelect+`WHERE id=$1`, id))
		return err
	})
	if err != nil {
		h.Fail(w, r, err)
		return
	}
	httpx.JSON(w, http.StatusCreated, prod)
}

// updateProduct no toca el stock: el inventario solo cambia con movimientos trazables.
func (h *Handler) updateProduct(w http.ResponseWriter, r *http.Request) {
	p := httpx.Principal(r)
	id, err := httpx.PathID(r)
	if err != nil {
		h.Fail(w, r, err)
		return
	}
	var req productReq
	if err := httpx.Decode(r, &req); err != nil {
		h.Fail(w, r, err)
		return
	}
	req.InitialQty = 0
	if err := validateProduct(&req, h.TenantTax(r.Context(), p.TenantID)); err != nil {
		h.Fail(w, r, err)
		return
	}
	prod, err := scanProduct(h.DB.QueryRow(r.Context(), `UPDATE products SET sku=$3,name=$4,description=$5,unit_price=$6,cost=$7,
		tax_rate=$8,track_stock=$9,min_stock=$10,active=$11 WHERE id=$1 AND tenant_id=$2
		RETURNING id, sku, name, description, unit_price::float8, cost::float8, tax_rate::float8, track_stock,
		stock::float8, min_stock::float8, active, (track_stock AND stock <= min_stock), created_at`,
		id, p.TenantID, req.SKU, req.Name, req.Description, req.UnitPrice, req.Cost, *req.TaxRate, *req.TrackStock, req.MinStock, *req.Active))
	if err != nil {
		h.Fail(w, r, err)
		return
	}
	h.Audit(r.Context(), h.DB, p, "update", "product", id, map[string]string{"sku": req.SKU})
	httpx.JSON(w, http.StatusOK, prod)
}

func (h *Handler) adjustStock(w http.ResponseWriter, r *http.Request) {
	p := httpx.Principal(r)
	id, err := httpx.PathID(r)
	if err != nil {
		h.Fail(w, r, err)
		return
	}
	var req struct {
		Qty    float64 `json:"qty"`
		Reason string  `json:"reason"`
	}
	if err := httpx.Decode(r, &req); err != nil {
		h.Fail(w, r, err)
		return
	}
	req.Reason = httpx.Trim(req.Reason, 120)
	if req.Qty == 0 || req.Qty > 1e9 || req.Qty < -1e9 {
		httpx.Error(w, http.StatusBadRequest, "la cantidad debe ser distinta de cero")
		return
	}
	if req.Reason == "" {
		req.Reason = "ajuste manual"
	}
	var prod Product
	err = pgx.BeginFunc(r.Context(), h.DB, func(tx pgx.Tx) error {
		var stock float64
		var track bool
		if err := tx.QueryRow(r.Context(), `SELECT stock::float8, track_stock FROM products WHERE id=$1 AND tenant_id=$2 FOR UPDATE`,
			id, p.TenantID).Scan(&stock, &track); err != nil {
			return err
		}
		if !track {
			return httpx.Errf(http.StatusBadRequest, "este producto no controla inventario")
		}
		if stock+req.Qty < 0 {
			return httpx.Errf(http.StatusConflict, fmt.Sprintf("el stock quedaría negativo (disponible %.2f)", stock))
		}
		if _, err := tx.Exec(r.Context(), `UPDATE products SET stock=stock+$2 WHERE id=$1`, id, req.Qty); err != nil {
			return err
		}
		if _, err := tx.Exec(r.Context(), `INSERT INTO stock_movements(tenant_id,product_id,qty,reason,user_id) VALUES ($1,$2,$3,$4,$5)`,
			p.TenantID, id, req.Qty, req.Reason, p.UserID); err != nil {
			return err
		}
		h.Audit(r.Context(), tx, p, "adjust", "product", id, req)
		var err error
		prod, err = scanProduct(tx.QueryRow(r.Context(), productSelect+`WHERE id=$1`, id))
		return err
	})
	if err != nil {
		h.Fail(w, r, err)
		return
	}
	httpx.JSON(w, http.StatusOK, prod)
}

func (h *Handler) listMovements(w http.ResponseWriter, r *http.Request) {
	p := httpx.Principal(r)
	id, err := httpx.PathID(r)
	if err != nil {
		h.Fail(w, r, err)
		return
	}
	rows, err := h.DB.Query(r.Context(), `
		SELECT m.id, m.qty::float8, m.reason, COALESCE(d.number,''), COALESCE(u.name,''), m.created_at
		FROM stock_movements m LEFT JOIN documents d ON d.id=m.document_id LEFT JOIN users u ON u.id=m.user_id
		WHERE m.product_id=$1 AND m.tenant_id=$2 ORDER BY m.created_at DESC LIMIT 100`, id, p.TenantID)
	if err != nil {
		h.Fail(w, r, err)
		return
	}
	type mov struct {
		ID        string    `json:"id"`
		Qty       float64   `json:"qty"`
		Reason    string    `json:"reason"`
		Document  string    `json:"document"`
		User      string    `json:"user"`
		CreatedAt time.Time `json:"created_at"`
	}
	out, err := pgx.CollectRows(rows, func(row pgx.CollectableRow) (mov, error) {
		var m mov
		err := row.Scan(&m.ID, &m.Qty, &m.Reason, &m.Document, &m.User, &m.CreatedAt)
		return m, err
	})
	if err != nil {
		h.Fail(w, r, err)
		return
	}
	httpx.JSON(w, http.StatusOK, out)
}

// MoveStock descuenta (sign=-1) o devuelve (sign=+1) el inventario de las líneas de un documento.
// Bloquea las filas de producto para que dos pedidos simultáneos no vendan el mismo stock.
func MoveStock(ctx context.Context, tx httpx.Querier, p auth.Principal, docID string, sign int, reason string) error {
	rows, err := tx.Query(ctx, `SELECT p.id, p.sku, p.stock::float8, sum(l.qty)::float8
		FROM document_lines l JOIN products p ON p.id=l.product_id
		WHERE l.document_id=$1 AND p.track_stock AND p.tenant_id=$2
		GROUP BY p.id, p.sku, p.stock ORDER BY p.id`, docID, p.TenantID)
	if err != nil {
		return err
	}
	type need struct {
		id, sku    string
		stock, qty float64
	}
	needs, err := pgx.CollectRows(rows, func(row pgx.CollectableRow) (need, error) {
		var n need
		err := row.Scan(&n.id, &n.sku, &n.stock, &n.qty)
		return n, err
	})
	if err != nil {
		return err
	}
	var short []string
	for _, n := range needs {
		var stock float64
		if err := tx.QueryRow(ctx, `SELECT stock::float8 FROM products WHERE id=$1 FOR UPDATE`, n.id).Scan(&stock); err != nil {
			return err
		}
		if sign < 0 && stock < n.qty {
			short = append(short, fmt.Sprintf("%s (disponible %.2f, requerido %.2f)", n.sku, stock, n.qty))
		}
	}
	if len(short) > 0 {
		return httpx.Errf(http.StatusConflict, "stock insuficiente: "+strings.Join(short, "; "))
	}
	for _, n := range needs {
		delta := float64(sign) * n.qty
		if _, err := tx.Exec(ctx, `UPDATE products SET stock=stock+$2 WHERE id=$1`, n.id, delta); err != nil {
			return err
		}
		if _, err := tx.Exec(ctx, `INSERT INTO stock_movements(tenant_id,product_id,qty,reason,document_id,user_id) VALUES ($1,$2,$3,$4,$5,$6)`,
			p.TenantID, n.id, delta, reason, docID, p.UserID); err != nil {
			return err
		}
	}
	return nil
}
