package purchases

import (
	"errors"
	"math"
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

const uuid = "3f2b8c1e-9a4d-4e6f-8b7a-1c2d3e4f5a6b"

func TestDocNumber(t *testing.T) {
	assert.Equal(t, "OC-00001", docNumber(1))
	assert.Equal(t, "OC-12345", docNumber(12345))
}

func TestCheckLineInput(t *testing.T) {
	cases := []struct {
		name    string
		line    lineReq
		wantErr string
	}{
		{"válida", lineReq{ProductID: uuid, Qty: 10}, ""},
		{"fraccionada", lineReq{ProductID: uuid, Qty: 0.5}, ""},
		{"sin producto", lineReq{Qty: 1}, "línea 2: elige un producto"},
		{"producto con inyección", lineReq{ProductID: uuid + "' OR 1=1", Qty: 1}, "línea 2: elige un producto"},
		{"cantidad cero", lineReq{ProductID: uuid}, "línea 2: la cantidad debe ser mayor que cero"},
		{"cantidad negativa", lineReq{ProductID: uuid, Qty: -3}, "línea 2: la cantidad debe ser mayor que cero"},
		{"cantidad NaN", lineReq{ProductID: uuid, Qty: math.NaN()}, "línea 2: la cantidad debe ser mayor que cero"},
		{"cantidad absurda", lineReq{ProductID: uuid, Qty: 1e10}, "línea 2: la cantidad debe ser mayor que cero"},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			l := tc.line
			err := checkLineInput(2, &l)
			if tc.wantErr == "" {
				assert.NoError(t, err)
				return
			}
			requireAPIError(t, err, http.StatusBadRequest, tc.wantErr)
		})
	}
}

func TestCompleteLine(t *testing.T) {
	teclado := productDefaults{Name: "Teclado", Cost: 80_000, TaxRate: 19, Active: true}
	cases := []struct {
		name     string
		line     lineReq
		prod     productDefaults
		wantErr  string
		wantDesc string
		wantCost float64
		wantTax  float64
	}{
		{name: "toma nombre, último costo e IVA del producto", line: lineReq{}, prod: teclado, wantDesc: "Teclado", wantCost: 80_000, wantTax: 19},
		{name: "el costo negociado gana", line: lineReq{Description: "Teclado (lote)", UnitCost: ptr(75_000.0), TaxRate: ptr(0.0)}, prod: teclado,
			wantDesc: "Teclado (lote)", wantCost: 75_000, wantTax: 0},
		{name: "costo cero (obsequio del proveedor)", line: lineReq{UnitCost: ptr(0.0)}, prod: teclado, wantDesc: "Teclado", wantCost: 0, wantTax: 19},
		{name: "producto inactivo", line: lineReq{}, prod: productDefaults{Name: "Mouse viejo"}, wantErr: "línea 1: el producto Mouse viejo está inactivo"},
		{name: "costo negativo", line: lineReq{UnitCost: ptr(-1.0)}, prod: teclado, wantErr: "línea 1: costo inválido"},
		{name: "costo infinito", line: lineReq{UnitCost: ptr(math.Inf(1))}, prod: teclado, wantErr: "línea 1: costo inválido"},
		{name: "IVA mayor a 100", line: lineReq{TaxRate: ptr(120.0)}, prod: teclado, wantErr: "línea 1: IVA inválido"},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			l := tc.line
			err := completeLine(1, &l, tc.prod)
			if tc.wantErr != "" {
				requireAPIError(t, err, http.StatusBadRequest, tc.wantErr)
				return
			}
			require.NoError(t, err)
			assert.Equal(t, tc.wantDesc, l.Description)
			assert.InDelta(t, tc.wantCost, *l.UnitCost, 1e-9)
			assert.InDelta(t, tc.wantTax, *l.TaxRate, 1e-9)
		})
	}
}

// Ciclo de vida: qué se puede hacer en cada estado.
func TestOrderLifecycle(t *testing.T) {
	cases := []struct {
		status                        string
		editable, receivable, cancels bool
	}{
		{StatusDraft, true, true, true},
		{StatusSent, false, true, true},
		{StatusPartial, false, true, false},
		{StatusReceived, false, false, false},
		{StatusCancelled, false, false, false},
	}
	for _, tc := range cases {
		t.Run(tc.status, func(t *testing.T) {
			assert.Equal(t, tc.editable, editable(tc.status), "editable")
			assert.Equal(t, tc.receivable, checkReceivable(tc.status, "OC-00001") == nil, "recibir")
			assert.Equal(t, tc.cancels, checkCancellable(tc.status, "OC-00001") == nil, "anular")
		})
	}
	requireAPIError(t, checkCancellable(StatusPartial, "OC-00001"), http.StatusConflict, "la orden ya tiene mercancía recibida; corrige el inventario con un ajuste")
	requireAPIError(t, checkReceivable(StatusReceived, "OC-00001"), http.StatusConflict, "la orden OC-00001 ya se recibió completa")
}

