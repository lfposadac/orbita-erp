package einvoicing

import (
	"encoding/xml"
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestBuildCreditNoteXMLReferencesTheInvoice(t *testing.T) {
	inv := sampleInvoice()
	n := CreditNote{Number: "NC1", CUDE: strings.Repeat("b", 96), IssuedAt: "2026-12-30", IssuedTime: "09:00:00-05:00",
		Environment: EnvTest, Currency: "COP", Concept: 1, Description: creditDescription(1, "devolución de un portátil"),
		Supplier: inv.Supplier, Customer: inv.Customer, Lines: inv.Lines[:1],
		Subtotal: "900000.00", TaxTotal: "171000.00", Total: "1071000.00", QR: QRURL(EnvTest, strings.Repeat("b", 96))}
	n.Lines[0].Qty, n.Lines[0].Gross, n.Lines[0].Subtotal, n.Lines[0].Tax = "1.00", "1000000.00", "900000.00", "171000.00"
	n.Invoice.Number, n.Invoice.CUFE, n.Invoice.IssuedAt = inv.Number, inv.CUFE, inv.IssuedAt

	out, err := BuildCreditNoteXML(n)
	require.NoError(t, err)
	s := string(out)
	assert.Contains(t, s, `<CreditNote xmlns="urn:oasis:names:specification:ubl:schema:xsd:CreditNote-2"`)
	assert.NotContains(t, s, "InvoiceControl") // las notas no usan resolución de numeración

	var p struct {
		Customization string `xml:"CustomizationID"`
		Profile       string `xml:"ProfileID"`
		ID            string `xml:"ID"`
		UUID          struct {
			SchemeName string `xml:"schemeName,attr"`
			Value      string `xml:",chardata"`
		} `xml:"UUID"`
		Type        string `xml:"CreditNoteTypeCode"`
		Count       int    `xml:"LineCountNumeric"`
		Discrepancy struct {
			Code        int    `xml:"ResponseCode"`
			Description string `xml:"Description"`
		} `xml:"DiscrepancyResponse"`
		Reference struct {
			ID   string `xml:"ID"`
			UUID struct {
				SchemeName string `xml:"schemeName,attr"`
				Value      string `xml:",chardata"`
			} `xml:"UUID"`
			Date string `xml:"IssueDate"`
		} `xml:"BillingReference>InvoiceDocumentReference"`
		Payable string `xml:"LegalMonetaryTotal>PayableAmount"`
		Lines   []struct {
			Qty string `xml:"CreditedQuantity"`
		} `xml:"CreditNoteLine"`
	}
	require.NoError(t, xml.Unmarshal(out, &p))
	assert.Equal(t, "20", p.Customization)
	assert.Equal(t, "DIAN 2.1: Nota Crédito de Factura Electrónica de Venta", p.Profile)
	assert.Equal(t, "NC1", p.ID)
	assert.Equal(t, "CUDE-SHA384", p.UUID.SchemeName)
	assert.Equal(t, "91", p.Type)
	assert.Equal(t, 1, p.Count)
	assert.Equal(t, 1, p.Discrepancy.Code)
	assert.GreaterOrEqual(t, len([]rune(p.Discrepancy.Description)), 20)
	assert.Equal(t, "SETP990000001", p.Reference.ID)
	assert.Equal(t, "CUFE-SHA384", p.Reference.UUID.SchemeName)
	assert.Equal(t, inv.CUFE, p.Reference.UUID.Value)
	assert.Equal(t, "2026-12-23", p.Reference.Date)
	assert.Equal(t, "1071000.00", p.Payable)
	require.Len(t, p.Lines, 1)
	assert.Equal(t, "1.00", p.Lines[0].Qty)
}

func TestBuildDebitNoteXMLFollowsSection63(t *testing.T) {
	inv := sampleInvoice()
	n := DebitNote{Number: "ND1", CUDE: strings.Repeat("c", 96), IssuedAt: "2026-12-31", IssuedTime: "10:00:00-05:00",
		Environment: EnvTest, Currency: "COP", Concept: 1, Description: debitDescription(1, "mora de 30 días"),
		Supplier: inv.Supplier, Customer: inv.Customer, Lines: inv.Lines[:1],
		Subtotal: "50000.00", TaxTotal: "0.00", Total: "50000.00", QR: QRURL(EnvTest, strings.Repeat("c", 96))}
	n.Lines[0].Description, n.Lines[0].Qty, n.Lines[0].DiscountPct = "Intereses de mora", "1.00", "0"
	n.Lines[0].Gross, n.Lines[0].Subtotal, n.Lines[0].Tax, n.Lines[0].TaxRate = "50000.00", "50000.00", "0.00", "0"
	n.Invoice.Number, n.Invoice.CUFE, n.Invoice.IssuedAt = inv.Number, inv.CUFE, inv.IssuedAt

	out, err := BuildDebitNoteXML(n)
	require.NoError(t, err)
	s := string(out)
	assert.Contains(t, s, `<DebitNote xmlns="urn:oasis:names:specification:ubl:schema:xsd:DebitNote-2"`)
	assert.Contains(t, s, "UBL-DebitNote-2.1.xsd")
	// Sin tipo de nota, con totales solicitados (no legales) y líneas debitadas.
	for _, absent := range []string{"CreditNoteTypeCode", "LegalMonetaryTotal", "CreditNoteLine", "CreditedQuantity", "InvoiceControl"} {
		assert.NotContains(t, s, absent)
	}

	var p struct {
		Customization string `xml:"CustomizationID"`
		Profile       string `xml:"ProfileID"`
		ID            string `xml:"ID"`
		Discrepancy   struct {
			Code        int    `xml:"ResponseCode"`
			Description string `xml:"Description"`
		} `xml:"DiscrepancyResponse"`
		Reference string `xml:"BillingReference>InvoiceDocumentReference>ID"`
		Payable   string `xml:"RequestedMonetaryTotal>PayableAmount"`
		Lines     []struct {
			Qty string `xml:"DebitedQuantity"`
		} `xml:"DebitNoteLine"`
	}
	require.NoError(t, xml.Unmarshal(out, &p))
	assert.Equal(t, "30", p.Customization)
	assert.Equal(t, "DIAN 2.1: Nota Débito de Factura Electrónica de Venta", p.Profile)
	assert.Equal(t, "ND1", p.ID)
	assert.Equal(t, 1, p.Discrepancy.Code)
	assert.Contains(t, p.Discrepancy.Description, "Intereses")
	assert.Equal(t, inv.Number, p.Reference)
	assert.Equal(t, "50000.00", p.Payable)
	require.Len(t, p.Lines, 1)
	assert.Equal(t, "1.00", p.Lines[0].Qty)
}
