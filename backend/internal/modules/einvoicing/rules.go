package einvoicing

import (
	"net/http"
	"regexp"
	"strings"
	"time"
	"unicode/utf8"

	"orbita/internal/platform/httpx"
)

// Reglas de negocio sin base de datos (probadas en rules_test.go).

var (
	nitRe         = regexp.MustCompile(`^[0-9]{5,15}$`)
	prefixRe      = regexp.MustCompile(`^[A-Z0-9]{0,4}$`)
	techKeyRe     = regexp.MustCompile(`^[A-Za-z0-9]{8,128}$`)
	cityCodeRe    = regexp.MustCompile(`^[0-9]{5}$`)
	deptCodeRe    = regexp.MustCompile(`^[0-9]{2}$`)
	taxLevelRe    = regexp.MustCompile(`^[A-Z]-[0-9]{2}(-PN)?(;[A-Z]-[0-9]{2}(-PN)?){0,9}$`) // O-13, O-15, R-99-PN…
	resolutionRe  = regexp.MustCompile(`^[0-9]{6,20}$`)
	softwarePINRe = regexp.MustCompile(`^[A-Za-z0-9]{4,32}$`)
)

// maxRange: una resolución de la DIAN nunca autoriza más que esto; un rango
// mayor es casi seguro un error de digitación.
const maxRange = 100_000_000

type profileReq struct {
	NIT            string `json:"nit"`
	DV             string `json:"dv"`
	LegalName      string `json:"legal_name"`
	PersonType     int    `json:"person_type"`
	TaxLevelCodes  string `json:"tax_level_codes"`
	TaxScheme      string `json:"tax_scheme"`
	Address        string `json:"address"`
	City           string `json:"city"`
	CityCode       string `json:"city_code"`
	Department     string `json:"department"`
	DepartmentCode string `json:"department_code"`
	PostalCode     string `json:"postal_code"`
	Phone          string `json:"phone"`
	Email          string `json:"email"`
	Environment    string `json:"environment"`
	// CreditNotePrefix numera las notas crédito electrónicas (NC1, NC2…).
	CreditNotePrefix string `json:"credit_note_prefix"`
	// DebitNotePrefix numera las notas débito electrónicas (ND1, ND2…).
	DebitNotePrefix string `json:"debit_note_prefix"`
	// SoftwarePIN es el PIN del software ante la DIAN, para el CUDE de las
	// notas. Solo se recibe: vacío conserva el guardado y nunca se devuelve.
	SoftwarePIN string `json:"software_pin,omitempty"`
}

// normalizeProfile limpia y valida los datos fiscales del emisor.
func normalizeProfile(p *profileReq) error {
	p.NIT = strings.NewReplacer(".", "", " ", "").Replace(strings.TrimSpace(p.NIT))
	p.DV = strings.TrimSpace(p.DV)
	p.LegalName = httpx.Trim(p.LegalName, 200)
	p.TaxLevelCodes = strings.ToUpper(strings.ReplaceAll(strings.TrimSpace(p.TaxLevelCodes), " ", ""))
	p.Address = httpx.Trim(p.Address, 200)
	p.City = httpx.Trim(p.City, 80)
	p.Department = httpx.Trim(p.Department, 80)
	p.PostalCode = httpx.Trim(p.PostalCode, 10)
	p.Phone = httpx.Trim(p.Phone, 40)
	p.Email = strings.TrimSpace(p.Email)
	p.CreditNotePrefix = strings.ToUpper(strings.TrimSpace(p.CreditNotePrefix))
	p.DebitNotePrefix = strings.ToUpper(strings.TrimSpace(p.DebitNotePrefix))
	p.SoftwarePIN = strings.TrimSpace(p.SoftwarePIN)
	if p.CreditNotePrefix == "" {
		p.CreditNotePrefix = "NC"
	}
	if p.DebitNotePrefix == "" {
		p.DebitNotePrefix = "ND"
	}
	if p.TaxLevelCodes == "" {
		p.TaxLevelCodes = "R-99-PN"
	}
	if p.TaxScheme == "" {
		p.TaxScheme = "01"
	}
	if p.Environment == "" {
		p.Environment = EnvTest
	}
	switch {
	case !nitRe.MatchString(p.NIT):
		return httpx.Errf(http.StatusBadRequest, "el NIT debe tener entre 5 y 15 dígitos, sin el dígito de verificación")
	case p.DV != mustCheckDigit(p.NIT):
		return httpx.Errf(http.StatusBadRequest, "el dígito de verificación no corresponde al NIT")
	case p.LegalName == "" || p.Address == "" || p.City == "" || p.Department == "":
		return httpx.Errf(http.StatusBadRequest, "razón social, dirección, municipio y departamento son obligatorios")
	case p.PersonType != 1 && p.PersonType != 2:
		return httpx.Errf(http.StatusBadRequest, "el tipo de persona debe ser jurídica (1) o natural (2)")
	case !taxLevelRe.MatchString(p.TaxLevelCodes):
		return httpx.Errf(http.StatusBadRequest, "las responsabilidades fiscales van como en el RUT, separadas por punto y coma (p. ej. O-13;O-15)")
	case p.TaxScheme != "01" && p.TaxScheme != "ZZ":
		return httpx.Errf(http.StatusBadRequest, "el tributo debe ser 01 (IVA) o ZZ (no aplica)")
	case !cityCodeRe.MatchString(p.CityCode) || !deptCodeRe.MatchString(p.DepartmentCode) || !strings.HasPrefix(p.CityCode, p.DepartmentCode):
		return httpx.Errf(http.StatusBadRequest, "los códigos DANE no son válidos: el municipio tiene 5 dígitos y empieza por los 2 del departamento")
	case !httpx.ValidEmail(p.Email):
		return httpx.Errf(http.StatusBadRequest, "correo inválido")
	case p.Environment != EnvTest && p.Environment != EnvProduction:
		return httpx.Errf(http.StatusBadRequest, "el ambiente debe ser test o production")
	case !prefixRe.MatchString(p.CreditNotePrefix):
		return httpx.Errf(http.StatusBadRequest, "el prefijo de las notas crédito tiene máximo 4 letras o números")
	case !prefixRe.MatchString(p.DebitNotePrefix):
		return httpx.Errf(http.StatusBadRequest, "el prefijo de las notas débito tiene máximo 4 letras o números")
	case p.SoftwarePIN != "" && !softwarePINRe.MatchString(p.SoftwarePIN):
		return httpx.Errf(http.StatusBadRequest, "el PIN del software no es válido")
	}
	return nil
}