func TestManualStatusChanges(t *testing.T) {
	cases := []struct {
		from, to string
		ok       bool
	}{
		{StatusDraft, StatusSent, true},
		{StatusSent, StatusDraft, true},
		{StatusDraft, StatusReceived, false}, // solo recibiendo
		{StatusSent, StatusCancelled, false}, // solo anulando
		{StatusPartial, StatusDraft, false},
		{StatusReceived, StatusSent, false},
		{StatusDraft, "", false},
	}
	for _, tc := range cases {
		assert.Equal(t, tc.ok, canSetStatus(tc.from, tc.to), "%s → %s", tc.from, tc.to)
	}
}

func TestPlanReceipt(t *testing.T) {
	lines := []pendingLine{
		{ID: "a", ProductID: "p1", Qty: 10, ReceivedQty: 0, UnitCost: 100},
		{ID: "b", ProductID: "p2", Qty: 5, ReceivedQty: 5, UnitCost: 50}, // ya completa
		{ID: "c", ProductID: "p3", Qty: 2.5, ReceivedQty: 1, UnitCost: 10},
	}
	cases := []struct {
		name    string
		req     []receiveLineReq
		want    map[string]float64
		wantErr string
	}{
		{name: "sin cantidades recibe todo lo pendiente", want: map[string]float64{"a": 10, "c": 1.5}},
		{name: "parcial de una línea", req: []receiveLineReq{{LineID: "a", Qty: 4}}, want: map[string]float64{"a": 4}},
		{name: "cero en una línea se ignora", req: []receiveLineReq{{LineID: "a", Qty: 0}, {LineID: "c", Qty: 1.5}}, want: map[string]float64{"c": 1.5}},
		{name: "más de lo pendiente", req: []receiveLineReq{{LineID: "c", Qty: 2}}, wantErr: "la cantidad recibida debe estar entre 0 y lo pendiente (1.50)"},
		{name: "línea ya completa", req: []receiveLineReq{{LineID: "b", Qty: 1}}, wantErr: "la cantidad recibida debe estar entre 0 y lo pendiente (0.00)"},
		{name: "negativa", req: []receiveLineReq{{LineID: "a", Qty: -1}}, wantErr: "la cantidad recibida debe estar entre 0 y lo pendiente (10.00)"},
		{name: "NaN", req: []receiveLineReq{{LineID: "a", Qty: math.NaN()}}, wantErr: "la cantidad recibida debe estar entre 0 y lo pendiente (10.00)"},
		{name: "línea de otra orden", req: []receiveLineReq{{LineID: "zzz", Qty: 1}}, wantErr: "línea de la orden inválida o repetida"},
		{name: "línea repetida para recibir dos veces", req: []receiveLineReq{{LineID: "a", Qty: 6}, {LineID: "a", Qty: 6}}, wantErr: "línea de la orden inválida o repetida"},
		{name: "todo en cero", req: []receiveLineReq{{LineID: "a", Qty: 0}}, wantErr: "indica al menos una cantidad recibida"},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			got, err := planReceipt(lines, tc.req)
			if tc.wantErr != "" {
				var ae *httpx.APIError
				require.True(t, errors.As(err, &ae))
				assert.Equal(t, tc.wantErr, ae.Msg)
				return
			}
			require.NoError(t, err)
			gotMap := map[string]float64{}
			for _, r := range got {
				gotMap[r.Line.ID] = r.Qty
			}
			assert.Equal(t, tc.want, gotMap)
		})
	}

	_, err := planReceipt([]pendingLine{{ID: "a", Qty: 3, ReceivedQty: 3}}, nil)
	requireAPIError(t, err, http.StatusConflict, "no hay nada pendiente por recibir")
}

func TestStatusAfterReceipt(t *testing.T) {
	lines := []pendingLine{{ID: "a", Qty: 10, ReceivedQty: 6}, {ID: "b", Qty: 2, ReceivedQty: 0}}
	assert.Equal(t, StatusPartial, statusAfterReceipt(lines, []receipt{{Line: lines[0], Qty: 4}}))
	assert.Equal(t, StatusReceived, statusAfterReceipt(lines, []receipt{{Line: lines[0], Qty: 4}, {Line: lines[1], Qty: 2}}))
	assert.Equal(t, StatusReceived, statusAfterReceipt([]pendingLine{{ID: "c", Qty: 0.3, ReceivedQty: 0.1}}, []receipt{{Line: pendingLine{ID: "c"}, Qty: 0.2}}), "0.1 + 0.2 completa 0.3")
}

func FuzzPlanReceipt(f *testing.F) {
	f.Add(10.0, 3.0, 4.0, 4.0)
	f.Add(2.5, 1.0, 1.5, math.NaN())
	f.Fuzz(func(t *testing.T, qty, received, a, b float64) {
		if !(qty > 0 && qty <= maxQty && received >= 0 && received <= qty) {
			t.Skip() // estados que la base de datos no permite (CHECK)
		}
		lines := []pendingLine{{ID: "a", Qty: qty, ReceivedQty: received}, {ID: "b", Qty: qty, ReceivedQty: received}}
		got, err := planReceipt(lines, []receiveLineReq{{LineID: "a", Qty: a}, {LineID: "b", Qty: b}})
		if err != nil {
			return
		}
		for _, r := range got {
			if !(r.Qty > 0) || r.Line.ReceivedQty+r.Qty > r.Line.Qty+2*qtyEpsilon+0.005 {
				t.Fatalf("recepción fuera de rango aceptada: %+v", r)
			}
		}
	})
}
