package reports

import (
	"context"
	"net/http"
	"time"

	"github.com/jackc/pgx/v5"
	"golang.org/x/sync/errgroup"

	"orbita/internal/modules/crm"
	"orbita/internal/platform/httpx"
)

// Las consultas de reportes son funciones puras sobre (tenant, parámetros):
// las usa el dashboard y también el asistente de IA como herramientas.

const invoiceValid = `d.kind='invoice' AND d.status NOT IN ('void')`

// Las ventas netas restan las notas crédito en su propia fecha: salesDocs las
// incluye y sgn les da signo negativo.
const (
	salesDocs = `((d.kind IN ('invoice','debit_note') AND d.status <> 'void') OR d.kind='credit_note')`
	sgn       = `(CASE WHEN d.kind='credit_note' THEN -1 ELSE 1 END)`
)

type SellerSales struct {
	Seller   string  `json:"seller"`
	Invoices int     `json:"invoices"`
	Total    float64 `json:"total"`
}

type MonthSales struct {
	Month string  `json:"month"`
	Total float64 `json:"total"`
}

type SalesSummary struct {
	From      string        `json:"from"`
	To        string        `json:"to"`
	Invoices  int           `json:"invoices"`
	Subtotal  float64       `json:"subtotal"`
	Total     float64       `json:"total"`
	Collected float64       `json:"collected"`
	BySeller  []SellerSales `json:"by_seller"`
	ByMonth   []MonthSales  `json:"by_month"`
}

func Sales(ctx context.Context, q httpx.Querier, tenantID string, from, to time.Time) (SalesSummary, error) {
	out := SalesSummary{From: from.Format("2006-01-02"), To: to.Format("2006-01-02")}
	err := q.QueryRow(ctx, `SELECT count(*) FILTER (WHERE d.kind='invoice'), COALESCE(sum(`+sgn+`*d.subtotal),0)::float8,
		COALESCE(sum(`+sgn+`*d.total),0)::float8, COALESCE(sum(d.paid_total),0)::float8
		FROM documents d WHERE d.tenant_id=$1 AND `+salesDocs+` AND d.issue_date BETWEEN $2::date AND $3::date`, tenantID, from.Format("2006-01-02"), to.Format("2006-01-02")).
		Scan(&out.Invoices, &out.Subtotal, &out.Total, &out.Collected)
	if err != nil {
		return out, err
	}
	rows, err := q.Query(ctx, `SELECT COALESCE(u.name,'(sin asignar)'), count(*) FILTER (WHERE d.kind='invoice'), sum(`+sgn+`*d.total)::float8
		FROM documents d LEFT JOIN users u ON u.id=d.owner_id
		WHERE d.tenant_id=$1 AND `+salesDocs+` AND d.issue_date BETWEEN $2::date AND $3::date
		GROUP BY 1 ORDER BY 3 DESC`, tenantID, from.Format("2006-01-02"), to.Format("2006-01-02"))
	if err != nil {
		return out, err
	}
	out.BySeller, err = pgx.CollectRows(rows, func(r pgx.CollectableRow) (SellerSales, error) {
		var s SellerSales
		err := r.Scan(&s.Seller, &s.Invoices, &s.Total)
		return s, err
	})
	if err != nil {
		return out, err
	}
	rows, err = q.Query(ctx, `SELECT to_char(date_trunc('month', d.issue_date),'YYYY-MM'), sum(`+sgn+`*d.total)::float8
		FROM documents d WHERE d.tenant_id=$1 AND `+salesDocs+` AND d.issue_date BETWEEN $2::date AND $3::date
		GROUP BY 1 ORDER BY 1`, tenantID, from.Format("2006-01-02"), to.Format("2006-01-02"))
	if err != nil {
		return out, err
	}
	out.ByMonth, err = pgx.CollectRows(rows, func(r pgx.CollectableRow) (MonthSales, error) {
		var m MonthSales
		err := r.Scan(&m.Month, &m.Total)
		return m, err
	})
	return out, err
}

