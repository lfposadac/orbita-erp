package einvoicing

import (
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// Ejemplo del anexo técnico de la DIAN: con estos datos el CUFE publicado es
// 8bb918b1…5bd9b4. Si esta prueba falla, ninguna factura pasaría la validación.
func TestCufeMatchesDianExample(t *testing.T) {
	in := CufeInput{
		Number:      "323200000129",
		IssuedAt:    time.Date(2019, 1, 16, 10, 53, 10, 0, colombia),
		Subtotal:    "1500000.00",
		IVA:         "285000.00",
		INC:         "0",
		ICA:         "0.00",
		Total:       "1785000.00",
		IssuerNIT:   "700085371",
		BuyerID:     "800199436",
		TechKey:     "693ff6f2a553c3646a063436fd4dd9ded0311471",
		Environment: EnvProduction,
	}
	assert.Equal(t, "3232000001292019-01-1610:53:10-05:001500000.0001285000.00040.00030.00"+
		"1785000.00700085371800199436693ff6f2a553c3646a063436fd4dd9ded03114711", cufeSource(in))
	assert.Equal(t, "8bb918b19ba22a694f1da11c643b5e9de39adf60311cf179179e9b33381030bcd4c3c3f156c506ed5908f9276f5bd9b4", Cufe(in))

	// La hora se toma en Colombia aunque llegue en UTC.
	in.IssuedAt = time.Date(2019, 1, 16, 15, 53, 10, 0, time.UTC)
	assert.Equal(t, "8bb918b19ba22a694f1da11c643b5e9de39adf60311cf179179e9b33381030bcd4c3c3f156c506ed5908f9276f5bd9b4", Cufe(in))

	// Pruebas y producción dan CUFE distintos.
	in.Environment = EnvTest
	assert.NotEqual(t, "8bb918b19ba22a694f1da11c643b5e9de39adf60311cf179179e9b33381030bcd4c3c3f156c506ed5908f9276f5bd9b4", Cufe(in))
	assert.Len(t, Cufe(in), 96)
}

func TestMoney(t *testing.T) {
	for in, want := range map[string]string{"": "0.00", "0": "0.00", "1500000": "1500000.00", "12.5": "12.50", "7.25": "7.25", " 3.10 ": "3.10"} {
		assert.Equal(t, want, money(in), in)
	}
}

func TestCheckDigit(t *testing.T) {
	for nit, dv := range map[string]string{
		"800197268": "4", // la DIAN
		"860034313": "7",
		"1":         "8",
	} {
		got, err := CheckDigit(nit)
		require.NoError(t, err, nit)
		assert.Equal(t, dv, got, nit)
	}
	for _, bad := range []string{"", "12a4", "1234567890123456"} {
		_, err := CheckDigit(bad)
		assert.Error(t, err, bad)
	}
}

func TestParseTaxID(t *testing.T) {
	id, err := ParseTaxID("800.197.268-4", true)
	require.NoError(t, err)
	assert.Equal(t, Identification{Number: "800197268", DV: "4", Type: "31"}, id)

	id, err = ParseTaxID("800197268", true) // empresa sin DV: se calcula
	require.NoError(t, err)
	assert.Equal(t, "4", id.DV)

	id, err = ParseTaxID("1020304050", false) // persona: cédula
	require.NoError(t, err)
	assert.Equal(t, Identification{Number: "1020304050", Type: "13"}, id)

	id, err = ParseTaxID("  ", false)
	require.NoError(t, err)
	assert.Equal(t, Identification{Number: consumerID, Type: "13"}, id)

	_, err = ParseTaxID("800197268-5", true)
	assert.ErrorContains(t, err, "dígito de verificación")
	_, err = ParseTaxID("CE-12", false)
	assert.Error(t, err)
}

func TestQRURL(t *testing.T) {
	assert.Equal(t, "https://catalogo-vpfe.dian.gov.co/document/searchqr?documentkey=abc", QRURL(EnvProduction, "abc"))
	assert.Equal(t, "https://catalogo-vpfe-hab.dian.gov.co/document/searchqr?documentkey=abc", QRURL(EnvTest, "abc"))
}

func FuzzParseTaxID(f *testing.F) {
	for _, s := range []string{"800197268-4", "1020304050", "", "9-", "-", "00000000000000000000-0"} {
		f.Add(s, true)
		f.Add(s, false)
	}
	f.Fuzz(func(t *testing.T, raw string, company bool) {
		id, err := ParseTaxID(raw, company)
		if err != nil {
			return
		}
		if id.Type == "31" {
			dv, err := CheckDigit(id.Number)
			if err != nil || dv != id.DV {
				t.Fatalf("NIT aceptado con DV incorrecto: %q → %+v", raw, id)
			}
		}
		if id.Number == "" {
			t.Fatalf("identificación vacía para %q", raw)
		}
	})
}
