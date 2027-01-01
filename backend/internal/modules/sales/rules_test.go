package sales

import (
	"errors"
	"net/http"
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"orbita/internal/platform/httpx"
)

func ptr[T any](v T) *T { return &v }

// requireAPIError comprueba código HTTP y mensaje de un error para el usuario.
func requireAPIError(t *testing.T, err error, status int, msg string) {
	t.Helper()
	var ae *httpx.APIError
	require.True(t, errors.As(err, &ae), "se esperaba un error para el usuario, llegó %v", err)
	assert.Equal(t, status, ae.Status)
	assert.Equal(t, msg, ae.Msg)
}

func TestDocNumber(t *testing.T) {
	cases := []struct {
		kind string
		n    int
		want string
	}{
		{KindQuote, 1, "COT-00001"},
		{KindOrder, 42, "PED-00042"},
		{KindInvoice, 1234, "FAC-01234"},
		{KindCreditNote, 7, "NC-00007"},
		{KindInvoice, 123456, "FAC-123456"}, // más de 5 dígitos no se trunca
	}
	for _, tc := range cases {
		assert.Equal(t, tc.want, docNumber(tc.kind, tc.n))
	}
}

func TestInitialStatus(t *testing.T) {
	cases := []struct {
		kind    string
		want    string
		wantErr bool
	}{
		{KindQuote, StatusDraft, false},
		{KindOrder, StatusConfirmed, false},
		{KindInvoice, "", true}, // las facturas salen de un pedido
		{"", "", true},
		{"receipt", "", true},
	}
	for _, tc := range cases {
		t.Run(tc.kind, func(t *testing.T) {
			got, err := initialStatus(tc.kind)
			if tc.wantErr {
				requireAPIError(t, err, http.StatusBadRequest, "solo se crean cotizaciones o pedidos; las facturas salen de un pedido")
				return
			}
			require.NoError(t, err)
			assert.Equal(t, tc.want, got)
		})
	}
}

func TestCheckLineCount(t *testing.T) {
	for _, n := range []int{1, 2, 200} {
		assert.NoError(t, checkLineCount(n), "%d líneas", n)
	}
	for _, n := range []int{0, 201, 10_000} {
		requireAPIError(t, checkLineCount(n), http.StatusBadRequest, "el documento debe tener entre 1 y 200 líneas")
	}
}

func TestCheckLineInput(t *testing.T) {
	const uuid = "3f2b8c1e-9a4d-4e6f-8b7a-1c2d3e4f5a6b"
	cases := []struct {
		name    string
		line    lineReq
		wantErr string
		check   func(t *testing.T, l lineReq)
	}{
		{name: "línea libre válida", line: lineReq{Description: "Instalación", Qty: 1}},
		{name: "cantidad fraccionada", line: lineReq{Qty: 0.5}},
		{name: "cantidad cero", line: lineReq{Qty: 0}, wantErr: "línea 3: la cantidad debe ser mayor que cero"},
		{name: "cantidad negativa", line: lineReq{Qty: -2}, wantErr: "línea 3: la cantidad debe ser mayor que cero"},
		{name: "cantidad absurda", line: lineReq{Qty: 2e9}, wantErr: "línea 3: la cantidad debe ser mayor que cero"},
		{name: "descuento negativo", line: lineReq{Qty: 1, DiscountPct: -1}, wantErr: "línea 3: descuento inválido"},
		{name: "descuento mayor a 100", line: lineReq{Qty: 1, DiscountPct: 100.01}, wantErr: "línea 3: descuento inválido"},
		{name: "descuento total", line: lineReq{Qty: 1, DiscountPct: 100}},
		{name: "producto con id inválido", line: lineReq{Qty: 1, ProductID: ptr("1; DROP TABLE products")}, wantErr: "línea 3: producto inválido"},
		{name: "producto con uuid", line: lineReq{Qty: 1, ProductID: ptr(uuid)}, check: func(t *testing.T, l lineReq) {
			require.NotNil(t, l.ProductID)
			assert.Equal(t, uuid, *l.ProductID)
		}},
		{name: "producto vacío es línea libre", line: lineReq{Qty: 1, ProductID: ptr("")}, check: func(t *testing.T, l lineReq) {
			assert.Nil(t, l.ProductID)
		}},
		{name: "recorta la descripción", line: lineReq{Qty: 1, Description: "  Soporte  "}, check: func(t *testing.T, l lineReq) {
			assert.Equal(t, "Soporte", l.Description)
		}},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			l := tc.line
			err := checkLineInput(3, &l)
			if tc.wantErr != "" {
				requireAPIError(t, err, http.StatusBadRequest, tc.wantErr)
				return
			}
			require.NoError(t, err)
			if tc.check != nil {
				tc.check(t, l)
			}
		})
	}
}