// salesByMonth devuelve los últimos n meses, incluidos los meses sin ventas.
func SalesByMonth(ctx context.Context, q httpx.Querier, tenantID string, n int) ([]MonthSales, error) {
	rows, err := q.Query(ctx, `
		SELECT to_char(m,'YYYY-MM'), COALESCE(sum(`+sgn+`*d.total),0)::float8
		FROM generate_series(date_trunc('month', current_date) - ($2::int - 1) * interval '1 month',
		                     date_trunc('month', current_date), interval '1 month') m
		LEFT JOIN documents d ON d.tenant_id=$1 AND `+salesDocs+` AND date_trunc('month', d.issue_date)=m
		GROUP BY m ORDER BY m`, tenantID, n)
	if err != nil {
		return nil, err
	}
	return pgx.CollectRows(rows, func(r pgx.CollectableRow) (MonthSales, error) {
		var m MonthSales
		err := r.Scan(&m.Month, &m.Total)
		return m, err
	})
}

type StageSummary struct {
	StageID  string  `json:"stage_id"`
	Stage    string  `json:"stage"`
	Deals    int     `json:"deals"`
	Value    float64 `json:"value"`
	Weighted float64 `json:"weighted"`
	IsWon    bool    `json:"is_won"`
	IsLost   bool    `json:"is_lost"`
}

func Pipeline(ctx context.Context, q httpx.Querier, tenantID string) ([]StageSummary, error) {
	rows, err := q.Query(ctx, `SELECT s.id, s.name, count(d.id), COALESCE(sum(d.value),0)::float8,
		COALESCE(sum(d.value * s.probability / 100.0),0)::float8, s.is_won, s.is_lost
		FROM pipeline_stages s LEFT JOIN deals d ON d.stage_id=s.id
		WHERE s.tenant_id=$1 GROUP BY s.id ORDER BY s.position`, tenantID)
	if err != nil {
		return nil, err
	}
	return pgx.CollectRows(rows, func(r pgx.CollectableRow) (StageSummary, error) {
		var s StageSummary
		err := r.Scan(&s.StageID, &s.Stage, &s.Deals, &s.Value, &s.Weighted, &s.IsWon, &s.IsLost)
		return s, err
	})
}

type LowStockItem struct {
	ID       string  `json:"id"`
	SKU      string  `json:"sku"`
	Name     string  `json:"name"`
	Stock    float64 `json:"stock"`
	MinStock float64 `json:"min_stock"`
}

func LowStock(ctx context.Context, q httpx.Querier, tenantID string, limit int) ([]LowStockItem, error) {
	rows, err := q.Query(ctx, `SELECT id, sku, name, stock::float8, min_stock::float8 FROM products
		WHERE tenant_id=$1 AND active AND track_stock AND stock <= min_stock ORDER BY stock - min_stock, name LIMIT $2`, tenantID, limit)
	if err != nil {
		return nil, err
	}
	return pgx.CollectRows(rows, func(r pgx.CollectableRow) (LowStockItem, error) {
		var it LowStockItem
		err := r.Scan(&it.ID, &it.SKU, &it.Name, &it.Stock, &it.MinStock)
		return it, err
	})
}

type OverdueInvoice struct {
	ID       string  `json:"id"`
	Number   string  `json:"number"`
	Customer string  `json:"customer"`
	DueDate  string  `json:"due_date"`
	DaysLate int     `json:"days_late"`
	Balance  float64 `json:"balance"`
}

