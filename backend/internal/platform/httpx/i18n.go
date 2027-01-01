package httpx

import (
	"context"
	"net/http"
	"regexp"
	"strconv"
	"strings"
)

// Idiomas soportados por la API. Los mensajes se escriben en español en el
// código (es el idioma de referencia) y se traducen al responder cuando el
// cliente pide inglés con Accept-Language. Los datos del negocio (nombres de
// productos, clientes…) no se traducen: son del usuario.
const (
	LangES = "es"
	LangEN = "en"
)

type langKey struct{}

// Language elige el idioma de la respuesta a partir de Accept-Language,
// lo deja en el contexto y lo anuncia con Content-Language. Error() lo usa
// para traducir el mensaje sin que cada handler tenga que pasarlo.
func Language(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		lang := PickLanguage(r.Header.Get("Accept-Language"))
		w.Header().Set("Content-Language", lang)
		w.Header().Add("Vary", "Accept-Language")
		next.ServeHTTP(w, r.WithContext(context.WithValue(r.Context(), langKey{}, lang)))
	})
}

// Lang devuelve el idioma negociado para la petición (español por defecto).
func Lang(r *http.Request) string {
	if l, ok := r.Context().Value(langKey{}).(string); ok {
		return l
	}
	return LangES
}

// PickLanguage aplica la negociación de RFC 9110 de forma simplificada:
// gana el idioma soportado con mayor peso q; sin coincidencia, español.
func PickLanguage(header string) string {
	best, bestQ := LangES, -1.0
	for _, part := range strings.Split(header, ",") {
		fields := strings.Split(strings.TrimSpace(part), ";")
		tag := strings.ToLower(strings.TrimSpace(fields[0]))
		if len(tag) < 2 {
			continue
		}
		q := 1.0
		for _, f := range fields[1:] {
			if v, ok := strings.CutPrefix(strings.TrimSpace(f), "q="); ok {
				if p, err := strconv.ParseFloat(v, 64); err == nil {
					q = p
				}
			}
		}
		base := tag[:2]
		if (base == LangES || base == LangEN) && q > bestQ {
			best, bestQ = base, q
		}
	}
	return best
}