func TestCompleteLine(t *testing.T) {
	product := &productDefaults{Name: "Teclado", Price: 120_000, TaxRate: 19, Active: true}
	cases := []struct {
		name      string
		line      lineReq
		prod      *productDefaults
		wantErr   string
		wantDesc  string
		wantPrice float64
		wantTax   float64
	}{
		{name: "toma nombre, precio e IVA del producto", line: lineReq{Qty: 1}, prod: product,
			wantDesc: "Teclado", wantPrice: 120_000, wantTax: 19},
		{name: "lo escrito gana sobre el catálogo", line: lineReq{Qty: 1, Description: "Teclado mecánico", UnitPrice: ptr(99_000.0), TaxRate: ptr(5.0)}, prod: product,
			wantDesc: "Teclado mecánico", wantPrice: 99_000, wantTax: 5},
		{name: "precio cero es válido (obsequio)", line: lineReq{Qty: 1, UnitPrice: ptr(0.0)}, prod: product,
			wantDesc: "Teclado", wantPrice: 0, wantTax: 19},
		{name: "IVA cero explícito no se reemplaza", line: lineReq{Qty: 1, TaxRate: ptr(0.0)}, prod: product,
			wantDesc: "Teclado", wantPrice: 120_000, wantTax: 0},
		{name: "producto inactivo", line: lineReq{Qty: 1}, prod: &productDefaults{Name: "Mouse viejo"},
			wantErr: "línea 2: el producto Mouse viejo está inactivo"},
		{name: "línea libre usa el IVA de la empresa", line: lineReq{Qty: 1, Description: "Flete", UnitPrice: ptr(15_000.0)},
			wantDesc: "Flete", wantPrice: 15_000, wantTax: 16},
		{name: "línea libre sin descripción", line: lineReq{Qty: 1, UnitPrice: ptr(1.0)}, wantErr: "línea 2: falta la descripción"},
		{name: "línea libre sin precio", line: lineReq{Qty: 1, Description: "Flete"}, wantErr: "línea 2: precio inválido"},
		{name: "precio negativo", line: lineReq{Qty: 1, Description: "x", UnitPrice: ptr(-1.0)}, wantErr: "línea 2: precio inválido"},
		{name: "precio absurdo", line: lineReq{Qty: 1, Description: "x", UnitPrice: ptr(2e12)}, wantErr: "línea 2: precio inválido"},
		{name: "IVA negativo", line: lineReq{Qty: 1, Description: "x", UnitPrice: ptr(1.0), TaxRate: ptr(-5.0)}, wantErr: "línea 2: IVA inválido"},
		{name: "IVA mayor a 100", line: lineReq{Qty: 1, Description: "x", UnitPrice: ptr(1.0), TaxRate: ptr(101.0)}, wantErr: "línea 2: IVA inválido"},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			l := tc.line
			err := completeLine(2, &l, tc.prod, 16)
			if tc.wantErr != "" {
				requireAPIError(t, err, http.StatusBadRequest, tc.wantErr)
				return
			}
			require.NoError(t, err)
			assert.Equal(t, tc.wantDesc, l.Description)
			assert.InDelta(t, tc.wantPrice, *l.UnitPrice, 1e-9)
			assert.InDelta(t, tc.wantTax, *l.TaxRate, 1e-9)
		})
	}

	t.Run("no comparte punteros con el catálogo", func(t *testing.T) {
		a, b := lineReq{Qty: 1}, lineReq{Qty: 1}
		require.NoError(t, completeLine(1, &a, product, 19))
		require.NoError(t, completeLine(2, &b, product, 19))
		*a.UnitPrice = 1
		assert.InDelta(t, 120_000, *b.UnitPrice, 1e-9)
		assert.InDelta(t, 120_000, product.Price, 1e-9)
	})
}

