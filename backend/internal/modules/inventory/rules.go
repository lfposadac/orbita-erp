package inventory

// Validaciones del inventario que no necesitan base de datos. El stock solo
// cambia en transacciones con la fila bloqueada (MoveStock, adjust); estas
// funciones deciden qué se permite. Pruebas en rules_test.go.

import (
	"fmt"
	"net/http"

	"orbita/internal/platform/httpx"
)

const maxAdjustment = 1e9

// normalizeAdjustment valida la cantidad de un ajuste manual (positiva entra,
// negativa sale) y pone un motivo por defecto.
func normalizeAdjustment(qty float64, reason string) (string, error) {
	if qty == 0 || !httpx.InRange(qty, -maxAdjustment, maxAdjustment) {
		return "", httpx.Errf(http.StatusBadRequest, "la cantidad debe ser distinta de cero")
	}
	reason = httpx.Trim(reason, 120)
	if reason == "" {
		reason = "ajuste manual"
	}
	return reason, nil
}

// checkAdjustment: solo los productos con control de inventario se ajustan y
// el stock nunca queda negativo.
func checkAdjustment(stock, qty float64, track bool) error {
	if !track {
		return httpx.Errf(http.StatusBadRequest, "este producto no controla inventario")
	}
	if !(stock+qty >= 0) {
		return httpx.Errf(http.StatusConflict, fmt.Sprintf("el stock quedaría negativo (disponible %.2f)", stock))
	}
	return nil
}

// weightedCost es el costo promedio ponderado tras una entrada: el inventario
// que había vale su costo y lo que entra vale lo que se pagó. Si no había
// existencias (o estaban en negativo por un ajuste), el costo es el de la compra.
func weightedCost(stock, cost, qty, unitCost float64) float64 {
	if stock <= 0 || stock+qty <= 0 {
		return httpx.Round2(unitCost)
	}
	return httpx.Round2((stock*cost + qty*unitCost) / (stock + qty))
}
