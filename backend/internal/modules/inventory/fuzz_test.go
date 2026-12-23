package inventory

import (
	"math"
	"testing"
)

// FuzzAdjustment: un ajuste aceptado nunca deja el stock negativo ni acepta
// cantidades no finitas.
func FuzzAdjustment(f *testing.F) {
	f.Add(10.0, -4.0, true)
	f.Add(3.0, -4.0, true)
	f.Add(0.0, math.NaN(), true)
	f.Add(5.0, math.Inf(-1), true)
	f.Fuzz(func(t *testing.T, stock, qty float64, track bool) {
		if !(stock >= 0 && stock <= 1e12) {
			t.Skip() // el stock guardado nunca es negativo
		}
		if _, err := normalizeAdjustment(qty, ""); err != nil {
			return
		}
		if checkAdjustment(stock, qty, track) != nil {
			return
		}
		if math.IsNaN(qty) || math.IsInf(qty, 0) || stock+qty < 0 || !track {
			t.Fatalf("ajuste inválido aceptado: stock %v, cantidad %v, control %v", stock, qty, track)
		}
	})
}
