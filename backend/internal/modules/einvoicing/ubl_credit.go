package einvoicing

import (
	"encoding/xml"
)

// XML UBL 2.1 de las notas electrónicas que referencian una factura
// electrónica: la nota crédito (CreditNote, CustomizationID 20) y la nota
// débito (DebitNote, CustomizationID 30, anexo técnico 13.1.5.3). Como la
// factura, salen sin firmar: la firma y el SoftwareProvider los pone el
// proveedor tecnológico.

// CreditNote es la nota crédito; DebitNote, la débito. Llevan los mismos datos.
type (
	CreditNote = Note
	DebitNote  = Note
)

// Note reúne lo que necesita el XML de una nota.
type Note struct {
	Number      string
	CUDE        string
	IssuedAt    string // AAAA-MM-DD
	IssuedTime  string // HH:MM:SS-05:00
	Environment string
	Currency    string
	Notes       string
	Concept     int    // tabla 13.2.4 (crédito) o 13.2.5 (débito)
	Description string // naturaleza de la corrección
	// Invoice es la factura electrónica que corrige.
	Invoice struct {
		Number   string
		CUFE     string
		IssuedAt string
	}
	Supplier Party
	Customer Party
	Lines    []Line
	Subtotal string
	TaxTotal string
	Total    string
	QR       string
}

// noteExtensionsX son las DianExtensions de una nota: sin InvoiceControl,
// que solo aplica a la numeración autorizada de las facturas.
type noteExtensionsX struct {
	InvoiceSource struct {
		Code struct {
			AgencyID   string `xml:"listAgencyID,attr"`
			AgencyName string `xml:"listAgencyName,attr"`
			SchemeURI  string `xml:"listSchemeURI,attr"`
			Value      string `xml:",chardata"`
		} `xml:"cbc:IdentificationCode"`
	} `xml:"sts:InvoiceSource"`
	AuthorizationProvider struct {
		ID idWithScheme `xml:"sts:AuthorizationProviderID"`
	} `xml:"sts:AuthorizationProvider"`
	QRCode string `xml:"sts:QRCode"`
}

type noteLineX struct {
	ID                  int         `xml:"cbc:ID"`
	CreditedQuantity    *quantityX  `xml:"cbc:CreditedQuantity,omitempty"`
	DebitedQuantity     *quantityX  `xml:"cbc:DebitedQuantity,omitempty"`
	LineExtensionAmount amount      `xml:"cbc:LineExtensionAmount"`
	AllowanceCharge     *allowanceX `xml:"cac:AllowanceCharge,omitempty"`
	TaxTotal            *taxTotalX  `xml:"cac:TaxTotal,omitempty"`
	Item                struct {
		Description string `xml:"cbc:Description"`
		Standard    *struct {
			ID idWithScheme `xml:"cbc:ID"`
		} `xml:"cac:StandardItemIdentification,omitempty"`
	} `xml:"cac:Item"`
	Price struct {
		PriceAmount  amount    `xml:"cbc:PriceAmount"`
		BaseQuantity quantityX `xml:"cbc:BaseQuantity"`
	} `xml:"cac:Price"`
}

type monetaryX struct {
	LineExtension amount `xml:"cbc:LineExtensionAmount"`
	TaxExclusive  amount `xml:"cbc:TaxExclusiveAmount"`
	TaxInclusive  amount `xml:"cbc:TaxInclusiveAmount"`
	Payable       amount `xml:"cbc:PayableAmount"`
}

