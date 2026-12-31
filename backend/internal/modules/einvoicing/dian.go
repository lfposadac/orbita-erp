package einvoicing

import (
	"crypto/sha512"
	"encoding/hex"
	"errors"
	"fmt"
	"net/http"
	"strings"
	"time"

	"orbita/internal/platform/httpx"
)

// Reglas del anexo técnico 1.9 de la DIAN que no dependen de la base de datos.

const (
	EnvProduction = "production"
	EnvTest       = "test"

	// consumerID es el número de identificación del "consumidor final" que
	// la DIAN acepta cuando el adquirente no se identifica.
	consumerID = "222222222222"

	// dianNIT identifica a la DIAN como AuthorizationProvider en el XML.
	dianNIT = "800197268"
)

// colombia: hora legal de Colombia, UTC-5 sin horario de verano. Fija para no
// depender de la base de zonas horarias del sistema (las imágenes Alpine no la traen).
var colombia = time.FixedZone("COT", -5*60*60)

// ambientCode es TipoAmbiente: 1 producción, 2 pruebas.
func ambientCode(env string) string {
	if env == EnvProduction {
		return "1"
	}
	return "2"
}

// money formatea un importe como lo exige el CUFE: punto decimal, dos
// decimales, sin separador de miles. Los importes salen de numeric(14,2) como
// texto, así que aquí solo se normaliza ("1500000" → "1500000.00").
func money(v string) string {
	v = strings.TrimSpace(v)
	if v == "" {
		return "0.00"
	}
	whole, frac, _ := strings.Cut(v, ".")
	switch len(frac) {
	case 0:
		frac = "00"
	case 1:
		frac += "0"
	default:
		frac = frac[:2]
	}
	return whole + "." + frac
}

// CufeInput son los campos que entran al CUFE, en el orden del anexo.
type CufeInput struct {
	Number      string    // NumFac: prefijo + consecutivo
	IssuedAt    time.Time // FecFac y HorFac, en hora de Colombia
	Subtotal    string    // ValFac: valor antes de impuestos
	IVA         string    // ValImp1 (código 01)
	INC         string    // ValImp2 (código 04)
	ICA         string    // ValImp3 (código 03)
	Total       string    // ValTot: valor a pagar
	IssuerNIT   string    // NitOFE, sin dígito de verificación
	BuyerID     string    // NumAdq, sin dígito de verificación
	TechKey     string    // ClTec de la resolución (en el CUDE, el PIN del software)
	Environment string    // production | test
}

// cufeSource concatena los campos del CUFE. Separado de Cufe para poder
// probar el formato de cada campo.
func cufeSource(in CufeInput) string {
	t := in.IssuedAt.In(colombia)
	return in.Number +
		t.Format("2006-01-02") +
		t.Format("15:04:05-07:00") +
		money(in.Subtotal) +
		"01" + money(in.IVA) +
		"04" + money(in.INC) +
		"03" + money(in.ICA) +
		money(in.Total) +
		in.IssuerNIT +
		in.BuyerID +
		in.TechKey +
		ambientCode(in.Environment)
}

// Cufe es el Código Único de Factura Electrónica: SHA-384 en hexadecimal
// (96 caracteres en minúscula) de los campos de la factura.
func Cufe(in CufeInput) string {
	sum := sha512.Sum384([]byte(cufeSource(in)))
	return hex.EncodeToString(sum[:])
}

// Cude es el Código Único de Documento Electrónico de una nota crédito: la
// misma composición del CUFE con el valor y los impuestos de la nota y, en
// lugar de la clave técnica, el PIN del software (anexo técnico, 11.1.4.2).
func Cude(in CufeInput, softwarePIN string) string {
	in.TechKey = softwarePIN
	return Cufe(in)
}

// QRURL es la consulta pública del documento en la DIAN. El QR de la
// representación gráfica la contiene para que al escanearlo se llegue directo
// a la validación.
func QRURL(env, cufe string) string {
	host := "catalogo-vpfe-hab.dian.gov.co"
	if env == EnvProduction {
		host = "catalogo-vpfe.dian.gov.co"
	}
	return "https://" + host + "/document/searchqr?documentkey=" + cufe
}

var errInvalidNIT = errors.New("NIT inválido")

var nitWeights = [...]int{3, 7, 13, 17, 19, 23, 29, 37, 41, 43, 47, 53, 59, 67, 71}

// CheckDigit calcula el dígito de verificación de un NIT (módulo 11 con los
// pesos de la DIAN). Devuelve error si el NIT no son solo dígitos o es más largo
// que los pesos definidos.
func CheckDigit(nit string) (string, error) {
	if nit == "" || len(nit) > len(nitWeights) {
		return "", errInvalidNIT
	}
	sum := 0
	for i := 0; i < len(nit); i++ {
		c := nit[len(nit)-1-i]
		if c < '0' || c > '9' {
			return "", errInvalidNIT
		}
		sum += int(c-'0') * nitWeights[i]
	}
	r := sum % 11
	if r > 1 {
		r = 11 - r
	}
	return fmt.Sprint(r), nil
}

// Identification es cómo se identifica el adquirente en el XML.
type Identification struct {
	Number string // sin dígito de verificación
	DV     string // solo para NIT
	Type   string // tabla 13.2.1 del anexo: 31 NIT, 13 cédula de ciudadanía
}

// ParseTaxID interpreta el documento de un contacto. "900123456-7" es un NIT
// con su dígito, que se verifica; un número sin guion es NIT si el contacto es
// una empresa y cédula si es una persona. Vacío es consumidor final.
func ParseTaxID(raw string, company bool) (Identification, error) {
	s := strings.NewReplacer(".", "", " ", "", ",", "").Replace(strings.TrimSpace(raw))
	if s == "" {
		return Identification{Number: consumerID, Type: "13"}, nil
	}
	num, dv, hasDV := strings.Cut(s, "-")
	for _, c := range num {
		if c < '0' || c > '9' {
			return Identification{}, httpx.Errf(http.StatusBadRequest, "el documento del cliente debe tener solo números (y el dígito de verificación después del guion)")
		}
	}
	if hasDV || company {
		want, err := CheckDigit(num)
		if err != nil {
			return Identification{}, httpx.Errf(http.StatusBadRequest, "el NIT del cliente no es válido")
		}
		if hasDV && dv != want {
			return Identification{}, httpx.Errf(http.StatusBadRequest, "el dígito de verificación del NIT del cliente no corresponde")
		}
		return Identification{Number: num, DV: want, Type: "31"}, nil
	}
	if len(num) < 3 || len(num) > 15 {
		return Identification{}, httpx.Errf(http.StatusBadRequest, "el documento del cliente no es válido")
	}
	return Identification{Number: num, Type: "13"}, nil
}