// Catálogo de mensajes de error, no secretos: gosec lo marca por palabras como
// "contraseña" o "credenciales".
var enMessages = map[string]string{
	// facturación electrónica
	"no se pudo leer la clave técnica de la resolución; regístrala de nuevo":                           "the resolution's technical key could not be read; register it again",
	"el documento del cliente debe tener solo números (y el dígito de verificación después del guion)": "the customer's ID must contain digits only (with the check digit after the hyphen)",
	"el NIT del cliente no es válido":                                                                    "the customer's NIT is not valid",
	"el dígito de verificación del NIT del cliente no corresponde":                                       "the check digit of the customer's NIT does not match",
	"el documento del cliente no es válido":                                                              "the customer's ID is not valid",
	"indica si la resolución queda activa":                                                               "say whether the resolution is active",
	"completa los datos fiscales de la empresa antes de emitir documentos electrónicos":                  "complete the company's tax details before issuing electronic documents",
	"registra una resolución de numeración de la DIAN antes de emitir facturas electrónicas":             "register a DIAN numbering resolution before issuing electronic invoices",
	"no hay proveedor tecnológico configurado; el XML queda listo para enviarlo":                         "no e-invoicing provider is configured; the XML is ready to be sent",
	"la factura electrónica ya se transmitió":                                                            "the electronic invoice was already transmitted",
	"el NIT debe tener entre 5 y 15 dígitos, sin el dígito de verificación":                              "the NIT must have 5 to 15 digits, without the check digit",
	"el dígito de verificación no corresponde al NIT":                                                    "the check digit does not match the NIT",
	"razón social, dirección, municipio y departamento son obligatorios":                                 "legal name, address, municipality and department are required",
	"el tipo de persona debe ser jurídica (1) o natural (2)":                                             "the taxpayer type must be legal entity (1) or individual (2)",
	"las responsabilidades fiscales van como en el RUT, separadas por punto y coma (p. ej. O-13;O-15)":   "tax responsibilities go as in the RUT, separated by semicolons (e.g. O-13;O-15)",
	"el tributo debe ser 01 (IVA) o ZZ (no aplica)":                                                      "the tax scheme must be 01 (VAT) or ZZ (not applicable)",
	"los códigos DANE no son válidos: el municipio tiene 5 dígitos y empieza por los 2 del departamento": "the DANE codes are not valid: the municipality has 5 digits and starts with the department's 2",
	"el ambiente debe ser test o production":                                                             "the environment must be test or production",
	"el número de resolución debe tener entre 6 y 20 dígitos":                                            "the resolution number must have 6 to 20 digits",
	"el prefijo tiene máximo 4 letras o números":                                                         "the prefix has at most 4 letters or digits",
	"el rango autorizado no es válido":                                                                   "the authorized range is not valid",
	"el siguiente número debe estar dentro del rango autorizado":                                         "the next number must be within the authorized range",
	"las fechas de vigencia no son válidas":                                                              "the validity dates are not valid",
	"la clave técnica no es válida":                                                                      "the technical key is not valid",
	"la resolución de numeración se agotó; registra una nueva":                                           "the numbering resolution is used up; register a new one",
	"la resolución de numeración está vencida; registra una nueva":                                       "the numbering resolution has expired; register a new one",
	"la resolución de numeración todavía no está vigente":                                                "the numbering resolution is not in force yet",
	"solo las facturas y las notas crédito y débito se emiten como documento electrónico":                "only invoices, credit notes and debit notes are issued as electronic documents",
	"la nota débito está anulada":                                                                        "the debit note is void",
	"el prefijo de las notas débito tiene máximo 4 letras o números":                                     "the debit note prefix has at most 4 letters or digits",
	"el concepto de una nota débito debe ser 1, 2, 3 o 4":                                                "the concept of a debit note must be 1, 2, 3 or 4",
	"la nota crédito está anulada":                                                                       "the credit note is void",
	"la factura de esta nota no es factura electrónica: emite primero la factura electrónica":            "this note's invoice is not an electronic invoice: issue the electronic invoice first",
	"la factura electrónica se emitió en otro ambiente (pruebas o producción) que el actual":             "the electronic invoice was issued in a different environment (test or production) than the current one",
	"registra el PIN del software en los datos fiscales antes de emitir notas electrónicas":              "register the software PIN in the tax details before issuing electronic notes",
	"no se pudo leer el PIN del software; regístralo de nuevo":                                           "the software PIN could not be read; register it again",
	"el prefijo de las notas crédito tiene máximo 4 letras o números":                                    "the credit note prefix has at most 4 letters or digits",
	"el PIN del software no es válido":                                                                   "the software PIN is not valid",
	"el concepto de corrección debe ser 1, 2, 3, 4 o 5":                                                  "the correction concept must be 1, 2, 3, 4 or 5",
	"la factura está anulada":                                                                            "the invoice is void",
	"la factura ya se emitió como factura electrónica: no se anula, se corrige con una nota crédito":     "the invoice was already issued as an electronic invoice: it is not voided, it is corrected with a credit note",
	// #nosec G101 -- textos de interfaz, sin credenciales
	"JSON inválido":                    "invalid JSON",
	"IVA inválido":                     "invalid VAT rate",
	"SKU y nombre son obligatorios":    "SKU and name are required",
	"el cliente es obligatorio":        "the customer is required",
	"el nombre es obligatorio":         "the name is required",
	"el título es obligatorio":         "the title is required",
	"la etapa es obligatoria":          "the stage is required",
	"email inválido":                   "invalid email",
	"valor inválido":                   "invalid value",
	"rol inválido":                     "invalid role",
	"método de pago inválido":          "invalid payment method",
	"datos inválidos":                  "invalid data",
	"datos de configuración inválidos": "invalid settings",
	"no encontrado":                    "not found",
	"hiciste muchas preguntas seguidas; espera unos minutos":                                  "you've asked a lot of questions in a row; please wait a few minutes",
	"el asistente está atendiendo muchas preguntas; intenta de nuevo en un momento":           "the assistant is busy right now; please try again in a moment",
	"esa contraseña es muy común o fácil de adivinar; elige otra":                             "that password is too common or easy to guess; choose another one",
	"la contraseña no puede contener tu nombre, tu correo ni el nombre de la empresa":         "the password can't contain your name, your email or your company's name",
	"la verificación venció; vuelve a iniciar sesión":                                         "the verification expired; please sign in again",
	"demasiados códigos incorrectos; espera 15 minutos":                                       "too many incorrect codes; please wait 15 minutes",
	"código de verificación incorrecto":                                                       "incorrect verification code",
	"la verificación en dos pasos ya está activa":                                             "two-step verification is already on",
	"primero genera el código QR":                                                             "generate the QR code first",
	"tu empresa exige la verificación en dos pasos para tu rol":                               "your company requires two-step verification for your role",
	"la contraseña nueva debe ser distinta de la actual":                                      "the new password must be different from the current one",
	"la contraseña actual no es correcta":                                                     "the current password is incorrect",
	"tu empresa exige la verificación en dos pasos; actívala en Ajustes > Seguridad":          "your company requires two-step verification; turn it on in Settings > Security",
	"para crear la cuenta debes aceptar los términos y autorizar el tratamiento de tus datos": "to create the account you must accept the terms and authorize the processing of your data",
	"solo el dueño de la empresa puede hacer esto":                                            "only the company owner can do this",
	"la empresa de la demo pública no se puede eliminar":                                      "the public demo company can't be deleted",
	"escribe el nombre exacto de la empresa para confirmar":                                   "type the exact company name to confirm",
	"escribe una pregunta":                         "type a question",
	"el asunto es obligatorio":                     "the subject is required",
	"la cantidad debe ser distinta de cero":        "the quantity can't be zero",
	"error interno":                                "internal error",
	"no autenticado":                               "not authenticated",
	"sesión inválida o expirada":                   "invalid or expired session",
	"usuario inactivo":                             "inactive user",
	"credenciales inválidas":                       "invalid credentials",
	"tu rol es de solo lectura":                    "your role is read-only",
	"solo owner o admin":                           "only the owner or an admin can do this",
	"base de datos no disponible":                  "database unavailable",
	"tipo debe ser company o person":               "type must be company or person",
	"este producto no controla inventario":         "this product does not track inventory",
	"el documento debe tener entre 1 y 200 líneas": "a document must have between 1 and 200 lines",
	"la orden debe tener entre 1 y 200 líneas":     "a purchase order must have between 1 and 200 lines",
	"elige el proveedor":                           "choose the supplier",
	"elige un producto":                            "choose a product",
	"cambio de estado no permitido":                "status change not allowed",
	"la orden ya tiene mercancía recibida; corrige el inventario con un ajuste":    "goods were already received on this order; correct the inventory with an adjustment",
	"no hay nada pendiente por recibir":                                            "there is nothing left to receive",
	"línea de la orden inválida o repetida":                                        "invalid or repeated order line",
	"indica al menos una cantidad recibida":                                        "enter at least one received quantity",
	"la contraseña debe tener entre 10 y 72 caracteres":                            "the password must be between 10 and 72 characters",
	"precios y cantidades no pueden ser negativos":                                 "prices and quantities cannot be negative",
	"fecha de cierre inválida (AAAA-MM-DD)":                                        "invalid close date (YYYY-MM-DD)",
	"la factura tiene pagos registrados; no se puede anular":                       "this invoice has payments recorded, so it can't be voided",
	"solo se editan cotizaciones en borrador o enviadas":                           "only draft or sent quotes can be edited",
	"solo se registran pagos en facturas y notas débito pendientes":                "payments can only be recorded on open invoices and debit notes",
	"ya existe un registro con esos datos":                                         "a record with these details already exists",
	"el registro está en uso o referencia algo inexistente":                        "this record is in use or refers to something that no longer exists",
	"demasiados intentos, espera unos minutos":                                     "too many attempts; please wait a few minutes",
	"demasiados intentos fallidos para esta cuenta; espera 15 minutos":             "too many failed attempts for this account; wait 15 minutes",
	"el registro público está deshabilitado":                                       "public sign-up is disabled",
	"empresa, nombre y un email válido son obligatorios":                           "company, name and a valid email are required",
	"nombre, email y rol (admin, sales o viewer) son obligatorios":                 "name, email and role (admin, sales or viewer) are required",
	"no puedes modificar al dueño ni tu propio usuario":                            "you can't change the owner or your own account",
	"solo se crean cotizaciones o pedidos; las facturas salen de un pedido":        "you can only create quotes or orders; invoices are generated from an order",
	"el monto debe ser mayor que cero":                                             "the amount must be greater than zero",
	"un contacto no puede ser su propia empresa":                                   "a contact cannot be its own company",
	"el último mensaje debe ser del usuario":                                       "the last message must come from the user",
	"el proveedor de IA no devolvió respuesta":                                     "the AI provider returned an empty response",
	"el asistente no llegó a una respuesta; intenta con una pregunta más concreta": "the assistant couldn't find an answer; try a more specific question",
	"el asistente tardó demasiado; intenta con una pregunta más concreta":          "the assistant took too long; try a more specific question",
	"el proveedor de IA no respondió; intenta de nuevo en un momento":              "the AI provider didn't respond; try again in a moment",
	"el asistente no está configurado (define AI_BASE_URL y AI_MODEL)":             "the assistant is not configured (set AI_BASE_URL and AI_MODEL)",
	"solo las facturas reciben notas crédito":                                      "only invoices can receive credit notes",
	"solo las facturas reciben notas débito":                                       "only invoices can receive debit notes",
	"escribe el motivo de la nota débito (entre 5 y 500 caracteres)":               "write the reason for the debit note (5 to 500 characters)",
	"escribe el motivo de la nota crédito (entre 5 y 500 caracteres)":              "write the reason for the credit note (5 to 500 characters)",
	"no es una línea de esta factura":                                              "it is not a line of this invoice",
	"está repetida":                                                                "it is repeated",
	"la factura quedó acreditada por completo con notas crédito":                   "the invoice was fully credited with credit notes",
}