// noteX es CreditNote o DebitNote según XMLName: cambian el elemento raíz, el
// tipo de nota (solo la crédito lo lleva), el grupo de totales y el de líneas.
type noteX struct {
	XMLName    xml.Name
	Xmlns      string `xml:"xmlns,attr"`
	Cac        string `xml:"xmlns:cac,attr"`
	Cbc        string `xml:"xmlns:cbc,attr"`
	Ds         string `xml:"xmlns:ds,attr"`
	Ext        string `xml:"xmlns:ext,attr"`
	Sts        string `xml:"xmlns:sts,attr"`
	Xades      string `xml:"xmlns:xades,attr"`
	Xsi        string `xml:"xmlns:xsi,attr"`
	Schema     string `xml:"xsi:schemaLocation,attr"`
	Extensions struct {
		Items []struct {
			Content struct {
				Dian *noteExtensionsX `xml:"sts:DianExtensions,omitempty"`
				Note string           `xml:",comment"`
			} `xml:"ext:ExtensionContent"`
		} `xml:"ext:UBLExtension"`
	} `xml:"ext:UBLExtensions"`
	UBLVersionID       string       `xml:"cbc:UBLVersionID"`
	CustomizationID    string       `xml:"cbc:CustomizationID"`
	ProfileID          string       `xml:"cbc:ProfileID"`
	ProfileExecutionID string       `xml:"cbc:ProfileExecutionID"`
	ID                 string       `xml:"cbc:ID"`
	UUID               idWithScheme `xml:"cbc:UUID"`
	IssueDate          string       `xml:"cbc:IssueDate"`
	IssueTime          string       `xml:"cbc:IssueTime"`
	CreditNoteTypeCode string       `xml:"cbc:CreditNoteTypeCode,omitempty"`
	Note               string       `xml:"cbc:Note,omitempty"`
	Currency           string       `xml:"cbc:DocumentCurrencyCode"`
	LineCount          int          `xml:"cbc:LineCountNumeric"`
	Discrepancy        struct {
		ReferenceID  string `xml:"cbc:ReferenceID"`
		ResponseCode int    `xml:"cbc:ResponseCode"`
		Description  string `xml:"cbc:Description"`
	} `xml:"cac:DiscrepancyResponse"`
	BillingReference struct {
		Invoice struct {
			ID        string       `xml:"cbc:ID"`
			UUID      idWithScheme `xml:"cbc:UUID"`
			IssueDate string       `xml:"cbc:IssueDate"`
		} `xml:"cac:InvoiceDocumentReference"`
	} `xml:"cac:BillingReference"`
	Supplier    accountingPartyX `xml:"cac:AccountingSupplierParty"`
	Customer    accountingPartyX `xml:"cac:AccountingCustomerParty"`
	TaxTotals   []taxTotalX      `xml:"cac:TaxTotal"`
	Legal       *monetaryX       `xml:"cac:LegalMonetaryTotal,omitempty"`
	Requested   *monetaryX       `xml:"cac:RequestedMonetaryTotal,omitempty"`
	CreditLines []noteLineX      `xml:"cac:CreditNoteLine,omitempty"`
	DebitLines  []noteLineX      `xml:"cac:DebitNoteLine,omitempty"`
}

// BuildCreditNoteXML genera el XML UBL 2.1 sin firmar de una nota crédito que
// referencia una factura electrónica.
func BuildCreditNoteXML(n CreditNote) ([]byte, error) { return buildNoteXML(false, n) }

// BuildDebitNoteXML genera el XML UBL 2.1 sin firmar de una nota débito que
// referencia una factura electrónica (anexo técnico 6.3).
func BuildDebitNoteXML(n DebitNote) ([]byte, error) { return buildNoteXML(true, n) }

