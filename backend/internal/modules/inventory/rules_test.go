package inventory

import (
	"errors"
	"net/http"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"orbita/internal/platform/httpx"
)

func ptr[T any](v T) *T { return &v }

func requireAPIError(t *testing.T, err error, status int, msg string) {
	t.Helper()
	var ae *httpx.APIError
	require.True(t, errors.As(err, &ae), "se esperaba un error para el usuario, llegó %v", err)
	assert.Equal(t, status, ae.Status)
	assert.Equal(t, msg, ae.Msg)
}

func TestValidateProduct(t *testing.T) {
	cases := []struct {
		name    string
		req     productReq
		wantErr string
		check   func(t *testing.T, p productReq)
	}{
		{name: "mínimo válido con valores por defecto", req: productReq{SKU: " tec-01 ", Name: " Teclado "}, check: func(t *testing.T, p productReq) {
			assert.Equal(t, "TEC-01", p.SKU, "SKU en mayúsculas y sin espacios")
			assert.Equal(t, "Teclado", p.Name)
			assert.InDelta(t, 19, *p.TaxRate, 1e-9, "IVA de la empresa")
			assert.True(t, *p.TrackStock)
			assert.True(t, *p.Active)
		}},
		{name: "respeta lo enviado", req: productReq{SKU: "S", Name: "Servicio", TaxRate: ptr(0.0), TrackStock: ptr(false), Active: ptr(false)}, check: func(t *testing.T, p productReq) {
			assert.InDelta(t, 0, *p.TaxRate, 1e-9)
			assert.False(t, *p.TrackStock)
			assert.False(t, *p.Active)
		}},
		{name: "sin SKU", req: productReq{Name: "x"}, wantErr: "SKU y nombre son obligatorios"},
		{name: "sin nombre", req: productReq{SKU: "x", Name: "   "}, wantErr: "SKU y nombre son obligatorios"},
		{name: "precio negativo", req: productReq{SKU: "x", Name: "x", UnitPrice: -1}, wantErr: "precios y cantidades no pueden ser negativos"},
		{name: "costo negativo", req: productReq{SKU: "x", Name: "x", Cost: -1}, wantErr: "precios y cantidades no pueden ser negativos"},
		{name: "mínimo negativo", req: productReq{SKU: "x", Name: "x", MinStock: -1}, wantErr: "precios y cantidades no pueden ser negativos"},
		{name: "stock inicial negativo", req: productReq{SKU: "x", Name: "x", InitialQty: -1}, wantErr: "precios y cantidades no pueden ser negativos"},
		{name: "precio absurdo", req: productReq{SKU: "x", Name: "x", UnitPrice: 2e12}, wantErr: "precios y cantidades no pueden ser negativos"},
		{name: "IVA negativo", req: productReq{SKU: "x", Name: "x", TaxRate: ptr(-1.0)}, wantErr: "IVA inválido"},
		{name: "IVA mayor a 100", req: productReq{SKU: "x", Name: "x", TaxRate: ptr(100.5)}, wantErr: "IVA inválido"},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			p := tc.req
			err := validateProduct(&p, 19)
			if tc.wantErr != "" {
				requireAPIError(t, err, http.StatusBadRequest, tc.wantErr)
				return
			}
			require.NoError(t, err)
			tc.check(t, p)
		})
	}
}

func TestNormalizeAdjustment(t *testing.T) {
	cases := []struct {
		qty        float64
		reason     string
		wantReason string
		wantErr    bool
	}{
		{5, "", "ajuste manual", false},
		{-2, "Conteo físico", "Conteo físico", false},
		{0.25, "  merma  ", "merma", false},
		{0, "x", "", true},
		{1e10, "x", "", true},
		{-1e10, "x", "", true},
	}
	for _, tc := range cases {
		reason, err := normalizeAdjustment(tc.qty, tc.reason)
		if tc.wantErr {
			requireAPIError(t, err, http.StatusBadRequest, "la cantidad debe ser distinta de cero")
			continue
		}
		require.NoError(t, err)
		assert.Equal(t, tc.wantReason, reason)
	}
}

func TestCheckAdjustment(t *testing.T) {
	cases := []struct {
		name       string
		stock, qty float64
		track      bool
		status     int
		msg        string
	}{
		{name: "entrada", stock: 0, qty: 10, track: true},
		{name: "salida parcial", stock: 10, qty: -4, track: true},
		{name: "deja el stock en cero", stock: 10, qty: -10, track: true},
		{name: "dejaría negativo", stock: 3, qty: -4, track: true, status: http.StatusConflict, msg: "el stock quedaría negativo (disponible 3.00)"},
		{name: "producto sin control de inventario", stock: 0, qty: 1, track: false, status: http.StatusBadRequest, msg: "este producto no controla inventario"},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			err := checkAdjustment(tc.stock, tc.qty, tc.track)
			if tc.msg == "" {
				assert.NoError(t, err)
				return
			}
			requireAPIError(t, err, tc.status, tc.msg)
		})
	}
}

func TestWeightedCost(t *testing.T) {
	cases := []struct {
		name                       string
		stock, cost, qty, unitCost float64
		want                       float64
	}{
		{"sin existencias toma el costo de la compra", 0, 0, 10, 1500, 1500},
		{"promedio ponderado", 10, 1000, 10, 2000, 1500},
		{"pocas unidades caras pesan poco", 90, 1000, 10, 2000, 1100},
		{"redondea a centavos", 3, 10, 1, 11, 10.25},
		{"misma compra al mismo costo no cambia nada", 5, 800, 5, 800, 800},
		{"stock negativo por un ajuste: costo de la compra", -2, 900, 5, 1200, 1200},
		{"compra gratis (obsequio del proveedor)", 10, 1000, 10, 0, 500},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			assert.InDelta(t, tc.want, weightedCost(tc.stock, tc.cost, tc.qty, tc.unitCost), 1e-9)
		})
	}
}
