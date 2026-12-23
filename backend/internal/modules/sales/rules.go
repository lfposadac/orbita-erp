package sales

// Reglas de negocio de los documentos de venta, sin base de datos ni HTTP:
// validación de líneas y pagos, y el ciclo cotización → pedido → factura.
// Los handlers las aplican dentro de transacciones con el documento bloqueado
// (FOR UPDATE); las pruebas unitarias las recorren caso por caso (rules_test.go).
//
// Los importes de cada línea (subtotal con descuento, IVA) los sigue
// calculando PostgreSQL con columnas generadas en numeric: aquí solo se decide
// qué se permite y con qué valores por defecto.

import (
	"fmt"
	"net/http"

	"orbita/internal/platform/httpx"
)

// Tipos y estados de documento.
const (
	KindQuote   = "quote"
	KindOrder   = "order"
	KindInvoice = "invoice"

	StatusDraft     = "draft"
	StatusSent      = "sent"
	StatusAccepted  = "accepted"
	StatusRejected  = "rejected"
	StatusConverted = "converted"
	StatusConfirmed = "confirmed"
	StatusDelivered = "delivered"
	StatusInvoiced  = "invoiced"
	StatusCancelled = "cancelled"
	StatusIssued    = "issued"
	StatusPartial   = "partial"
	StatusPaid      = "paid"
	StatusVoid      = "void"
)

const (
	maxLines        = 200
	maxQty          = 1e9
	maxPrice        = 1e12
	defaultDueDays  = 30
	maxDueDays      = 365
	paymentEpsilon  = 0.001 // tolerancia de redondeo al comparar con el saldo
	defaultPayment  = "transfer"
	maxDescription  = 500
	maxPaymentRefLn = 120
)

var docPrefix = map[string]string{KindQuote: "COT", KindOrder: "PED", KindInvoice: "FAC"}

// docNumber da el consecutivo visible: COT-00001, PED-00042, FAC-01234.
func docNumber(kind string, n int) string {
	return fmt.Sprintf("%s-%05d", docPrefix[kind], n)
}

// initialStatus es el estado con el que nace un documento creado a mano. Las
// facturas no se crean a mano: salen de un pedido.
func initialStatus(kind string) (string, error) {
	switch kind {
	case KindQuote:
		return StatusDraft, nil
	case KindOrder:
		return StatusConfirmed, nil
	default:
		return "", httpx.Errf(http.StatusBadRequest, "solo se crean cotizaciones o pedidos; las facturas salen de un pedido")
	}
}

// checkLineCount: un documento tiene entre 1 y 200 líneas.
func checkLineCount(n int) error {
	if n == 0 || n > maxLines {
		return httpx.Errf(http.StatusBadRequest, "el documento debe tener entre 1 y 200 líneas")
	}
	return nil
}

// checkLineInput valida lo que llega del cliente antes de buscar el producto.
// n es el número de línea que ve la persona (desde 1).
func checkLineInput(n int, l *lineReq) error {
	l.Description = httpx.Trim(l.Description, maxDescription)
	if !(l.Qty > 0 && l.Qty <= maxQty) { // también rechaza NaN
		return httpx.Errf(http.StatusBadRequest, fmt.Sprintf("línea %d: la cantidad debe ser mayor que cero", n))
	}
	if !httpx.InRange(l.DiscountPct, 0, 100) {
		return httpx.Errf(http.StatusBadRequest, fmt.Sprintf("línea %d: descuento inválido", n))
	}
	if l.ProductID != nil && *l.ProductID == "" {
		l.ProductID = nil // línea libre
	}
	if l.ProductID != nil && !httpx.ValidUUID(*l.ProductID) {
		return httpx.Errf(http.StatusBadRequest, fmt.Sprintf("línea %d: producto inválido", n))
	}
	return nil
}

// productDefaults son los datos del catálogo que completan una línea.
type productDefaults struct {
	Name    string
	Price   float64
	TaxRate float64
	Active  bool
}

// completeLine aplica los datos del producto (si la línea tiene uno) y el IVA
// de la empresa, y valida el resultado. Lo que la persona escribió gana sobre
// el catálogo: así se puede dar otro precio o una descripción propia.
func completeLine(n int, l *lineReq, prod *productDefaults, defaultTax float64) error {
	if prod != nil {
		if !prod.Active {
			return httpx.Errf(http.StatusBadRequest, fmt.Sprintf("línea %d: el producto %s está inactivo", n, prod.Name))
		}
		if l.Description == "" {
			l.Description = prod.Name
		}
		if l.UnitPrice == nil {
			price := prod.Price
			l.UnitPrice = &price
		}
		if l.TaxRate == nil {
			tax := prod.TaxRate
			l.TaxRate = &tax
		}
	}
	if l.Description == "" {
		return httpx.Errf(http.StatusBadRequest, fmt.Sprintf("línea %d: falta la descripción", n))
	}
	if l.UnitPrice == nil || !httpx.InRange(*l.UnitPrice, 0, maxPrice) {
		return httpx.Errf(http.StatusBadRequest, fmt.Sprintf("línea %d: precio inválido", n))
	}
	if l.TaxRate == nil {
		tax := defaultTax
		l.TaxRate = &tax
	}
	if !httpx.InRange(*l.TaxRate, 0, 100) {
		return httpx.Errf(http.StatusBadRequest, fmt.Sprintf("línea %d: IVA inválido", n))
	}
	return nil
}

