package crm

import (
	"strings"
	"testing"
	"unicode/utf8"
)

// FuzzNormalizeContact: un contacto aceptado tiene tipo y nombre válidos,
// correo en minúsculas y como mucho 20 etiquetas no vacías de hasta 40 runas.
func FuzzNormalizeContact(f *testing.F) {
	f.Add("company", "Andina", "Ana@Correo.com", "vip,,  ,mayorista")
	f.Add("person", "  ", "no-es-correo", "")
	f.Add("lead", "x", "", strings.Repeat("t,", 50))
	f.Fuzz(func(t *testing.T, kind, name, email, tags string) {
		if !utf8.ValidString(name + email + tags) {
			t.Skip()
		}
		c := contactReq{Kind: kind, Name: name, Email: email, Tags: strings.Split(tags, ",")}
		if normalizeContact(&c, "yo") != nil {
			return
		}
		if c.Kind != "company" && c.Kind != "person" || c.Name == "" || c.Email != strings.ToLower(c.Email) {
			t.Fatalf("contacto inválido aceptado: %+v", c)
		}
		if len(c.Tags) > maxTags {
			t.Fatalf("%d etiquetas aceptadas", len(c.Tags))
		}
		for _, tag := range c.Tags {
			if tag == "" || utf8.RuneCountInString(tag) > maxTagLen {
				t.Fatalf("etiqueta inválida aceptada: %q", tag)
			}
		}
	})
}
