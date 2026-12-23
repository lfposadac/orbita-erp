package einvoicing

import (
	"encoding/xml"
	"fmt"
	"sort"
)

// XML UBL 2.1 de la factura electrónica de venta con las extensiones de la
// DIAN (anexo 1.9). Órbita lo genera sin firmar: la firma XAdES con el
// certificado digital y el envío los hace el proveedor tecnológico, que también
// completa SoftwareProvider y SoftwareSecurityCode con sus propios datos.

// Party son los datos de emisor o adquirente que van al XML.
type Party struct {
	Name           string
	ID             Identification
	PersonType     int    // 1 jurídica, 2 natural
	TaxLevelCodes  string // responsabilidades fiscales
	TaxScheme      string // 01 IVA, ZZ no aplica
	Address        string
	City           string
	CityCode       string
	Department     string
	DepartmentCode string
	PostalCode     string
	Phone          string
	Email          string
}

// Resolution es la autorización de numeración que va en InvoiceControl.
type Resolution struct {
	Number    string
	Prefix    string
	From, To  int64
	ValidFrom string // AAAA-MM-DD
	ValidTo   string
}

// Line es una línea de la factura. Los importes vienen de PostgreSQL como texto.
type Line struct {
	Description string
	SKU         string
	Qty         string
	UnitPrice   string
	DiscountPct string // vacío o "0" sin descuento
	Gross       string // cantidad × precio, antes del descuento
	Subtotal    string // después del descuento (LineExtensionAmount)
	TaxRate     string
	Tax         string
}

// Invoice reúne todo lo que necesita el XML.
type Invoice struct {
	Number      string
	CUFE        string
	IssuedAt    string // AAAA-MM-DD
	IssuedTime  string // HH:MM:SS-05:00
	DueDate     string
	Environment string
	Currency    string
	Notes       string
	Resolution  Resolution
	Supplier    Party
	Customer    Party
	Credit      bool // forma de pago: crédito si hay fecha de vencimiento posterior
	Lines       []Line
	Subtotal    string
	TaxTotal    string
	Total       string
	QR          string
}

type amount struct {
	Currency string `xml:"currencyID,attr"`
	Value    string `xml:",chardata"`
}

type idWithScheme struct {
	SchemeAgencyID   string `xml:"schemeAgencyID,attr,omitempty"`
	SchemeAgencyName string `xml:"schemeAgencyName,attr,omitempty"`
	SchemeID         string `xml:"schemeID,attr,omitempty"`
	SchemeName       string `xml:"schemeName,attr,omitempty"`
	Value            string `xml:",chardata"`
}

type taxSchemeX struct {
	ID   string `xml:"cbc:ID"`
	Name string `xml:"cbc:Name"`
}

type countryX struct {
	Code string `xml:"cbc:IdentificationCode"`
	Name struct {
		Lang  string `xml:"languageID,attr"`
		Value string `xml:",chardata"`
	} `xml:"cbc:Name"`
}

type addressX struct {
	ID                   string `xml:"cbc:ID,omitempty"`
	CityName             string `xml:"cbc:CityName"`
	PostalZone           string `xml:"cbc:PostalZone,omitempty"`
	CountrySubentity     string `xml:"cbc:CountrySubentity"`
	CountrySubentityCode string `xml:"cbc:CountrySubentityCode,omitempty"`
	Line                 struct {
		Value string `xml:"cbc:Line"`
	} `xml:"cac:AddressLine"`
	Country countryX `xml:"cac:Country"`
}

type partyTaxSchemeX struct {
	RegistrationName    string       `xml:"cbc:RegistrationName"`
	CompanyID           idWithScheme `xml:"cbc:CompanyID"`
	TaxLevelCode        string       `xml:"cbc:TaxLevelCode"`
	RegistrationAddress *addressX    `xml:"cac:RegistrationAddress,omitempty"`
	TaxScheme           taxSchemeX   `xml:"cac:TaxScheme"`
}

type partyX struct {
	Name struct {
		Value string `xml:"cbc:Name"`
	} `xml:"cac:PartyName"`
	PhysicalLocation *struct {
		Address addressX `xml:"cac:Address"`
	} `xml:"cac:PhysicalLocation,omitempty"`
	PartyTaxScheme   partyTaxSchemeX `xml:"cac:PartyTaxScheme"`
	PartyLegalEntity struct {
		RegistrationName string       `xml:"cbc:RegistrationName"`
		CompanyID        idWithScheme `xml:"cbc:CompanyID"`
		Scheme           *struct {
			ID string `xml:"cbc:ID"`
		} `xml:"cac:CorporateRegistrationScheme,omitempty"`
	} `xml:"cac:PartyLegalEntity"`
	Contact *struct {
		Telephone string `xml:"cbc:Telephone,omitempty"`
		Email     string `xml:"cbc:ElectronicMail,omitempty"`
	} `xml:"cac:Contact,omitempty"`
}