func mustCheckDigit(nit string) string {
	dv, err := CheckDigit(nit)
	if err != nil {
		return ""
	}
	return dv
}

type resolutionReq struct {
	ResolutionNumber string `json:"resolution_number"`
	Prefix           string `json:"prefix"`
	FromNumber       int64  `json:"from_number"`
	ToNumber         int64  `json:"to_number"`
	NextNumber       *int64 `json:"next_number"`
	ValidFrom        string `json:"valid_from"`
	ValidTo          string `json:"valid_to"`
	TechnicalKey     string `json:"technical_key"`
	Active           *bool  `json:"active"`
}

// normalizeResolution valida una resolución de numeración. next_number permite
// seguir una numeración que se venía usando en otro sistema.
func normalizeResolution(r *resolutionReq) error {
	r.ResolutionNumber = strings.TrimSpace(r.ResolutionNumber)
	r.Prefix = strings.ToUpper(strings.TrimSpace(r.Prefix))
	r.TechnicalKey = strings.TrimSpace(r.TechnicalKey)
	if r.NextNumber == nil {
		r.NextNumber = &r.FromNumber
	}
	from, errFrom := time.Parse(time.DateOnly, r.ValidFrom)
	to, errTo := time.Parse(time.DateOnly, r.ValidTo)
	switch {
	case !resolutionRe.MatchString(r.ResolutionNumber):
		return httpx.Errf(http.StatusBadRequest, "el número de resolución debe tener entre 6 y 20 dígitos")
	case !prefixRe.MatchString(r.Prefix):
		return httpx.Errf(http.StatusBadRequest, "el prefijo tiene máximo 4 letras o números")
	case r.FromNumber < 1 || r.ToNumber < r.FromNumber || r.ToNumber-r.FromNumber > maxRange:
		return httpx.Errf(http.StatusBadRequest, "el rango autorizado no es válido")
	case *r.NextNumber < r.FromNumber || *r.NextNumber > r.ToNumber:
		return httpx.Errf(http.StatusBadRequest, "el siguiente número debe estar dentro del rango autorizado")
	case errFrom != nil || errTo != nil || to.Before(from):
		return httpx.Errf(http.StatusBadRequest, "las fechas de vigencia no son válidas")
	case !techKeyRe.MatchString(r.TechnicalKey):
		return httpx.Errf(http.StatusBadRequest, "la clave técnica no es válida")
	}
	return nil
}

// ResolutionState resume qué tan cerca está una resolución de agotarse o vencerse.
type ResolutionState struct {
	Remaining    int64 `json:"remaining"`
	Exhausted    bool  `json:"exhausted"`
	Expired      bool  `json:"expired"`
	NotYetValid  bool  `json:"not_yet_valid"`
	RunningLow   bool  `json:"running_low"`   // quedan menos del 10 % o menos de 100 números
	ExpiringSoon bool  `json:"expiring_soon"` // vence en 30 días o menos
}