func buildNoteXML(debit bool, n Note) ([]byte, error) {
	root, ns, custom, profile, typeCode := "CreditNote", "CreditNote-2", "20", "DIAN 2.1: Nota Crédito de Factura Electrónica de Venta", "91"
	if debit {
		root, ns, custom, profile, typeCode = "DebitNote", "DebitNote-2", "30", "DIAN 2.1: Nota Débito de Factura Electrónica de Venta", ""
	}
	cur := n.Currency
	if cur == "" {
		cur = "COP"
	}
	env := ambientCode(n.Environment)
	x := noteX{
		XMLName:      xml.Name{Local: root},
		Xmlns:        "urn:oasis:names:specification:ubl:schema:xsd:" + ns,
		Cac:          "urn:oasis:names:specification:ubl:schema:xsd:CommonAggregateComponents-2",
		Cbc:          "urn:oasis:names:specification:ubl:schema:xsd:CommonBasicComponents-2",
		Ds:           "http://www.w3.org/2000/09/xmldsig#",
		Ext:          "urn:oasis:names:specification:ubl:schema:xsd:CommonExtensionComponents-2",
		Sts:          "dian:gov:co:facturaelectronica:Structures-2-1",
		Xades:        "http://uri.etsi.org/01903/v1.3.2#",
		Xsi:          "http://www.w3.org/2001/XMLSchema-instance",
		Schema:       "urn:oasis:names:specification:ubl:schema:xsd:" + ns + " http://docs.oasis-open.org/ubl/os-UBL-2.1/xsd/maindoc/UBL-" + root + "-2.1.xsd",
		UBLVersionID: "UBL 2.1", CustomizationID: custom, ProfileID: profile,
		ProfileExecutionID: env, ID: n.Number,
		UUID:      idWithScheme{SchemeID: env, SchemeName: "CUDE-SHA384", Value: n.CUDE},
		IssueDate: n.IssuedAt, IssueTime: n.IssuedTime, CreditNoteTypeCode: typeCode,
		Note: n.Notes, Currency: cur, LineCount: len(n.Lines),
		Supplier: partyOf(n.Supplier, ""), Customer: partyOf(n.Customer, ""),
	}
	x.Discrepancy.ReferenceID = n.Invoice.Number
	x.Discrepancy.ResponseCode = n.Concept
	x.Discrepancy.Description = n.Description
	x.BillingReference.Invoice.ID = n.Invoice.Number
	x.BillingReference.Invoice.UUID = idWithScheme{SchemeName: "CUFE-SHA384", Value: n.Invoice.CUFE}
	x.BillingReference.Invoice.IssueDate = n.Invoice.IssuedAt

	var dian noteExtensionsX
	src := &dian.InvoiceSource.Code
	src.AgencyID, src.AgencyName, src.SchemeURI, src.Value = "6", "United Nations Economic Commission for Europe",
		"urn:oasis:names:specification:ubl:codelist:gc:CountryIdentificationCode-2.1", "CO"
	dian.AuthorizationProvider.ID = idWithScheme{SchemeAgencyID: "195",
		SchemeAgencyName: "CO, DIAN (Dirección de Impuestos y Aduanas Nacionales)", SchemeID: "4", SchemeName: "31", Value: dianNIT}
	dian.QRCode = n.QR
	x.Extensions.Items = make([]struct {
		Content struct {
			Dian *noteExtensionsX `xml:"sts:DianExtensions,omitempty"`
			Note string           `xml:",comment"`
		} `xml:"ext:ExtensionContent"`
	}, 2)
	x.Extensions.Items[0].Content.Dian = &dian
	x.Extensions.Items[1].Content.Note = " La firma digital (ds:Signature, XAdES-EPES) la agrega el proveedor tecnológico. "

	x.TaxTotals = []taxTotalX{{TaxAmount: amount{cur, money(n.TaxTotal)}, TaxSubtotals: taxBreakdown(n.Lines, cur)}}
	totals := &monetaryX{LineExtension: amount{cur, money(n.Subtotal)}, TaxExclusive: amount{cur, money(n.Subtotal)},
		TaxInclusive: amount{cur, money(n.Total)}, Payable: amount{cur, money(n.Total)}}
	if debit {
		x.Requested = totals
	} else {
		x.Legal = totals
	}

	for i, l := range n.Lines {
		var lx noteLineX
		lx.ID = i + 1
		if debit {
			lx.DebitedQuantity = &quantityX{"94", l.Qty}
		} else {
			lx.CreditedQuantity = &quantityX{"94", l.Qty}
		}
		lx.LineExtensionAmount = amount{cur, money(l.Subtotal)}
		if d := parseDecimal(l.DiscountPct); !d.isZero() {
			gross := parseDecimal(l.Gross)
			lx.AllowanceCharge = &allowanceX{ID: "1", ChargeIndicator: false, Reason: "Descuento", Multiplier: money(l.DiscountPct),
				Amount: amount{cur, gross.sub(parseDecimal(l.Subtotal)).String()}, BaseAmount: amount{cur, gross.String()}}
		}
		lx.TaxTotal = &taxTotalX{TaxAmount: amount{cur, money(l.Tax)}, TaxSubtotals: taxBreakdown([]Line{l}, cur)}
		lx.Item.Description = l.Description
		if l.SKU != "" {
			lx.Item.Standard = &struct {
				ID idWithScheme `xml:"cbc:ID"`
			}{idWithScheme{SchemeID: "999", SchemeName: "Estándar de adopción del contribuyente", Value: l.SKU}}
		}
		lx.Price.PriceAmount = amount{cur, money(l.UnitPrice)}
		lx.Price.BaseQuantity = quantityX{"94", "1"}
		if debit {
			x.DebitLines = append(x.DebitLines, lx)
		} else {
			x.CreditLines = append(x.CreditLines, lx)
		}
	}

	out, err := xml.MarshalIndent(x, "", "  ")
	if err != nil {
		return nil, err
	}
	return append([]byte(xml.Header), out...), nil
}
