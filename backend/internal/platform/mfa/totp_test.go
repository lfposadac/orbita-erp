package mfa

import (
	"strings"
	"testing"
	"time"
)

// Vectores de prueba del Apéndice B de RFC 6238 (SHA-1, 8 dígitos).
func TestRFC6238Vectors(t *testing.T) {
	key := []byte("12345678901234567890")
	cases := map[int64]string{
		59:          "94287082",
		1111111109:  "07081804",
		1111111111:  "14050471",
		1234567890:  "89005924",
		2000000000:  "69279037",
		20000000000: "65353130",
	}
	for unix, want := range cases {
		if got := hotp(key, uint64(unix/Period), 8); got != want {
			t.Errorf("t=%d: %s, quería %s", unix, got, want)
		}
	}
}

func TestVerifyWindowAndReplay(t *testing.T) {
	secret, err := NewSecret()
	if err != nil {
		t.Fatal(err)
	}
	now := time.Date(2026, 12, 19, 12, 0, 15, 0, time.UTC)
	code, _ := Code(secret, now)
	step, ok := Verify(secret, code, now, 0)
	if !ok || step != Step(now) {
		t.Fatal("el código vigente debe ser válido")
	}
	if _, ok := Verify(secret, code, now, step); ok {
		t.Fatal("el mismo código no puede usarse dos veces")
	}
	prev, _ := Code(secret, now.Add(-30*time.Second))
	if _, ok := Verify(secret, prev, now, 0); !ok {
		t.Fatal("debe tolerar un paso de desfase")
	}
	old, _ := Code(secret, now.Add(-2*time.Minute))
	if _, ok := Verify(secret, old, now, 0); ok {
		t.Fatal("un código de hace 2 minutos no debe servir")
	}
	for _, bad := range []string{"", "12345", "1234567", "abcdef"} {
		if _, ok := Verify(secret, bad, now, 0); ok {
			t.Fatalf("%q no debe ser válido", bad)
		}
	}
}

func TestURIAndRecoveryCodes(t *testing.T) {
	u := URI("Órbita", "ana@ejemplo.com", "JBSWY3DPEHPK3PXP")
	if !strings.HasPrefix(u, "otpauth://totp/") || !strings.Contains(u, "secret=JBSWY3DPEHPK3PXP") || !strings.Contains(u, "issuer=%C3%93rbita") {
		t.Fatalf("URI inesperada: %s", u)
	}
	plain, hashes, err := RecoveryCodes(10)
	if err != nil || len(plain) != 10 || len(hashes) != 10 {
		t.Fatal("deben generarse 10 códigos")
	}
	if string(HashRecovery(strings.ToLower(strings.ReplaceAll(plain[0], "-", " ")))) != string(hashes[0]) {
		t.Fatal("el hash debe ignorar mayúsculas, guiones y espacios")
	}
	seen := map[string]bool{}
	for _, p := range plain {
		if seen[p] || len(p) != 19 {
			t.Fatalf("código repetido o mal formado: %s", p)
		}
		seen[p] = true
	}
}