// Ciclo de vida completo: qué se puede hacer con cada tipo en cada estado.
func TestDocumentLifecycle(t *testing.T) {
	type want struct {
		editable  bool
		convertTo string // "" = no se convierte
		cancel    cancellation
		payable   bool
	}
	cases := []struct {
		kind, status string
		want         want
	}{
		{KindQuote, StatusDraft, want{editable: true, convertTo: KindOrder}},
		{KindQuote, StatusSent, want{editable: true, convertTo: KindOrder}},
		{KindQuote, StatusAccepted, want{convertTo: KindOrder}},
		{KindQuote, StatusRejected, want{}},
		{KindQuote, StatusConverted, want{}},
		{KindOrder, StatusConfirmed, want{convertTo: KindInvoice, cancel: cancelOrder}},
		{KindOrder, StatusDelivered, want{convertTo: KindInvoice, cancel: cancelOrder}},
		{KindOrder, StatusInvoiced, want{}},
		{KindOrder, StatusCancelled, want{}},
		{KindInvoice, StatusIssued, want{cancel: voidInvoice, payable: true}},
		{KindInvoice, StatusPartial, want{payable: true}},
		{KindInvoice, StatusPaid, want{}},
		{KindInvoice, StatusVoid, want{}},
	}
	for _, tc := range cases {
		t.Run(tc.kind+"/"+tc.status, func(t *testing.T) {
			assert.Equal(t, tc.want.editable, editable(tc.kind, tc.status), "editable")

			conv, err := conversionFor(tc.kind, tc.status, "DOC-1")
			if tc.want.convertTo == "" {
				requireAPIError(t, err, http.StatusConflict, "el documento DOC-1 ("+tc.status+") no se puede convertir")
			} else {
				require.NoError(t, err)
				assert.Equal(t, tc.want.convertTo, conv.Target)
			}

			action, err := cancellationFor(tc.kind, tc.status, "DOC-1")
			if tc.want.cancel == 0 {
				require.Error(t, err)
			} else {
				require.NoError(t, err)
				assert.Equal(t, tc.want.cancel, action)
			}

			if tc.want.payable {
				assert.NoError(t, checkPayable(tc.kind, tc.status))
			} else {
				requireAPIError(t, checkPayable(tc.kind, tc.status), http.StatusConflict, "solo se registran pagos en facturas y notas débito pendientes")
			}
		})
	}
}

func TestConversionEffects(t *testing.T) {
	toOrder, err := conversionFor(KindQuote, StatusAccepted, "COT-00001")
	require.NoError(t, err)
	assert.Equal(t, conversion{Target: KindOrder, TargetStatus: StatusConfirmed, SourceStatus: StatusConverted, MovesStock: true}, toOrder)

	toInvoice, err := conversionFor(KindOrder, StatusDelivered, "PED-00001")
	require.NoError(t, err)
	assert.Equal(t, conversion{Target: KindInvoice, TargetStatus: StatusIssued, SourceStatus: StatusInvoiced, HasDueDate: true}, toInvoice,
		"facturar no mueve inventario: ya lo descontó el pedido")
}

func TestCancellingPaidInvoiceExplainsWhy(t *testing.T) {
	for _, st := range []string{StatusPartial, StatusPaid} {
		_, err := cancellationFor(KindInvoice, st, "FAC-00001")
		requireAPIError(t, err, http.StatusConflict, "la factura tiene pagos registrados; no se puede anular")
	}
}

