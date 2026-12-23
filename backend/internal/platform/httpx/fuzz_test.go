package httpx

import (
	"math"
	"strings"
	"testing"
	"unicode"
	"unicode/utf8"
)

// FuzzTrim: el resultado nunca pasa del límite, no empieza ni termina en
// espacio y sigue siendo UTF-8 válido.
func FuzzTrim(f *testing.F) {
	f.Add("  hola  ", 10)
	f.Add("ab c", 3)
	f.Add("ñandú 🦤 ", 6)
	f.Add("", 0)
	f.Fuzz(func(t *testing.T, s string, limit int) {
		if !utf8.ValidString(s) || limit < 0 || limit > 10_000 {
			t.Skip() // el decodificador JSON nunca entrega UTF-8 inválido; los límites son constantes del código
		}
		out := Trim(s, limit)
		if n := utf8.RuneCountInString(out); n > limit {
			t.Fatalf("Trim(%q, %d) = %q tiene %d runas", s, limit, out, n)
		}
		if !utf8.ValidString(out) {
			t.Fatalf("Trim(%q, %d) produjo UTF-8 inválido", s, limit)
		}
		if out != strings.TrimSpace(out) {
			t.Fatalf("Trim(%q, %d) = %q conserva espacios en los bordes", s, limit, out)
		}
		if r, _ := utf8.DecodeLastRuneInString(out); out != "" && unicode.IsSpace(r) {
			t.Fatalf("termina en espacio: %q", out)
		}
	})
}

func FuzzValidEmail(f *testing.F) {
	for _, s := range []string{"ana@correo.com", "Ana <ana@correo.com>", "a@b", "@", "a@b@c", "ana@correo.com\n", ""} {
		f.Add(s)
	}
	f.Fuzz(func(t *testing.T, s string) {
		if !ValidEmail(s) {
			return
		}
		if len(s) > 254 || !strings.Contains(s, "@") || strings.ContainsAny(s, "<>\r\n") {
			t.Fatalf("correo inválido aceptado: %q", s)
		}
	})
}

func FuzzValidUUID(f *testing.F) {
	f.Add("3f2b8c1e-9a4d-4e6f-8b7a-1c2d3e4f5a6b")
	f.Add("3f2b8c1e-9a4d-4e6f-8b7a-1c2d3e4f5a6b' OR '1'='1")
	f.Fuzz(func(t *testing.T, s string) {
		if ValidUUID(s) && (len(s) != 36 || strings.ContainsAny(s, "' ;\\\n")) {
			t.Fatalf("UUID inválido aceptado: %q", s)
		}
	})
}

// FuzzRound2: en el rango de importes de la aplicación, redondear a centavos
// mueve el valor como mucho medio centavo y es idempotente.
func FuzzRound2(f *testing.F) {
	for _, v := range []float64{0, 0.005, 1.005, 10.005, -2.675, 1e12, 0.1 + 0.2} {
		f.Add(v)
	}
	f.Fuzz(func(t *testing.T, v float64) {
		if !InRange(v, -1e12, 1e12) {
			t.Skip()
		}
		r := Round2(v)
		if math.Abs(r-v) > 0.005+1e-9*math.Max(1, math.Abs(v)) {
			t.Fatalf("Round2(%v) = %v se aleja más de medio centavo", v, r)
		}
		if Round2(r) != r {
			t.Fatalf("Round2 no es idempotente: %v → %v → %v", v, r, Round2(r))
		}
	})
}

func FuzzInRange(f *testing.F) {
	f.Add(1.0, 0.0, 2.0)
	f.Add(math.NaN(), 0.0, 100.0)
	f.Add(math.Inf(1), 0.0, math.MaxFloat64)
	f.Fuzz(func(t *testing.T, v, lo, hi float64) {
		if InRange(v, lo, hi) && (math.IsNaN(v) || v < lo || v > hi) {
			t.Fatalf("InRange(%v, %v, %v) aceptó un valor fuera del rango", v, lo, hi)
		}
	})
}