// Etiquetas de campo que los handlers interpolan en mensajes genéricos.
var enLabels = map[string]string{
	"cliente":              "customer",
	"contacto":             "contact",
	"empresa":              "company",
	"etapa":                "stage",
	"negocio":              "deal",
	"responsable":          "owner",
	"producto":             "product",
	"fecha de emisión":     "issue date",
	"fecha de vencimiento": "due date",
	"fecha de entrega":     "delivery date",
	"proveedor":            "supplier",
	"costo":                "cost",
	"IVA":                  "VAT",
}

func label(s string) string {
	if v, ok := enLabels[s]; ok {
		return v
	}
	return s
}

type rule struct {
	re *regexp.Regexp
	fn func(m []string) string
}

var enRules = []rule{
	{regexp.MustCompile(`^falta la descripción$`), func([]string) string { return "missing description" }},
	{regexp.MustCompile(`^descuento inválido$`), func([]string) string { return "invalid discount" }},
	{regexp.MustCompile(`^precio inválido$`), func([]string) string { return "invalid price" }},
	{regexp.MustCompile(`^producto inválido$`), func([]string) string { return "invalid product" }},
	{regexp.MustCompile(`^el producto no existe$`), func([]string) string { return "the product does not exist" }},
	{regexp.MustCompile(`^la cantidad debe ser mayor que cero$`), func([]string) string { return "quantity must be greater than zero" }},
	{regexp.MustCompile(`^el producto (.+) está inactivo$`), func(m []string) string { return "product " + m[1] + " is inactive" }},
	{regexp.MustCompile(`^el pago supera el saldo pendiente \((.+)\)$`), func(m []string) string { return "the payment exceeds the outstanding balance (" + m[1] + ")" }},
	{regexp.MustCompile(`^el stock quedaría negativo \(disponible (.+)\)$`), func(m []string) string { return "stock would go below zero (available " + m[1] + ")" }},
	{regexp.MustCompile(`^stock insuficiente: (.+)$`), func(m []string) string {
		s := strings.ReplaceAll(m[1], "disponible ", "available ")
		return "insufficient stock: " + strings.ReplaceAll(s, "requerido ", "required ")
	}},
	{regexp.MustCompile(`^el documento (\S+) \((\S+)\) no se puede anular$`), func(m []string) string { return "document " + m[1] + " (" + m[2] + ") cannot be voided" }},
	{regexp.MustCompile(`^el documento (\S+) \((\S+)\) no se puede convertir$`), func(m []string) string { return "document " + m[1] + " (" + m[2] + ") cannot be converted" }},
	{regexp.MustCompile(`^solo se edita una orden en borrador \((\S+)\)$`), func(m []string) string { return "only a draft purchase order can be edited (" + m[1] + ")" }},
	{regexp.MustCompile(`^la orden (\S+) ya se recibió completa$`), func(m []string) string { return "purchase order " + m[1] + " was already fully received" }},
	{regexp.MustCompile(`^la orden (\S+) (?:ya )?está anulada$`), func(m []string) string { return "purchase order " + m[1] + " is cancelled" }},
	{regexp.MustCompile(`^la cantidad recibida debe estar entre 0 y lo pendiente \((.+)\)$`), func(m []string) string {
		return "the received quantity must be between 0 and what is pending (" + m[1] + ")"
	}},
	{regexp.MustCompile(`^la factura (\S+) \((\S+)\) no admite notas crédito$`), func(m []string) string { return "invoice " + m[1] + " (" + m[2] + ") cannot receive credit notes" }},
	{regexp.MustCompile(`^la factura (\S+) \((\S+)\) no admite notas débito$`), func(m []string) string { return "invoice " + m[1] + " (" + m[2] + ") cannot receive debit notes" }},
	{regexp.MustCompile(`^solo quedan (.+) por acreditar$`), func(m []string) string { return "only " + m[1] + " left to credit" }},
	{regexp.MustCompile(`^no se puede pasar de (\S+) a (\S+)$`), func(m []string) string { return "cannot change from " + m[1] + " to " + m[2] }},
	{regexp.MustCompile(`^proveedor de IA no disponible: .+$`), func([]string) string { return "AI provider unavailable" }},
	{regexp.MustCompile(`^respuesta inválida del proveedor \(HTTP (\d+)\)$`), func(m []string) string { return "invalid response from the AI provider (HTTP " + m[1] + ")" }},
	{regexp.MustCompile(`^el proveedor de IA respondió con error: (.+)$`), func(m []string) string { return "the AI provider returned an error: " + m[1] }},
	{regexp.MustCompile(`^(.+) inválida \(AAAA-MM-DD\)$`), func(m []string) string { return "invalid " + label(m[1]) + " (YYYY-MM-DD)" }},
	{regexp.MustCompile(`^(.+) inválid[oa]$`), func(m []string) string { return "invalid " + label(m[1]) }},
	{regexp.MustCompile(`^(.+) no existe$`), func(m []string) string { return label(m[1]) + " does not exist" }},
}

var lineRe = regexp.MustCompile(`^línea (\d+): (.+)$`)

func translateEN(msg string) string {
	if m := lineRe.FindStringSubmatch(msg); m != nil {
		return "line " + m[1] + ": " + translateEN(m[2])
	}
	if v, ok := enMessages[msg]; ok {
		return v
	}
	for _, r := range enRules {
		if m := r.re.FindStringSubmatch(msg); m != nil {
			return r.fn(m)
		}
	}
	return msg
}

// Translate devuelve msg en el idioma pedido. Si no hay traducción, se
// devuelve el original: mejor un mensaje en español que uno vacío.
func Translate(lang, msg string) string {
	if lang == LangEN {
		return translateEN(msg)
	}
	return msg
}