func TestManualStatusChanges(t *testing.T) {
	cases := []struct {
		kind, from, to string
		ok             bool
	}{
		{KindQuote, StatusDraft, StatusSent, true},
		{KindQuote, StatusDraft, StatusAccepted, true},
		{KindQuote, StatusDraft, StatusRejected, true},
		{KindQuote, StatusSent, StatusDraft, true},
		{KindQuote, StatusRejected, StatusDraft, true},
		{KindQuote, StatusRejected, StatusAccepted, false},
		{KindQuote, StatusAccepted, StatusDraft, false},
		{KindQuote, StatusDraft, StatusConverted, false}, // solo por conversión
		{KindOrder, StatusConfirmed, StatusDelivered, true},
		{KindOrder, StatusDelivered, StatusConfirmed, false},
		{KindOrder, StatusConfirmed, StatusCancelled, false}, // solo anulando (devuelve stock)
		{KindInvoice, StatusIssued, StatusPaid, false},       // solo con pagos
		{KindInvoice, StatusIssued, StatusVoid, false},
		{"desconocido", StatusDraft, StatusSent, false},
		{KindQuote, StatusDraft, "", false},
	}
	for _, tc := range cases {
		assert.Equal(t, tc.ok, canSetStatus(tc.kind, tc.from, tc.to), "%s: %s → %s", tc.kind, tc.from, tc.to)
	}
}

func TestDueDays(t *testing.T) {
	cases := map[int]int{-5: 30, 0: 30, 1: 1, 15: 15, 30: 30, 365: 365, 366: 30, 10_000: 30}
	for in, want := range cases {
		assert.Equal(t, want, dueDays(in), "due_days=%d", in)
	}
}

func TestNormalizePayment(t *testing.T) {
	cases := []struct {
		name       string
		amount     float64
		method     string
		wantAmount float64
		wantMethod string
		wantErr    string
	}{
		{"transferencia por defecto", 100, "", 100, "transfer", ""},
		{"redondea a centavos", 10.005, "cash", 10.01, "cash", ""},
		{"tarjeta", 50.5, "card", 50.5, "card", ""},
		{"otro", 1, "other", 1, "other", ""},
		{"cero", 0, "cash", 0, "", "el monto debe ser mayor que cero"},
		{"negativo", -10, "cash", 0, "", "el monto debe ser mayor que cero"},
		{"se redondea a cero", 0.004, "cash", 0, "", "el monto debe ser mayor que cero"},
		{"método inventado", 10, "bitcoin", 0, "", "método de pago inválido"},
		{"método en mayúsculas", 10, "CASH", 0, "", "método de pago inválido"},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			amount, method, err := normalizePayment(tc.amount, tc.method)
			if tc.wantErr != "" {
				requireAPIError(t, err, http.StatusBadRequest, tc.wantErr)
				return
			}
			require.NoError(t, err)
			assert.InDelta(t, tc.wantAmount, amount, 1e-9)
			assert.Equal(t, tc.wantMethod, method)
		})
	}
}

func TestApplyPayment(t *testing.T) {
	cases := []struct {
		name                string
		total, paid, amount float64
		want                string
		wantErr             string
	}{
		{"primer abono", 1190, 0, 500, StatusPartial, ""},
		{"segundo abono", 1190, 500, 300, StatusPartial, ""},
		{"salda la factura", 1190, 800, 390, StatusPaid, ""},
		{"pago único exacto", 1190, 0, 1190, StatusPaid, ""},
		{"centavos", 100.10, 0, 100.10, StatusPaid, ""}, // 100.10 en float no es exacto
		{"suma de abonos con decimales", 0.3, 0.1 + 0.1, 0.1, StatusPaid, ""},
		{"falta un centavo", 100, 0, 99.99, StatusPartial, ""},
		{"pagar de más", 1190, 800, 400, "", "el pago supera el saldo pendiente (390.00)"},
		{"factura ya pagada", 1190, 1190, 0.01, "", "el pago supera el saldo pendiente (0.00)"},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			got, err := applyPayment(tc.total, tc.paid, tc.amount)
			if tc.wantErr != "" {
				requireAPIError(t, err, http.StatusBadRequest, tc.wantErr)
				return
			}
			require.NoError(t, err)
			assert.Equal(t, tc.want, got)
		})
	}
}

func TestBalance(t *testing.T) {
	cases := []struct{ total, paid, want float64 }{
		{1190, 0, 1190},
		{1190, 1190, 0},
		{100.10, 50.05, 50.05},
		{0.3, 0.1 + 0.2, 0}, // 0.30000000000000004 no deja un saldo fantasma
	}
	for _, tc := range cases {
		assert.Equal(t, tc.want, balance(tc.total, tc.paid), "total %v, pagado %v", tc.total, tc.paid)
	}
}