type accountingPartyX struct {
	AdditionalAccountID string `xml:"cbc:AdditionalAccountID"`
	Party               partyX `xml:"cac:Party"`
}

type taxSubtotalX struct {
	TaxableAmount amount `xml:"cbc:TaxableAmount"`
	TaxAmount     amount `xml:"cbc:TaxAmount"`
	Category      struct {
		Percent   string     `xml:"cbc:Percent"`
		TaxScheme taxSchemeX `xml:"cac:TaxScheme"`
	} `xml:"cac:TaxCategory"`
}

type taxTotalX struct {
	TaxAmount    amount         `xml:"cbc:TaxAmount"`
	TaxSubtotals []taxSubtotalX `xml:"cac:TaxSubtotal"`
}

type allowanceX struct {
	ID              string `xml:"cbc:ID"`
	ChargeIndicator bool   `xml:"cbc:ChargeIndicator"`
	Reason          string `xml:"cbc:AllowanceChargeReason"`
	Multiplier      string `xml:"cbc:MultiplierFactorNumeric"`
	Amount          amount `xml:"cbc:Amount"`
	BaseAmount      amount `xml:"cbc:BaseAmount"`
}

type quantityX struct {
	UnitCode string `xml:"unitCode,attr"`
	Value    string `xml:",chardata"`
}

