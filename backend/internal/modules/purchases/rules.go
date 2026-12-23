package purchases

// Reglas de las órdenes de compra, sin base de datos ni HTTP. Los handlers las
// aplican dentro de transacciones con la orden bloqueada (FOR UPDATE).

import (
	"fmt"
	"net/http"

	"orbita/internal/platform/httpx"
)

const (
	StatusDraft     = "draft"
	StatusSent      = "sent"
	StatusPartial   = "partial"
	StatusReceived  = "received"
	StatusCancelled = "cancelled"
)

const (
	maxLines       = 200
	maxQty         = 1e9
	maxCost        = 1e12
	maxDescription = 500
	qtyEpsilon     = 0.001 // tolerancia al comparar cantidades en float
)

// docNumber: OC-00001.
func docNumber(n int) string { return fmt.Sprintf("OC-%05d", n) }

func checkLineCount(n int) error {
	if n == 0 || n > maxLines {
		return httpx.Errf(http.StatusBadRequest, "la orden debe tener entre 1 y 200 líneas")
	}
	return nil
}

// checkLineInput valida lo que llega del cliente antes de buscar el producto.
// Toda línea de compra es de un producto: lo que se recibe entra al inventario.
func checkLineInput(n int, l *lineReq) error {
	l.Description = httpx.Trim(l.Description, maxDescription)
	if !(l.Qty > 0 && l.Qty <= maxQty) {
		return httpx.Errf(http.StatusBadRequest, fmt.Sprintf("línea %d: la cantidad debe ser mayor que cero", n))
	}
	if !httpx.ValidUUID(l.ProductID) {
		return httpx.Errf(http.StatusBadRequest, fmt.Sprintf("línea %d: elige un producto", n))
	}
	return nil
}

// productDefaults son los datos del catálogo que completan una línea.
type productDefaults struct {
	Name    string
	Cost    float64
	TaxRate float64
	Active  bool
}

// completeLine toma del producto la descripción, el último costo y el IVA si
// la persona no los escribió, y valida el resultado.
func completeLine(n int, l *lineReq, prod productDefaults) error {
	if !prod.Active {
		return httpx.Errf(http.StatusBadRequest, fmt.Sprintf("línea %d: el producto %s está inactivo", n, prod.Name))
	}
	if l.Description == "" {
		l.Description = prod.Name
	}
	if l.UnitCost == nil {
		c := prod.Cost
		l.UnitCost = &c
	}
	if l.TaxRate == nil {
		t := prod.TaxRate
		l.TaxRate = &t
	}
	if !httpx.InRange(*l.UnitCost, 0, maxCost) {
		return httpx.Errf(http.StatusBadRequest, fmt.Sprintf("línea %d: costo inválido", n))
	}
	if !httpx.InRange(*l.TaxRate, 0, 100) {
		return httpx.Errf(http.StatusBadRequest, fmt.Sprintf("línea %d: IVA inválido", n))
	}
	return nil
}

// editable: solo los borradores se cambian; enviada ya la vio el proveedor.
func editable(status string) bool { return status == StatusDraft }

// canSetStatus: los cambios manuales son marcar como enviada o volver a
// borrador. Recibir y anular tienen su propia acción.
func canSetStatus(from, to string) bool {
	return (from == StatusDraft && to == StatusSent) || (from == StatusSent && to == StatusDraft)
}

// checkReceivable: se recibe mercancía de órdenes en borrador, enviadas o
// recibidas a medias.
func checkReceivable(status, number string) error {
	switch status {
	case StatusDraft, StatusSent, StatusPartial:
		return nil
	case StatusReceived:
		return httpx.Errf(http.StatusConflict, fmt.Sprintf("la orden %s ya se recibió completa", number))
	default:
		return httpx.Errf(http.StatusConflict, fmt.Sprintf("la orden %s está anulada", number))
	}
}

// checkCancellable: una orden con mercancía recibida no se anula (el
// inventario ya cambió); se corrige con un ajuste.
func checkCancellable(status, number string) error {
	switch status {
	case StatusDraft, StatusSent:
		return nil
	case StatusPartial, StatusReceived:
		return httpx.Errf(http.StatusConflict, "la orden ya tiene mercancía recibida; corrige el inventario con un ajuste")
	default:
		return httpx.Errf(http.StatusConflict, fmt.Sprintf("la orden %s ya está anulada", number))
	}
}

// pendingLine es una línea de la orden con lo que falta por recibir.
type pendingLine struct {
	ID          string
	ProductID   string
	Qty         float64
	ReceivedQty float64
	UnitCost    float64
}

func (l pendingLine) pending() float64 { return httpx.Round2(l.Qty - l.ReceivedQty) }

// receipt es lo que entra de una línea en una recepción.
type receipt struct {
	Line pendingLine
	Qty  float64
}

// planReceipt decide qué se recibe. Sin cantidades, todo lo pendiente; con
// cantidades, cada una debe ser positiva y no pasar de lo pendiente.
func planReceipt(lines []pendingLine, req []receiveLineReq) ([]receipt, error) {
	if len(req) == 0 {
		var out []receipt
		for _, l := range lines {
			if p := l.pending(); p > qtyEpsilon {
				out = append(out, receipt{Line: l, Qty: p})
			}
		}
		if len(out) == 0 {
			return nil, httpx.Errf(http.StatusConflict, "no hay nada pendiente por recibir")
		}
		return out, nil
	}
	byID := make(map[string]pendingLine, len(lines))
	for _, l := range lines {
		byID[l.ID] = l
	}
	seen := map[string]bool{}
	var out []receipt
	for _, r := range req {
		l, ok := byID[r.LineID]
		if !ok || seen[r.LineID] {
			return nil, httpx.Errf(http.StatusBadRequest, "línea de la orden inválida o repetida")
		}
		seen[r.LineID] = true
		qty := httpx.Round2(r.Qty)
		if qty == 0 && httpx.InRange(r.Qty, 0, 0.004) {
			continue // cero en una línea: no se recibe nada de ella
		}
		if !(qty > 0 && qty <= l.pending()+qtyEpsilon) {
			return nil, httpx.Errf(http.StatusBadRequest, fmt.Sprintf("la cantidad recibida debe estar entre 0 y lo pendiente (%.2f)", l.pending()))
		}
		out = append(out, receipt{Line: l, Qty: qty})
	}
	if len(out) == 0 {
		return nil, httpx.Errf(http.StatusBadRequest, "indica al menos una cantidad recibida")
	}
	return out, nil
}

// statusAfterReceipt: recibida si no queda nada pendiente; si no, parcial.
func statusAfterReceipt(lines []pendingLine, got []receipt) string {
	received := map[string]float64{}
	for _, r := range got {
		received[r.Line.ID] += r.Qty
	}
	for _, l := range lines {
		if l.Qty-(l.ReceivedQty+received[l.ID]) > qtyEpsilon {
			return StatusPartial
		}
	}
	return StatusReceived
}