func OverdueInvoices(ctx context.Context, q httpx.Querier, tenantID string, limit int) ([]OverdueInvoice, error) {
	rows, err := q.Query(ctx, `SELECT d.id, d.number, c.name, to_char(d.due_date,'YYYY-MM-DD'), (current_date - d.due_date),
		(d.total - d.paid_total - d.credited_total)::float8
		FROM documents d JOIN contacts c ON c.id=d.contact_id
		WHERE d.tenant_id=$1 AND d.kind IN ('invoice','debit_note') AND d.status IN ('issued','partial') AND d.due_date < current_date
		ORDER BY d.due_date LIMIT $2`, tenantID, limit)
	if err != nil {
		return nil, err
	}
	return pgx.CollectRows(rows, func(r pgx.CollectableRow) (OverdueInvoice, error) {
		var o OverdueInvoice
		err := r.Scan(&o.ID, &o.Number, &o.Customer, &o.DueDate, &o.DaysLate, &o.Balance)
		return o, err
	})
}

type TopProduct struct {
	SKU     string  `json:"sku"`
	Name    string  `json:"name"`
	Qty     float64 `json:"qty"`
	Revenue float64 `json:"revenue"`
	Margin  float64 `json:"margin"`
}

func TopProducts(ctx context.Context, q httpx.Querier, tenantID string, from, to time.Time, limit int) ([]TopProduct, error) {
	rows, err := q.Query(ctx, `SELECT p.sku, p.name, sum(`+sgn+`*l.qty)::float8, sum(`+sgn+`*l.line_subtotal)::float8,
		sum(`+sgn+`*(l.line_subtotal - l.qty * p.cost))::float8
		FROM document_lines l JOIN documents d ON d.id=l.document_id JOIN products p ON p.id=l.product_id
		WHERE d.tenant_id=$1 AND `+salesDocs+` AND d.issue_date BETWEEN $2::date AND $3::date
		GROUP BY p.id ORDER BY 4 DESC LIMIT $4`, tenantID, from.Format("2006-01-02"), to.Format("2006-01-02"), limit)
	if err != nil {
		return nil, err
	}
	return pgx.CollectRows(rows, func(r pgx.CollectableRow) (TopProduct, error) {
		var t TopProduct
		err := r.Scan(&t.SKU, &t.Name, &t.Qty, &t.Revenue, &t.Margin)
		return t, err
	})
}

type CustomerSummary struct {
	ID           string  `json:"id"`
	Name         string  `json:"name"`
	Invoiced     float64 `json:"invoiced"`
	Balance      float64 `json:"balance"`
	Invoices     int     `json:"invoices"`
	LastPurchase *string `json:"last_purchase"`
	OpenDeals    int     `json:"open_deals"`
	OpenValue    float64 `json:"open_deals_value"`
}

func Customers(ctx context.Context, q httpx.Querier, tenantID, search string, limit int) ([]CustomerSummary, error) {
	rows, err := q.Query(ctx, `SELECT c.id, c.name,
		COALESCE((SELECT sum(`+sgn+`*d.total) FROM documents d WHERE d.contact_id=c.id AND `+salesDocs+`),0)::float8,
		COALESCE((SELECT sum(total-paid_total-credited_total) FROM documents d WHERE d.contact_id=c.id AND d.kind IN ('invoice','debit_note') AND d.status IN ('issued','partial')),0)::float8,
		(SELECT count(*) FROM documents d WHERE d.contact_id=c.id AND `+invoiceValid+`),
		(SELECT to_char(max(issue_date),'YYYY-MM-DD') FROM documents d WHERE d.contact_id=c.id AND `+invoiceValid+`),
		(SELECT count(*) FROM deals x JOIN pipeline_stages s ON s.id=x.stage_id WHERE x.contact_id=c.id AND NOT s.is_won AND NOT s.is_lost),
		COALESCE((SELECT sum(x.value) FROM deals x JOIN pipeline_stages s ON s.id=x.stage_id WHERE x.contact_id=c.id AND NOT s.is_won AND NOT s.is_lost),0)::float8
		FROM contacts c WHERE c.tenant_id=$1 AND ($2='' OR c.name ILIKE '%'||$2||'%' OR c.tax_id ILIKE '%'||$2||'%')
		ORDER BY 3 DESC, c.name LIMIT $3`, tenantID, search, limit)
	if err != nil {
		return nil, err
	}
	return pgx.CollectRows(rows, func(r pgx.CollectableRow) (CustomerSummary, error) {
		var c CustomerSummary
		err := r.Scan(&c.ID, &c.Name, &c.Invoiced, &c.Balance, &c.Invoices, &c.LastPurchase, &c.OpenDeals, &c.OpenValue)
		return c, err
	})
}

