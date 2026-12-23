package sales

import (
	"math"
	"testing"
	"unicode/utf8"
)

// FuzzLineValidation: ninguna combinación de valores pasa la validación de una
// línea fuera de los rangos que la base de datos acepta, ni hace entrar en pánico.
func FuzzLineValidation(f *testing.F) {
	f.Add(1.0, 0.0, 1000.0, 19.0, "Teclado", true)
	f.Add(0.5, 100.0, 0.0, 0.0, "  ", false)
	f.Add(-1.0, -5.0, -1.0, 101.0, "x", true)
	f.Add(1e9, 50.0, 1e12, 100.0, "límite", false)
	f.Add(math.NaN(), math.NaN(), math.NaN(), math.NaN(), "NaN pasa las comparaciones < y >", true)
	f.Add(1.0, 0.0, math.Inf(1), 19.0, "infinito", true)
	f.Fuzz(func(t *testing.T, qty, disc, price, tax float64, desc string, withPrice bool) {
		if !utf8.ValidString(desc) {
			t.Skip() // el decodificador JSON nunca entrega UTF-8 inválido
		}
		l := lineReq{Description: desc, Qty: qty, DiscountPct: disc, TaxRate: &tax}
		if withPrice {
			l.UnitPrice = &price
		}
		if checkLineInput(1, &l) != nil || completeLine(1, &l, nil, 19) != nil {
			return
		}
		switch {
		case !(l.Qty > 0 && l.Qty <= maxQty):
			t.Fatalf("cantidad fuera de rango aceptada: %v", l.Qty)
		case !(l.DiscountPct >= 0 && l.DiscountPct <= 100):
			t.Fatalf("descuento fuera de rango aceptado: %v", l.DiscountPct)
		case !(*l.UnitPrice >= 0 && *l.UnitPrice <= maxPrice):
			t.Fatalf("precio fuera de rango aceptado: %v", *l.UnitPrice)
		case !(*l.TaxRate >= 0 && *l.TaxRate <= 100):
			t.Fatalf("IVA fuera de rango aceptado: %v", *l.TaxRate)
		case l.Description == "" || utf8.RuneCountInString(l.Description) > maxDescription:
			t.Fatalf("descripción inválida aceptada: %q", l.Description)
		}
	})
}

// FuzzPayment: un pago aceptado es positivo, en centavos y nunca supera el saldo.
func FuzzPayment(f *testing.F) {
	f.Add(1190.0, 0.0, 500.0, "cash")
	f.Add(100.10, 50.05, 50.05, "")
	f.Add(0.3, 0.2, 0.1, "card")
	f.Add(1190.0, 0.0, math.NaN(), "cash")
	f.Fuzz(func(t *testing.T, total, paid, amount float64, method string) {
		if !(total >= 0 && total <= maxPrice && paid >= 0 && paid <= total) {
			t.Skip() // estados que la base de datos no permite
		}
		amt, _, err := normalizePayment(amount, method)
		if err != nil {
			return
		}
		if !(amt > 0 && amt <= 2*maxPrice) {
			t.Fatalf("monto fuera de rango aceptado: %v", amt)
		}
		status, err := applyPayment(total, paid, amt)
		if err != nil {
			return
		}
		if amt > balance(total, paid)+paymentEpsilon {
			t.Fatalf("sobrepago aceptado: monto %v, saldo %v", amt, balance(total, paid))
		}
		if status != StatusPaid && status != StatusPartial {
			t.Fatalf("estado inesperado %q", status)
		}
	})
}
