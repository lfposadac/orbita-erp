package mfa

import (
	"fmt"
	"strings"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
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
		t.Run(fmt.Sprint(unix), func(t *testing.T) {
			assert.Equal(t, want, hotp(key, uint64(unix/Period), 8))
		})
	}
}

func TestVerifyWindowAndReplay(t *testing.T) {
	is, must := assert.New(t), require.New(t)
	secret, err := NewSecret()
	must.NoError(err)
	now := time.Date(2026, 12, 19, 12, 0, 15, 0, time.UTC)

	code, err := Code(secret, now)
	must.NoError(err)
	step, ok := Verify(secret, code, now, 0)
	must.True(ok, "el código vigente es válido")
	is.Equal(Step(now), step)

	_, ok = Verify(secret, code, now, step)
	is.False(ok, "el mismo código no puede usarse dos veces")

	prev, _ := Code(secret, now.Add(-30*time.Second))
	_, ok = Verify(secret, prev, now, 0)
	is.True(ok, "tolera un paso de desfase del reloj")

	old, _ := Code(secret, now.Add(-2*time.Minute))
	_, ok = Verify(secret, old, now, 0)
	is.False(ok, "un código de hace 2 minutos no sirve")

	for _, bad := range []string{"", "12345", "1234567", "abcdef"} {
		_, ok := Verify(secret, bad, now, 0)
		is.False(ok, "%q no es válido", bad)
	}
}

func TestURI(t *testing.T) {
	u := URI("Órbita", "ana@ejemplo.com", "JBSWY3DPEHPK3PXP")
	assert.True(t, strings.HasPrefix(u, "otpauth://totp/"), u)
	assert.Contains(t, u, "secret=JBSWY3DPEHPK3PXP")
	assert.Contains(t, u, "issuer=%C3%93rbita")
}

func TestRecoveryCodes(t *testing.T) {
	plain, hashes, err := RecoveryCodes(10)
	require.NoError(t, err)
	require.Len(t, plain, 10)
	require.Len(t, hashes, 10)

	assert.Equal(t, hashes[0], HashRecovery(strings.ToLower(strings.ReplaceAll(plain[0], "-", " "))),
		"el hash ignora mayúsculas, guiones y espacios")
	seen := map[string]bool{}
	for _, p := range plain {
		assert.Len(t, p, 19)
		assert.False(t, seen[p], "código repetido: %s", p)
		seen[p] = true
	}
}