func monthBounds(t time.Time) (time.Time, time.Time) {
	start := time.Date(t.Year(), t.Month(), 1, 0, 0, 0, 0, time.UTC)
	return start, start.AddDate(0, 1, -1)
}

// dashboardKPIs son los indicadores del tablero.
type dashboardKPIs struct {
	SalesMonth     float64 `json:"sales_month"`
	SalesPrevMonth float64 `json:"sales_prev_month"`
	InvoicesMonth  int     `json:"invoices_month"`
	Receivable     float64 `json:"receivable"`
	OverdueAmount  float64 `json:"overdue_amount"`
	OverdueCount   int     `json:"overdue_count"`
	OpenPipeline   float64 `json:"open_pipeline"`
	Weighted       float64 `json:"weighted_pipeline"`
	WonMonth       float64 `json:"won_month"`
	WinRate        float64 `json:"win_rate"`
	Customers      int     `json:"customers"`
}

// DashboardData es la respuesta de GET /api/dashboard.
type DashboardData struct {
	KPIs       dashboardKPIs    `json:"kpis"`
	ByMonth    []MonthSales     `json:"sales_by_month"`
	Pipeline   []StageSummary   `json:"pipeline"`
	TopProd    []TopProduct     `json:"top_products"`
	LowStock   []LowStockItem   `json:"low_stock"`
	Overdue    []OverdueInvoice `json:"overdue"`
	Activities []crm.Activity   `json:"upcoming_activities"`
}

// dashboard sirve el tablero desde una caché por empresa (30 s, con
// coalescencia): los datos son iguales para todos los usuarios de la misma
// empresa, así que cien personas abriendo el tablero cuestan una consulta.
// Cualquier escritura de la empresa la invalida (ver server.invalidateOnWrite).
func (h *Handler) dashboard(w http.ResponseWriter, r *http.Request) {
	p := httpx.Principal(r)
	// La caché desliga el cálculo de esta petición, le pone tiempo límite y
	// deja de esperar si esta petición se cancela (ver platform/cache).
	out, err := h.cache.Get(r.Context(), p.TenantID, func(ctx context.Context) (DashboardData, error) {
		return h.buildDashboard(ctx, p.TenantID)
	})
	if err != nil {
		h.Fail(w, r, err)
		return
	}
	httpx.JSON(w, http.StatusOK, out)
}

// InvalidateDashboard descarta el tablero en caché de una empresa.
func (h *Handler) InvalidateDashboard(tenantID string) { h.cache.Invalidate(tenantID) }

// dashboardParallelism acota cuántas consultas del tablero corren a la vez:
// suficiente para bajar la latencia sin acaparar el pool de conexiones, que
// comparten todas las peticiones.
const dashboardParallelism = 4

