package crm

import (
	"errors"
	"net/http"
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"orbita/internal/platform/httpx"
)

func ptr[T any](v T) *T { return &v }

func requireAPIError(t *testing.T, err error, msg string) {
	t.Helper()
	var ae *httpx.APIError
	require.True(t, errors.As(err, &ae), "se esperaba un error para el usuario, llegó %v", err)
	assert.Equal(t, http.StatusBadRequest, ae.Status)
	assert.Equal(t, msg, ae.Msg)
}

const me = "8c1f0d2e-1111-4a4a-9b9b-000000000001"

func TestNormalizeContact(t *testing.T) {
	many := make([]string, 30)
	for i := range many {
		many[i] = "t"
	}
	cases := []struct {
		name    string
		req     contactReq
		wantErr string
		check   func(t *testing.T, c contactReq)
	}{
		{name: "empresa mínima", req: contactReq{Kind: "company", Name: " Andina "}, check: func(t *testing.T, c contactReq) {
			assert.Equal(t, "Andina", c.Name)
			assert.Equal(t, []string{}, c.Tags, "nunca nil: la columna es un arreglo")
			require.NotNil(t, c.OwnerID)
			assert.Equal(t, me, *c.OwnerID, "sin responsable, lo es quien crea")
		}},
		{name: "correo en minúsculas", req: contactReq{Kind: "person", Name: "Ana", Email: " Ana@Correo.COM "}, check: func(t *testing.T, c contactReq) {
			assert.Equal(t, "ana@correo.com", c.Email)
		}},
		{name: "conserva el responsable elegido", req: contactReq{Kind: "person", Name: "Ana", OwnerID: ptr("otro")}, check: func(t *testing.T, c contactReq) {
			assert.Equal(t, "otro", *c.OwnerID)
		}},
		{name: "etiquetas vacías fuera y máximo 20", req: contactReq{Kind: "company", Name: "x", Tags: append([]string{" vip ", "", "   "}, many...)}, check: func(t *testing.T, c contactReq) {
			assert.Len(t, c.Tags, 20)
			assert.Equal(t, "vip", c.Tags[0])
		}},
		{name: "etiqueta larga recortada", req: contactReq{Kind: "company", Name: "x", Tags: []string{strings.Repeat("a", 60)}}, check: func(t *testing.T, c contactReq) {
			assert.Len(t, []rune(c.Tags[0]), 40)
		}},
		{name: "tipo inválido", req: contactReq{Kind: "lead", Name: "x"}, wantErr: "tipo debe ser company o person"},
		{name: "sin tipo", req: contactReq{Name: "x"}, wantErr: "tipo debe ser company o person"},
		{name: "sin nombre", req: contactReq{Kind: "person", Name: "  "}, wantErr: "el nombre es obligatorio"},
		{name: "correo inválido", req: contactReq{Kind: "person", Name: "x", Email: "no-es-correo"}, wantErr: "email inválido"},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			c := tc.req
			err := normalizeContact(&c, me)
			if tc.wantErr != "" {
				requireAPIError(t, err, tc.wantErr)
				return
			}
			require.NoError(t, err)
			tc.check(t, c)
		})
	}
}

func TestNormalizeDeal(t *testing.T) {
	cases := []struct {
		name    string
		req     dealReq
		wantErr string
	}{
		{name: "válido", req: dealReq{Title: "Renovación", Value: 1_000_000, ExpectedClose: ptr("2027-01-31")}},
		{name: "sin fecha de cierre", req: dealReq{Title: "x"}},
		{name: "fecha vacía", req: dealReq{Title: "x", ExpectedClose: ptr("")}},
		{name: "valor cero", req: dealReq{Title: "x", Value: 0}},
		{name: "sin título", req: dealReq{Title: "   "}, wantErr: "el título es obligatorio"},
		{name: "valor negativo", req: dealReq{Title: "x", Value: -1}, wantErr: "valor inválido"},
		{name: "valor absurdo", req: dealReq{Title: "x", Value: 1e13}, wantErr: "valor inválido"},
		{name: "fecha en otro formato", req: dealReq{Title: "x", ExpectedClose: ptr("31/01/2027")}, wantErr: "fecha de cierre inválida (AAAA-MM-DD)"},
		{name: "fecha imposible", req: dealReq{Title: "x", ExpectedClose: ptr("2027-02-30")}, wantErr: "fecha de cierre inválida (AAAA-MM-DD)"},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			d := tc.req
			err := normalizeDeal(&d, me)
			if tc.wantErr != "" {
				requireAPIError(t, err, tc.wantErr)
				return
			}
			require.NoError(t, err)
			require.NotNil(t, d.OwnerID)
			assert.Equal(t, me, *d.OwnerID)
		})
	}
}

func TestNormalizeActivity(t *testing.T) {
	cases := []struct {
		kind, subject string
		wantDone      bool
		wantErr       string
	}{
		{"call", "Llamar a Ana", false, ""},
		{"meeting", "Demo", false, ""},
		{"task", "Enviar propuesta", false, ""},
		{"email", "Seguimiento", false, ""},
		{"note", "Prefiere WhatsApp", true, ""}, // una nota nace hecha
		{"sms", "x", false, "tipo de actividad inválido"},
		{"", "x", false, "tipo de actividad inválido"},
		{"task", "   ", false, "el asunto es obligatorio"},
	}
	for _, tc := range cases {
		t.Run(tc.kind+"/"+tc.subject, func(t *testing.T) {
			subject, body := tc.subject, "  detalle  "
			done, err := normalizeActivity(tc.kind, &subject, &body)
			if tc.wantErr != "" {
				requireAPIError(t, err, tc.wantErr)
				return
			}
			require.NoError(t, err)
			assert.Equal(t, tc.wantDone, done)
			assert.Equal(t, strings.TrimSpace(tc.subject), subject)
			assert.Equal(t, "detalle", body)
		})
	}
}
