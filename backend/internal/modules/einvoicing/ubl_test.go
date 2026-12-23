package einvoicing

import (
	"encoding/xml"
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func sampleInvoice() Invoice {
	return Invoice{
		Number: "SETP990000001", CUFE: strings.Repeat("a", 96), IssuedAt: "2026-12-23", IssuedTime: "10:00:00-05:00",
		DueDate: "2027-01-22", Environment: EnvTest, Currency: "COP", Notes: "Gracias & hasta pronto <3", Credit: true,
		Resolution: Resolution{Number: "18760000001", Prefix: "SETP", From: 990000000, To: 995000000, ValidFrom: "2019-01-19", ValidTo: "2030-01-19"},
		Supplier: Party{Name: "Andina Tech Supply S.A.S.", ID: Identification{Number: "900111222", DV: "3", Type: "31"}, PersonType: 1,
			TaxLevelCodes: "O-13;O-15", TaxScheme: "01", Address: "Cra 43A # 1-50", City: "Medellín", CityCode: "05001",
			Department: "Antioquia", DepartmentCode: "05", Email: "facturas@andina.example"},
		Customer: Party{Name: "Cliente", ID: Identification{Number: "800197268", DV: "4", Type: "31"}, PersonType: 1, City: "Bogotá"},
		Lines: []Line{
			{Description: "Portátil", SKU: "LAP-1", Qty: "2.00", UnitPrice: "1000000.00", DiscountPct: "10.00", Gross: "2000000.00",
				Subtotal: "1800000.00", TaxRate: "19.00", Tax: "342000.00"},
			{Description: "Instalación", Qty: "1.00", UnitPrice: "100000.00", DiscountPct: "0", Gross: "100000.00",
				Subtotal: "100000.00", TaxRate: "0.00", Tax: "0.00"},
		},
		Subtotal: "1900000.00", TaxTotal: "342000.00", Total: "2242000.00", QR: QRURL(EnvTest, strings.Repeat("a", 96)),
	}
}

// parsed es lo mínimo del XML que se vuelve a leer para comprobarlo.
type parsed struct {
	ID   string `xml:"ID"`
	UUID struct {
		SchemeName string `xml:"schemeName,attr"`
		Value      string `xml:",chardata"`
	} `xml:"UUID"`
	Profile  string `xml:"ProfileExecutionID"`
	Note     string `xml:"Note"`
	Count    int    `xml:"LineCountNumeric"`
	TaxTotal struct {
		Subtotals []struct {
			Base    string `xml:"TaxableAmount"`
			Tax     string `xml:"TaxAmount"`
			Percent string `xml:"TaxCategory>Percent"`
		} `xml:"TaxSubtotal"`
	} `xml:"TaxTotal"`
	Payable string `xml:"LegalMonetaryTotal>PayableAmount"`
	Lines   []struct {
		Extension string `xml:"LineExtensionAmount"`
		Discount  string `xml:"AllowanceCharge>Amount"`
	} `xml:"InvoiceLine"`
	QR     string `xml:"UBLExtensions>UBLExtension>ExtensionContent>DianExtensions>QRCode"`
	Prefix string `xml:"UBLExtensions>UBLExtension>ExtensionContent>DianExtensions>InvoiceControl>AuthorizedInvoices>Prefix"`
}

func TestBuildXMLIsWellFormedAndConsistent(t *testing.T) {
	out, err := BuildXML(sampleInvoice())
	require.NoError(t, err)
	s := string(out)
	require.True(t, strings.HasPrefix(s, `<?xml version="1.0" encoding="UTF-8"?>`))
	assert.Contains(t, s, `<Invoice xmlns="urn:oasis:names:specification:ubl:schema:xsd:Invoice-2"`)
	assert.Contains(t, s, `<cbc:CompanyID schemeAgencyID="195"`)
	assert.Contains(t, s, "ds:Signature") // aviso de dónde va la firma
	assert.Contains(t, s, "Gracias &amp; hasta pronto &lt;3")
	assert.NotContains(t, s, "<!---->")

	var p parsed
	require.NoError(t, xml.Unmarshal(out, &p))
	assert.Equal(t, "SETP990000001", p.ID)
	assert.Equal(t, "CUFE-SHA384", p.UUID.SchemeName)
	assert.Equal(t, "2", p.Profile) // pruebas
	assert.Equal(t, 2, p.Count)
	assert.Equal(t, "2242000.00", p.Payable)
	assert.Equal(t, "SETP", p.Prefix)
	assert.True(t, strings.HasPrefix(p.QR, "https://catalogo-vpfe-hab.dian.gov.co/"))

	require.Len(t, p.TaxTotal.Subtotals, 2) // 0 % y 19 %
	assert.Equal(t, "0.00", p.TaxTotal.Subtotals[0].Percent)
	assert.Equal(t, "100000.00", p.TaxTotal.Subtotals[0].Base)
	assert.Equal(t, "19.00", p.TaxTotal.Subtotals[1].Percent)
	assert.Equal(t, "1800000.00", p.TaxTotal.Subtotals[1].Base)
	assert.Equal(t, "342000.00", p.TaxTotal.Subtotals[1].Tax)

	require.Len(t, p.Lines, 2)
	assert.Equal(t, "200000.00", p.Lines[0].Discount)
	assert.Empty(t, p.Lines[1].Discount)
}

func TestDecimal(t *testing.T) {
	assert.Equal(t, "0.30", parseDecimal("0.1").add(parseDecimal("0.2")).String())
	assert.Equal(t, "-1.05", parseDecimal("-1.05").String())
	assert.Equal(t, "199999.99", parseDecimal("200000").sub(parseDecimal("0.01")).String())
	assert.True(t, parseDecimal("abc").isZero())
}