// editable: solo las cotizaciones en borrador o enviadas se pueden cambiar.
func editable(kind, status string) bool {
	return kind == KindQuote && (status == StatusDraft || status == StatusSent)
}

// manualTransitions son los cambios de estado que se hacen a mano:
// tipo → estado actual → estados destino. Los demás (convertida, facturada,
// pagada, anulada) los produce una acción con efectos (stock, pagos).
var manualTransitions = map[string]map[string][]string{
	KindQuote: {
		StatusDraft:    {StatusSent, StatusAccepted, StatusRejected},
		StatusSent:     {StatusAccepted, StatusRejected, StatusDraft},
		StatusRejected: {StatusDraft},
	},
	KindOrder: {StatusConfirmed: {StatusDelivered}},
}

func canSetStatus(kind, from, to string) bool {
	for _, st := range manualTransitions[kind][from] {
		if st == to {
			return true
		}
	}
	return false
}

// conversion describe el documento que nace al convertir otro.
type conversion struct {
	Target       string // tipo del documento nuevo
	TargetStatus string // estado del documento nuevo
	SourceStatus string // estado en que queda el original
	MovesStock   bool   // el documento nuevo descuenta inventario
	HasDueDate   bool   // el documento nuevo vence (facturas)
}

// conversionFor: cotización → pedido y pedido → factura. Una cotización
// rechazada, convertida o un pedido ya facturado no se convierten de nuevo.
func conversionFor(kind, status, number string) (conversion, error) {
	switch {
	case kind == KindQuote && (status == StatusDraft || status == StatusSent || status == StatusAccepted):
		return conversion{Target: KindOrder, TargetStatus: StatusConfirmed, SourceStatus: StatusConverted, MovesStock: true}, nil
	case kind == KindOrder && (status == StatusConfirmed || status == StatusDelivered):
		return conversion{Target: KindInvoice, TargetStatus: StatusIssued, SourceStatus: StatusInvoiced, HasDueDate: true}, nil
	default:
		return conversion{}, httpx.Errf(http.StatusConflict, fmt.Sprintf("el documento %s (%s) no se puede convertir", number, status))
	}
}

// dueDays: plazo de la factura; fuera de 1–365 días se usa el de 30.
func dueDays(n int) int {
	if n <= 0 || n > maxDueDays {
		return defaultDueDays
	}
	return n
}

// cancellation es lo que implica anular un documento.
type cancellation int

const (
	cancelOrder cancellation = iota + 1 // pedido: devuelve el inventario
	voidInvoice                         // factura sin pagos: el pedido vuelve a quedar por facturar
)

func cancellationFor(kind, status, number string) (cancellation, error) {
	switch {
	case kind == KindOrder && (status == StatusConfirmed || status == StatusDelivered):
		return cancelOrder, nil
	case kind == KindInvoice && status == StatusIssued:
		return voidInvoice, nil
	case kind == KindInvoice && (status == StatusPartial || status == StatusPaid):
		return 0, httpx.Errf(http.StatusConflict, "la factura tiene pagos registrados; no se puede anular")
	default:
		return 0, httpx.Errf(http.StatusConflict, fmt.Sprintf("el documento %s (%s) no se puede anular", number, status))
	}
}

// normalizePayment redondea el monto a centavos y valida el método.
func normalizePayment(amount float64, method string) (float64, string, error) {
	if !httpx.InRange(amount, 0, maxPrice) {
		return 0, "", httpx.Errf(http.StatusBadRequest, "el monto debe ser mayor que cero")
	}
	amount = httpx.Round2(amount)
	if amount <= 0 {
		return 0, "", httpx.Errf(http.StatusBadRequest, "el monto debe ser mayor que cero")
	}
	switch method {
	case "cash", "transfer", "card", "other":
	case "":
		method = defaultPayment
	default:
		return 0, "", httpx.Errf(http.StatusBadRequest, "método de pago inválido")
	}
	return amount, method, nil
}

// checkPayable: solo las facturas emitidas o con pago parcial reciben pagos.
func checkPayable(kind, status string) error {
	if kind != KindInvoice || (status != StatusIssued && status != StatusPartial) {
		return httpx.Errf(http.StatusConflict, "solo se registran pagos en facturas pendientes")
	}
	return nil
}

// balance es lo que falta por pagar, en centavos exactos.
func balance(total, paid float64) float64 {
	return httpx.Round2(total - paid)
}

// applyPayment valida el pago contra el saldo y devuelve el estado en que
// queda la factura. No se acepta pagar de más.
func applyPayment(total, paid, amount float64) (string, error) {
	due := balance(total, paid)
	if amount > due+paymentEpsilon {
		return "", httpx.Errf(http.StatusBadRequest, fmt.Sprintf("el pago supera el saldo pendiente (%.2f)", due))
	}
	if paid+amount >= total-paymentEpsilon {
		return StatusPaid, nil
	}
	return StatusPartial, nil
}