type invoiceLineX struct {
	ID                  int         `xml:"cbc:ID"`
	InvoicedQuantity    quantityX   `xml:"cbc:InvoicedQuantity"`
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

type dianExtensionsX struct {
	InvoiceControl struct {
		Authorization string `xml:"sts:InvoiceAuthorization"`
		Period        struct {
			Start string `xml:"cbc:StartDate"`
			End   string `xml:"cbc:EndDate"`
		} `xml:"sts:AuthorizationPeriod"`
		Authorized struct {
			Prefix string `xml:"sts:Prefix,omitempty"`
			From   int64  `xml:"sts:From"`
			To     int64  `xml:"sts:To"`
		} `xml:"sts:AuthorizedInvoices"`
	} `xml:"sts:InvoiceControl"`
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

type invoiceX struct {
	XMLName    xml.Name `xml:"Invoice"`
	Xmlns      string   `xml:"xmlns,attr"`
	Cac        string   `xml:"xmlns:cac,attr"`
	Cbc        string   `xml:"xmlns:cbc,attr"`
	Ds         string   `xml:"xmlns:ds,attr"`
	Ext        string   `xml:"xmlns:ext,attr"`
	Sts        string   `xml:"xmlns:sts,attr"`
	Xades      string   `xml:"xmlns:xades,attr"`
	Xsi        string   `xml:"xmlns:xsi,attr"`
	Schema     string   `xml:"xsi:schemaLocation,attr"`
	Extensions struct {
		Items []struct {
			Content struct {
				Dian *dianExtensionsX `xml:"sts:DianExtensions,omitempty"`
				Note string           `xml:",comment"`
			} `xml:"ext:ExtensionContent"`
		} `xml:"ext:UBLExtension"`
	} `xml:"ext:UBLExtensions"`
	UBLVersionID       string           `xml:"cbc:UBLVersionID"`
	CustomizationID    string           `xml:"cbc:CustomizationID"`
	ProfileID          string           `xml:"cbc:ProfileID"`
	ProfileExecutionID string           `xml:"cbc:ProfileExecutionID"`
	ID                 string           `xml:"cbc:ID"`
	UUID               idWithScheme     `xml:"cbc:UUID"`
	IssueDate          string           `xml:"cbc:IssueDate"`
	IssueTime          string           `xml:"cbc:IssueTime"`
	DueDate            string           `xml:"cbc:DueDate,omitempty"`
	InvoiceTypeCode    string           `xml:"cbc:InvoiceTypeCode"`
	Note               string           `xml:"cbc:Note,omitempty"`
	Currency           string           `xml:"cbc:DocumentCurrencyCode"`
	LineCount          int              `xml:"cbc:LineCountNumeric"`
	Supplier           accountingPartyX `xml:"cac:AccountingSupplierParty"`
	Customer           accountingPartyX `xml:"cac:AccountingCustomerParty"`
	PaymentMeans       struct {
		ID      string `xml:"cbc:ID"`
		Code    string `xml:"cbc:PaymentMeansCode"`
		DueDate string `xml:"cbc:PaymentDueDate,omitempty"`
	} `xml:"cac:PaymentMeans"`
	TaxTotals []taxTotalX `xml:"cac:TaxTotal"`
	Monetary  struct {
		LineExtension amount `xml:"cbc:LineExtensionAmount"`
		TaxExclusive  amount `xml:"cbc:TaxExclusiveAmount"`
		TaxInclusive  amount `xml:"cbc:TaxInclusiveAmount"`
		Payable       amount `xml:"cbc:PayableAmount"`
	} `xml:"cac:LegalMonetaryTotal"`
	Lines []invoiceLineX `xml:"cac:InvoiceLine"`
}

func iva() taxSchemeX { return taxSchemeX{ID: "01", Name: "IVA"} }

func colombiaX() countryX {
	c := countryX{Code: "CO"}
	c.Name.Lang, c.Name.Value = "es", "Colombia"
	return c
}

func addressOf(p Party) *addressX {
	if p.City == "" && p.Address == "" {
		return nil
	}
	a := &addressX{ID: p.CityCode, CityName: p.City, PostalZone: p.PostalCode, CountrySubentity: p.Department,
		CountrySubentityCode: p.DepartmentCode, Country: colombiaX()}
	a.Line.Value = p.Address
	return a
}

// idOf arma el CompanyID con su tipo de documento y, si es NIT, su DV.
func idOf(id Identification) idWithScheme {
	x := idWithScheme{SchemeAgencyID: "195", SchemeAgencyName: "CO, DIAN (Dirección de Impuestos y Aduanas Nacionales)",
		SchemeName: id.Type, Value: id.Number}
	if id.Type == "31" {
		x.SchemeID = id.DV
	}
	return x
}

func partyOf(p Party, prefix string) accountingPartyX {
	var x accountingPartyX
	x.AdditionalAccountID = fmt.Sprint(p.PersonType)
	x.Party.Name.Value = p.Name
	addr := addressOf(p)
	if addr != nil {
		x.Party.PhysicalLocation = &struct {
			Address addressX `xml:"cac:Address"`
		}{*addr}
	}
	scheme := p.TaxScheme
	if scheme == "" {
		scheme = "ZZ"
	}
	levels := p.TaxLevelCodes
	if levels == "" {
		levels = "R-99-PN"
	}
	ts := taxSchemeX{ID: scheme, Name: "No aplica"}
	if scheme == "01" {
		ts = iva()
	}
	x.Party.PartyTaxScheme = partyTaxSchemeX{RegistrationName: p.Name, CompanyID: idOf(p.ID), TaxLevelCode: levels,
		RegistrationAddress: addr, TaxScheme: ts}
	x.Party.PartyLegalEntity.RegistrationName = p.Name
	x.Party.PartyLegalEntity.CompanyID = idOf(p.ID)
	if prefix != "" {
		x.Party.PartyLegalEntity.Scheme = &struct {
			ID string `xml:"cbc:ID"`
		}{prefix}
	}
	if p.Phone != "" || p.Email != "" {
		x.Party.Contact = &struct {
			Telephone string `xml:"cbc:Telephone,omitempty"`
			Email     string `xml:"cbc:ElectronicMail,omitempty"`
		}{p.Phone, p.Email}
	}
	return x
}

// taxBreakdown agrupa el IVA por tarifa, como lo pide TaxTotal.
func taxBreakdown(lines []Line, cur string) []taxSubtotalX {
	type acc struct{ base, tax decimal }
	by := map[string]*acc{}
	for _, l := range lines {
		k := money(l.TaxRate)
		if by[k] == nil {
			by[k] = &acc{}
		}
		by[k].base = by[k].base.add(parseDecimal(l.Subtotal))
		by[k].tax = by[k].tax.add(parseDecimal(l.Tax))
	}
	rates := make([]string, 0, len(by))
	for k := range by {
		rates = append(rates, k)
	}
	sort.Strings(rates)
	out := make([]taxSubtotalX, 0, len(rates))
	for _, r := range rates {
		var s taxSubtotalX
		s.TaxableAmount = amount{cur, by[r].base.String()}
		s.TaxAmount = amount{cur, by[r].tax.String()}
		s.Category.Percent = r
		s.Category.TaxScheme = iva()
		out = append(out, s)
	}
	return out
}

// BuildXML genera el XML UBL 2.1 sin firmar.
func BuildXML(inv Invoice) ([]byte, error) {
	cur := inv.Currency
	if cur == "" {
		cur = "COP"
	}
	x := invoiceX{
		Xmlns:        "urn:oasis:names:specification:ubl:schema:xsd:Invoice-2",
		Cac:          "urn:oasis:names:specification:ubl:schema:xsd:CommonAggregateComponents-2",
		Cbc:          "urn:oasis:names:specification:ubl:schema:xsd:CommonBasicComponents-2",
		Ds:           "http://www.w3.org/2000/09/xmldsig#",
		Ext:          "urn:oasis:names:specification:ubl:schema:xsd:CommonExtensionComponents-2",
		Sts:          "dian:gov:co:facturaelectronica:Structures-2-1",
		Xades:        "http://uri.etsi.org/01903/v1.3.2#",
		Xsi:          "http://www.w3.org/2001/XMLSchema-instance",
		Schema:       "urn:oasis:names:specification:ubl:schema:xsd:Invoice-2 http://docs.oasis-open.org/ubl/os-UBL-2.1/xsd/maindoc/UBL-Invoice-2.1.xsd",
		UBLVersionID: "UBL 2.1", CustomizationID: "10", ProfileID: "DIAN 2.1: Factura Electrónica de Venta",
		ProfileExecutionID: ambientCode(inv.Environment), ID: inv.Number,
		UUID:      idWithScheme{SchemeID: ambientCode(inv.Environment), SchemeName: "CUFE-SHA384", Value: inv.CUFE},
		IssueDate: inv.IssuedAt, IssueTime: inv.IssuedTime, DueDate: inv.DueDate, InvoiceTypeCode: "01",
		Note: inv.Notes, Currency: cur, LineCount: len(inv.Lines),
		Supplier: partyOf(inv.Supplier, inv.Resolution.Prefix), Customer: partyOf(inv.Customer, ""),
	}

	var dian dianExtensionsX
	dian.InvoiceControl.Authorization = inv.Resolution.Number
	dian.InvoiceControl.Period.Start, dian.InvoiceControl.Period.End = inv.Resolution.ValidFrom, inv.Resolution.ValidTo
	dian.InvoiceControl.Authorized.Prefix = inv.Resolution.Prefix
	dian.InvoiceControl.Authorized.From, dian.InvoiceControl.Authorized.To = inv.Resolution.From, inv.Resolution.To
	src := &dian.InvoiceSource.Code
	src.AgencyID, src.AgencyName, src.SchemeURI, src.Value = "6", "United Nations Economic Commission for Europe",
		"urn:oasis:names:specification:ubl:codelist:gc:CountryIdentificationCode-2.1", "CO"
	dian.AuthorizationProvider.ID = idWithScheme{SchemeAgencyID: "195",
		SchemeAgencyName: "CO, DIAN (Dirección de Impuestos y Aduanas Nacionales)", SchemeID: "4", SchemeName: "31", Value: dianNIT}
	dian.QRCode = inv.QR
	x.Extensions.Items = make([]struct {
		Content struct {
			Dian *dianExtensionsX `xml:"sts:DianExtensions,omitempty"`
			Note string           `xml:",comment"`
		} `xml:"ext:ExtensionContent"`
	}, 2)
	x.Extensions.Items[0].Content.Dian = &dian
	x.Extensions.Items[1].Content.Note = " La firma digital (ds:Signature, XAdES-EPES) la agrega el proveedor tecnológico. "

	x.PaymentMeans.ID, x.PaymentMeans.Code = "1", "10" // contado, efectivo
	if inv.Credit {
		x.PaymentMeans.ID, x.PaymentMeans.Code, x.PaymentMeans.DueDate = "2", "ZZZ", inv.DueDate
	}

	tt := taxTotalX{TaxAmount: amount{cur, money(inv.TaxTotal)}, TaxSubtotals: taxBreakdown(inv.Lines, cur)}
	x.TaxTotals = []taxTotalX{tt}

	x.Monetary.LineExtension = amount{cur, money(inv.Subtotal)}
	x.Monetary.TaxExclusive = amount{cur, money(inv.Subtotal)}
	x.Monetary.TaxInclusive = amount{cur, money(inv.Total)}
	x.Monetary.Payable = amount{cur, money(inv.Total)}

	for i, l := range inv.Lines {
		var lx invoiceLineX
		lx.ID = i + 1
		lx.InvoicedQuantity = quantityX{"94", l.Qty} // 94: unidad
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
		x.Lines = append(x.Lines, lx)
	}

	out, err := xml.MarshalIndent(x, "", "  ")
	if err != nil {
		return nil, err
	}
	return append([]byte(xml.Header), out...), nil
}
