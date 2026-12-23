package crm

// Validaciones del CRM que no necesitan base de datos. Las comprobaciones de
// pertenencia (empresa, responsable, etapa) se hacen después, en el handler,
// con httpx.EnsureOwned. Pruebas en rules_test.go.

import (
	"net/http"
	"strings"
	"time"

	"orbita/internal/platform/httpx"
)

const (
	maxTags   = 20
	maxTagLen = 40
	maxValue  = 1e12
)

// normalizeContact recorta los campos, valida tipo, nombre y correo, y limpia
// las etiquetas (sin vacías, máximo 20). defaultOwner es quien crea el contacto.
func normalizeContact(c *contactReq, defaultOwner string) error {
	c.Name = httpx.Trim(c.Name, 200)
	c.Email = strings.ToLower(httpx.Trim(c.Email, 254))
	c.Phone, c.TaxID, c.City = httpx.Trim(c.Phone, 40), httpx.Trim(c.TaxID, 40), httpx.Trim(c.City, 80)
	c.Address, c.Source, c.Notes = httpx.Trim(c.Address, 300), httpx.Trim(c.Source, 60), httpx.Trim(c.Notes, 5000)
	if c.Kind != "company" && c.Kind != "person" {
		return httpx.Errf(http.StatusBadRequest, "tipo debe ser company o person")
	}
	if c.Name == "" {
		return httpx.Errf(http.StatusBadRequest, "el nombre es obligatorio")
	}
	if c.Email != "" && !httpx.ValidEmail(c.Email) {
		return httpx.Errf(http.StatusBadRequest, "email inválido")
	}
	tags := []string{}
	for _, t := range c.Tags {
		if t = httpx.Trim(t, maxTagLen); t != "" && len(tags) < maxTags {
			tags = append(tags, t)
		}
	}
	c.Tags = tags
	if c.OwnerID == nil || *c.OwnerID == "" {
		c.OwnerID = &defaultOwner
	}
	return nil
}

// normalizeDeal valida título, valor y fecha de cierre; sin responsable, lo
// es quien crea el negocio.
func normalizeDeal(d *dealReq, defaultOwner string) error {
	d.Title = httpx.Trim(d.Title, 200)
	if d.Title == "" {
		return httpx.Errf(http.StatusBadRequest, "el título es obligatorio")
	}
	if !httpx.InRange(d.Value, 0, maxValue) {
		return httpx.Errf(http.StatusBadRequest, "valor inválido")
	}
	if d.ExpectedClose != nil && *d.ExpectedClose != "" {
		if _, err := time.Parse("2006-01-02", *d.ExpectedClose); err != nil {
			return httpx.Errf(http.StatusBadRequest, "fecha de cierre inválida (AAAA-MM-DD)")
		}
	}
	if d.OwnerID == nil || *d.OwnerID == "" {
		d.OwnerID = &defaultOwner
	}
	return nil
}

// activityKinds son los tipos de actividad. Una nota nace hecha: no es una tarea.
var activityKinds = map[string]bool{"call": true, "meeting": true, "task": true, "note": true, "email": true}

// normalizeActivity recorta asunto y cuerpo y valida tipo y asunto. Devuelve
// si la actividad nace hecha.
func normalizeActivity(kind string, subject, body *string) (done bool, err error) {
	*subject, *body = httpx.Trim(*subject, 200), httpx.Trim(*body, 5000)
	if !activityKinds[kind] {
		return false, httpx.Errf(http.StatusBadRequest, "tipo de actividad inválido")
	}
	if *subject == "" {
		return false, httpx.Errf(http.StatusBadRequest, "el asunto es obligatorio")
	}
	return kind == "note", nil
}
