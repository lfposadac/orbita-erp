package einvoicing

import (
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func validProfile() profileReq {
	return profileReq{NIT: "800.197.268", DV: "4", LegalName: "Empresa S.A.S.", PersonType: 1, TaxLevelCodes: "o-13; O-15",
		Address: "Cra 1 # 2-3", City: "Medellín", CityCode: "05001", Department: "Antioquia", DepartmentCode: "05",
		Email: "facturas@empresa.example"}
}

func TestNormalizeProfile(t *testing.T) {
	p := validProfile()
	require.NoError(t, normalizeProfile(&p))
	assert.Equal(t, "800197268", p.NIT)
	assert.Equal(t, "O-13;O-15", p.TaxLevelCodes)
	assert.Equal(t, "01", p.TaxScheme)
	assert.Equal(t, EnvTest, p.Environment) // por defecto, pruebas

	cases := map[string]func(*profileReq){
		"dígito de verificación": func(p *profileReq) { p.DV = "5" },
		"entre 5 y 15 dígitos":   func(p *profileReq) { p.NIT = "12-3" },
		"obligatorios":           func(p *profileReq) { p.City = " " },
		"tipo de persona":        func(p *profileReq) { p.PersonType = 3 },
		"responsabilidades":      func(p *profileReq) { p.TaxLevelCodes = "O 13 y O 15" },
		"tributo":                func(p *profileReq) { p.TaxScheme = "02" },
		"códigos DANE":           func(p *profileReq) { p.CityCode = "11001" }, // Bogotá no está en Antioquia
		"correo":                 func(p *profileReq) { p.Email = "no-es-correo" },
		"ambiente":               func(p *profileReq) { p.Environment = "staging" },
	}
	for want, mutate := range cases {
		p := validProfile()
		mutate(&p)
		assert.ErrorContains(t, normalizeProfile(&p), want, want)
	}
}

func validResolution() resolutionReq {
	return resolutionReq{ResolutionNumber: "18760000001", Prefix: "setp", FromNumber: 990000000, ToNumber: 995000000,
		ValidFrom: "2019-01-19", ValidTo: "2030-01-19", TechnicalKey: "fc8eac422eba16e22ffd8c6f94b3f40a6e38162c"}
}

func TestNormalizeResolution(t *testing.T) {
	r := validResolution()
	require.NoError(t, normalizeResolution(&r))
	assert.Equal(t, "SETP", r.Prefix)
	assert.Equal(t, int64(990000000), *r.NextNumber) // empieza en el primer número autorizado

	next := int64(990000150) // migrando desde otro sistema
	r = validResolution()
	r.NextNumber = &next
	require.NoError(t, normalizeResolution(&r))

	cases := map[string]func(*resolutionReq){
		"número de resolución":  func(r *resolutionReq) { r.ResolutionNumber = "18-76" },
		"prefijo":               func(r *resolutionReq) { r.Prefix = "FACTU" },
		"rango":                 func(r *resolutionReq) { r.ToNumber = r.FromNumber - 1 },
		"rango autorizado":      func(r *resolutionReq) { r.FromNumber, r.ToNumber = 1, maxRange+2 },
		"siguiente número":      func(r *resolutionReq) { n := r.ToNumber + 1; r.NextNumber = &n },
		"fechas de vigencia":    func(r *resolutionReq) { r.ValidTo = "2018-12-31" },
		"fechas":                func(r *resolutionReq) { r.ValidFrom = "19/01/2019" },
		"clave técnica":         func(r *resolutionReq) { r.TechnicalKey = "corta" },
		"clave técnica no es v": func(r *resolutionReq) { r.TechnicalKey = "abc def ghi jkl" },
	}
	for want, mutate := range cases {
		r := validResolution()
		mutate(&r)
		assert.Error(t, normalizeResolution(&r), want)
	}
}

func day(s string) time.Time {
	t, err := time.Parse(time.DateOnly, s)
	if err != nil {
		panic(err)
	}
	return t
}

func TestResolutionState(t *testing.T) {
	from, to := day("2026-01-01"), day("2027-01-01")
	tests := []struct {
		name  string
		today string
		next  int64
		check func(*testing.T, ResolutionState)
	}{
		{"vigente y holgada", "2026-06-01", 1, func(t *testing.T, s ResolutionState) {
			assert.Equal(t, int64(1000), s.Remaining)
			assert.Equal(t, ResolutionState{Remaining: 1000}, s)
			assert.NoError(t, checkUsable(s))
		}},
		{"quedan pocos", "2026-06-01", 950, func(t *testing.T, s ResolutionState) {
			assert.True(t, s.RunningLow)
			assert.NoError(t, checkUsable(s))
		}},
		{"agotada", "2026-06-01", 1001, func(t *testing.T, s ResolutionState) {
			assert.True(t, s.Exhausted)
			assert.False(t, s.RunningLow)
			assert.ErrorContains(t, checkUsable(s), "se agotó")
		}},
		{"vence pronto", "2026-12-10", 1, func(t *testing.T, s ResolutionState) {
			assert.True(t, s.ExpiringSoon)
			assert.NoError(t, checkUsable(s))
		}},
		{"último día vigente", "2027-01-01", 1, func(t *testing.T, s ResolutionState) {
			assert.False(t, s.Expired)
			assert.NoError(t, checkUsable(s))
		}},
		{"vencida", "2027-01-02", 1, func(t *testing.T, s ResolutionState) {
			assert.True(t, s.Expired)
			assert.ErrorContains(t, checkUsable(s), "vencida")
		}},
		{"todavía no vigente", "2025-12-31", 1, func(t *testing.T, s ResolutionState) {
			assert.ErrorContains(t, checkUsable(s), "todavía no")
		}},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			tt.check(t, resolutionState(day(tt.today), 1, 1000, tt.next, from, to))
		})
	}
}