func resolutionState(today time.Time, from, to, next int64, validFrom, validTo time.Time) ResolutionState {
	s := ResolutionState{Remaining: max(to-next+1, 0)}
	s.Exhausted = s.Remaining == 0
	day := today.Truncate(24 * time.Hour)
	s.Expired = day.After(validTo)
	s.NotYetValid = day.Before(validFrom)
	total := to - from + 1
	s.RunningLow = !s.Exhausted && (s.Remaining < 100 || s.Remaining*10 < total)
	s.ExpiringSoon = !s.Expired && !validTo.After(day.AddDate(0, 0, 30))
	return s
}

// checkUsable dice por qué no se puede numerar con una resolución.
func checkUsable(s ResolutionState) error {
	switch {
	case s.Exhausted:
		return httpx.Errf(http.StatusConflict, "la resolución de numeración se agotó; registra una nueva")
	case s.Expired:
		return httpx.Errf(http.StatusConflict, "la resolución de numeración está vencida; registra una nueva")
	case s.NotYetValid:
		return httpx.Errf(http.StatusConflict, "la resolución de numeración todavía no está vigente")
	}
	return nil
}

// checkEmittable: solo una factura vigente o una nota crédito o débito se
// vuelven documento electrónico.
func checkEmittable(kind, status string) error {
	if kind == "credit_note" {
		if status != "issued" {
			return httpx.Errf(http.StatusConflict, "la nota crédito está anulada")
		}
		return nil
	}
	if kind == "debit_note" {
		if status == "void" {
			return httpx.Errf(http.StatusConflict, "la nota débito está anulada")
		}
		return nil
	}
	if kind != "invoice" {
		return httpx.Errf(http.StatusConflict, "solo las facturas y las notas crédito y débito se emiten como documento electrónico")
	}
	if status == "credited" {
		return httpx.Errf(http.StatusConflict, "la factura quedó acreditada por completo con notas crédito")
	}
	if status != "issued" && status != "partial" && status != "paid" {
		return httpx.Errf(http.StatusConflict, "la factura está anulada")
	}
	return nil
}

// Conceptos de corrección de una nota crédito (anexo técnico, tabla 13.2.4).
var creditConcepts = map[int]string{
	1: "Devolución parcial de los bienes y/o no aceptación parcial del servicio",
	2: "Anulación de factura electrónica",
	3: "Rebaja o descuento parcial o total",
	4: "Ajuste de precio",
	5: "Otros",
}

// creditConcept elige el concepto de corrección: el pedido, o si no viene, 2
// (anulación) cuando la nota acredita la factura completa y 1 (devolución
// parcial) en otro caso. Los importes llegan de la base como texto.
func creditConcept(requested *int, noteTotal, invoiceTotal string) (int, error) {
	if requested != nil {
		if _, ok := creditConcepts[*requested]; !ok {
			return 0, httpx.Errf(http.StatusBadRequest, "el concepto de corrección debe ser 1, 2, 3, 4 o 5")
		}
		return *requested, nil
	}
	if parseDecimal(noteTotal) == parseDecimal(invoiceTotal) {
		return 2, nil
	}
	return 1, nil
}

// creditDescription es la descripción de la corrección: el concepto y el
// motivo que se escribió en la nota. La DIAN pide entre 20 y 5000 caracteres.
func creditDescription(concept int, reason string) string {
	d := creditConcepts[concept]
	if reason = strings.TrimSpace(reason); reason != "" {
		d += ". Motivo: " + reason
	}
	if utf8.RuneCountInString(d) < 20 {
		d = "Corrección de la factura electrónica: " + d
	}
	return httpx.Trim(d, 5000)
}

// Conceptos de corrección de una nota débito (anexo técnico, tabla 13.2.5).
var debitConcepts = map[int]string{
	1: "Intereses",
	2: "Gastos por cobrar",
	3: "Cambio del valor",
	4: "Otros",
}

// debitConcept: el pedido o, si no viene, 4 (otros); el motivo de la nota
// queda en la descripción.
func debitConcept(requested *int) (int, error) {
	if requested == nil {
		return 4, nil
	}
	if _, ok := debitConcepts[*requested]; !ok {
		return 0, httpx.Errf(http.StatusBadRequest, "el concepto de una nota débito debe ser 1, 2, 3 o 4")
	}
	return *requested, nil
}

// debitDescription es la descripción de la nota débito: el concepto y el
// motivo. Entre 20 y 5000 caracteres, como la de la nota crédito.
func debitDescription(concept int, reason string) string {
	d := debitConcepts[concept]
	if reason = strings.TrimSpace(reason); reason != "" {
		d += ". Motivo: " + reason
	}
	if utf8.RuneCountInString(d) < 20 {
		d = "Cobro adicional sobre la factura electrónica: " + d
	}
	return httpx.Trim(d, 5000)
}