// buildDashboard ejecuta las consultas del tablero en paralelo con errgroup:
// son independientes entre sí, así que la latencia pasa de la suma a la más
// lenta. Si una falla, errgroup cancela el contexto y las demás se detienen.
// Cada goroutine escribe un campo distinto de out: no hay datos compartidos.
func (h *Handler) buildDashboard(ctx context.Context, tenantID string) (DashboardData, error) {
	var out DashboardData
	now := time.Now()
	mStart, mEnd := monthBounds(now)
	pStart, pEnd := monthBounds(mStart.AddDate(0, -1, 0))
	var cur, prev SalesSummary
	var won, lost int

	g, ctx := errgroup.WithContext(ctx)
	g.SetLimit(dashboardParallelism)
	g.Go(func() (err error) { cur, err = Sales(ctx, h.DB, tenantID, mStart, mEnd); return })
	g.Go(func() (err error) { prev, err = Sales(ctx, h.DB, tenantID, pStart, pEnd); return })
	g.Go(func() error {
		return h.DB.QueryRow(ctx, `SELECT
		COALESCE(sum(total-paid_total-credited_total) FILTER (WHERE status IN ('issued','partial')),0)::float8,
		COALESCE(sum(total-paid_total-credited_total) FILTER (WHERE status IN ('issued','partial') AND due_date < current_date),0)::float8,
		count(*) FILTER (WHERE status IN ('issued','partial') AND due_date < current_date)
		FROM documents WHERE tenant_id=$1 AND kind IN ('invoice','debit_note') AND status IN ('issued','partial')`, tenantID).
			Scan(&out.KPIs.Receivable, &out.KPIs.OverdueAmount, &out.KPIs.OverdueCount)
	})
	g.Go(func() error {
		return h.DB.QueryRow(ctx, `SELECT
		COALESCE(sum(d.value) FILTER (WHERE s.is_won AND d.closed_at >= $2::date),0)::float8,
		count(*) FILTER (WHERE s.is_won AND d.closed_at >= now() - interval '90 days'),
		count(*) FILTER (WHERE s.is_lost AND d.closed_at >= now() - interval '90 days')
		FROM deals d JOIN pipeline_stages s ON s.id=d.stage_id WHERE d.tenant_id=$1`, tenantID, mStart.Format("2006-01-02")).
			Scan(&out.KPIs.WonMonth, &won, &lost)
	})
	g.Go(func() error {
		return h.DB.QueryRow(ctx, `SELECT count(*) FROM contacts WHERE tenant_id=$1`, tenantID).Scan(&out.KPIs.Customers)
	})
	g.Go(func() (err error) { out.ByMonth, err = SalesByMonth(ctx, h.DB, tenantID, 6); return })
	g.Go(func() (err error) { out.Pipeline, err = Pipeline(ctx, h.DB, tenantID); return })
	g.Go(func() (err error) {
		out.TopProd, err = TopProducts(ctx, h.DB, tenantID, now.AddDate(0, 0, -90), now, 5)
		return
	})
	g.Go(func() (err error) { out.LowStock, err = LowStock(ctx, h.DB, tenantID, 8); return })
	g.Go(func() (err error) { out.Overdue, err = OverdueInvoices(ctx, h.DB, tenantID, 8); return })
	g.Go(func() error {
		rows, err := h.DB.Query(ctx, crm.ActivitySelect+`WHERE a.tenant_id=$1 AND NOT a.done ORDER BY a.due_at NULLS LAST LIMIT 6`, tenantID)
		if err != nil {
			return err
		}
		out.Activities, err = pgx.CollectRows(rows, func(row pgx.CollectableRow) (crm.Activity, error) { return crm.ScanActivity(row) })
		return err
	})
	if err := g.Wait(); err != nil {
		return DashboardData{}, err
	}

	// Cálculos que combinan resultados: después de Wait, ya sin concurrencia.
	out.KPIs.SalesMonth, out.KPIs.InvoicesMonth, out.KPIs.SalesPrevMonth = cur.Total, cur.Invoices, prev.Total
	if won+lost > 0 {
		out.KPIs.WinRate = httpx.Round2(float64(won) * 100 / float64(won+lost))
	}
	for _, st := range out.Pipeline {
		if !st.IsWon && !st.IsLost {
			out.KPIs.OpenPipeline += st.Value
			out.KPIs.Weighted += st.Weighted
		}
	}
	out.KPIs.Weighted = httpx.Round2(out.KPIs.Weighted)
	return out, nil
}