func TestCheckEmittable(t *testing.T) {
	for _, st := range []string{"issued", "partial", "paid"} {
		assert.NoError(t, checkEmittable("invoice", st), st)
	}
	assert.ErrorContains(t, checkEmittable("invoice", "void"), "anulada")
	assert.ErrorContains(t, checkEmittable("order", "confirmed"), "solo las facturas")
}

func TestNewProvider(t *testing.T) {
	p, err := NewProvider("")
	require.NoError(t, err)
	assert.Equal(t, "none", p.Name())
	_, err = p.Send(t.Context(), Submission{})
	assert.ErrorIs(t, err, ErrNoProvider)
	_, err = NewProvider("acme")
	assert.Error(t, err)
	assert.False(t, validReceipt(Receipt{Status: "generated"}))
	assert.True(t, validReceipt(Receipt{Status: StatusAccepted}))
}

func TestCreditConcept(t *testing.T) {
	two, six := 2, 6
	cases := []struct {
		name          string
		requested     *int
		note, invoice string
		want          int
		wantErr       bool
	}{
		{"acredita toda la factura: anulación", nil, "1190000.00", "1190000", 2, false},
		{"acredita una parte: devolución parcial", nil, "100.00", "1190000.00", 1, false},
		{"el pedido manda", &two, "100.00", "1190000.00", 2, false},
		{"fuera de la tabla 13.2.4", &six, "100.00", "1190000.00", 0, true},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			got, err := creditConcept(c.requested, c.note, c.invoice)
			if c.wantErr {
				assert.Error(t, err)
				return
			}
			assert.NoError(t, err)
			assert.Equal(t, c.want, got)
		})
	}
	assert.Equal(t, "Ajuste de precio. Motivo: precio pactado distinto", creditDescription(4, " precio pactado distinto "))
	// La DIAN pide al menos 20 caracteres.
	assert.Equal(t, "Corrección de la factura electrónica: Otros", creditDescription(5, ""))
	assert.Equal(t, "Otros. Motivo: error", creditDescription(5, "error"))
}

func TestDebitConcept(t *testing.T) {
	c, err := debitConcept(nil)
	require.NoError(t, err)
	assert.Equal(t, 4, c, "sin concepto: otros")
	for _, ok := range []int{1, 2, 3, 4} {
		c, err := debitConcept(&ok)
		require.NoError(t, err)
		assert.Equal(t, ok, c)
	}
	for _, bad := range []int{0, 5, -1} {
		_, err := debitConcept(&bad)
		assert.Error(t, err)
	}
	assert.GreaterOrEqual(t, len([]rune(debitDescription(4, ""))), 20)
	assert.Contains(t, debitDescription(2, "flete"), "Gastos por cobrar. Motivo: flete")
}