func TestCheckCreditable(t *testing.T) {
	for _, st := range []string{StatusIssued, StatusPartial, StatusPaid} {
		assert.NoError(t, checkCreditable(KindInvoice, st, "FAC-00001"), st)
	}
	for _, st := range []string{StatusVoid, StatusCredited} {
		requireAPIError(t, checkCreditable(KindInvoice, st, "FAC-00001"), http.StatusConflict, "la factura FAC-00001 ("+st+") no admite notas crédito")
	}
	for _, kind := range []string{KindQuote, KindOrder, KindCreditNote} {
		requireAPIError(t, checkCreditable(kind, StatusIssued, "X"), http.StatusConflict, "solo las facturas reciben notas crédito")
	}
}

func TestCheckCreditReason(t *testing.T) {
	got, err := checkCreditReason("  Devolución por garantía  ")
	require.NoError(t, err)
	assert.Equal(t, "Devolución por garantía", got)
	for _, bad := range []string{"", "    ", "malo", strings.Repeat("á", 501)} {
		_, err := checkCreditReason(bad)
		requireAPIError(t, err, http.StatusBadRequest, "escribe el motivo de la nota crédito (entre 5 y 500 caracteres)")
	}
}

func TestCheckCreditLines(t *testing.T) {
	remaining := map[string]float64{"a": 3, "b": 0.5}
	cases := []struct {
		name    string
		req     []creditRequest
		wantErr string
	}{
		{"parcial", []creditRequest{{"a", 1}}, ""},
		{"todo lo que queda", []creditRequest{{"a", 3}, {"b", 0.5}}, ""},
		{"sin líneas", nil, "el documento debe tener entre 1 y 200 líneas"},
		{"línea ajena", []creditRequest{{"z", 1}}, "línea 1: no es una línea de esta factura"},
		{"repetida", []creditRequest{{"a", 1}, {"a", 1}}, "línea 2: está repetida"},
		{"cantidad cero", []creditRequest{{"a", 0}}, "línea 1: la cantidad debe ser mayor que cero"},
		{"cantidad negativa", []creditRequest{{"a", -1}}, "línea 1: la cantidad debe ser mayor que cero"},
		{"más de lo que queda", []creditRequest{{"b", 0.6}}, "línea 1: solo quedan 0.50 por acreditar"},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			err := checkCreditLines(tc.req, remaining)
			if tc.wantErr == "" {
				assert.NoError(t, err)
				return
			}
			requireAPIError(t, err, http.StatusBadRequest, tc.wantErr)
		})
	}
}

func TestInvoiceStatusAfter(t *testing.T) {
	cases := []struct {
		name                  string
		total, paid, credited float64
		want                  string
	}{
		{"sin pagos ni notas", 1190, 0, 0, StatusIssued},
		{"nota parcial", 1190, 0, 190, StatusPartial},
		{"pago y nota que saldan", 1190, 1000, 190, StatusPaid},
		{"pagada y luego nota: saldo a favor", 1190, 1190, 190, StatusPaid},
		{"acreditada por completo", 1190, 0, 1190, StatusCredited},
		{"pagada y acreditada por completo", 1190, 1190, 1190, StatusCredited},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			assert.Equal(t, tc.want, invoiceStatusAfter(tc.total, tc.paid, tc.credited))
		})
	}
}

func TestCheckDebitable(t *testing.T) {
	for _, st := range []string{StatusIssued, StatusPartial, StatusPaid} {
		assert.NoError(t, checkDebitable(KindInvoice, st, "FAC-00001"))
	}
	for _, st := range []string{StatusVoid, StatusCredited} {
		assert.Error(t, checkDebitable(KindInvoice, st, "FAC-00001"))
	}
	assert.Error(t, checkDebitable(KindOrder, StatusConfirmed, "PED-00001"))
	assert.Error(t, checkDebitable(KindCreditNote, StatusIssued, "NC-00001"))
	_, err := checkDebitReason("  ")
	assert.Error(t, err)
	r, err := checkDebitReason("  Intereses de mora  ")
	require.NoError(t, err)
	assert.Equal(t, "Intereses de mora", r)
	// La nota débito se cobra como una factura.
	assert.NoError(t, checkPayable(KindDebitNote, StatusIssued))
	assert.Error(t, checkPayable(KindDebitNote, StatusPaid))
}
