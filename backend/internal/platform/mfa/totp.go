// Package mfa implementa TOTP (RFC 6238) sobre HOTP (RFC 4226), compatible
// con Google Authenticator, Microsoft Authenticator, 1Password, Authy, etc.,
// y códigos de recuperación de un solo uso.
package mfa

import (
	"crypto/hmac"
	"crypto/rand"
	"crypto/sha1" // #nosec G505 -- RFC 6238 usa HMAC-SHA1; HMAC-SHA1 no se ve afectado por las colisiones de SHA-1 y es lo que soportan las apps de autenticación
	"crypto/sha256"
	"crypto/subtle"
	"encoding/base32"
	"encoding/binary"
	"fmt"
	"net/url"
	"strings"
	"time"
)

const (
	Period = 30 // segundos por paso
	Digits = 6
	// Skew acepta un paso antes y uno después: tolera relojes desfasados ~30 s.
	Skew = 1
)

var b32 = base32.StdEncoding.WithPadding(base32.NoPadding)

// NewSecret genera 160 bits aleatorios (el tamaño que recomienda RFC 4226) en base32.
func NewSecret() (string, error) {
	b := make([]byte, 20)
	if _, err := rand.Read(b); err != nil {
		return "", err
	}
	return b32.EncodeToString(b), nil
}

// hotp calcula el código para un contador (RFC 4226 §5.3).
func hotp(key []byte, counter uint64, digits int) string {
	var msg [8]byte
	binary.BigEndian.PutUint64(msg[:], counter)
	m := hmac.New(sha1.New, key)
	m.Write(msg[:])
	sum := m.Sum(nil)
	off := sum[len(sum)-1] & 0x0f
	code := binary.BigEndian.Uint32(sum[off:off+4]) & 0x7fffffff
	mod := uint32(1)
	for i := 0; i < digits; i++ {
		mod *= 10
	}
	return fmt.Sprintf("%0*d", digits, code%mod)
}

// Step es el número de paso TOTP de un instante.
func Step(t time.Time) int64 { return t.Unix() / Period }

// Code devuelve el código vigente en t (útil para pruebas).
func Code(secret string, t time.Time) (string, error) {
	key, err := b32.DecodeString(strings.ToUpper(secret))
	if err != nil {
		return "", err
	}
	return hotp(key, uint64(Step(t)), Digits), nil // #nosec G115 -- Step es positivo para fechas posteriores a 1970
}

// Verify comprueba un código contra los pasos vecinos de now. Devuelve el paso
// que coincidió para que el llamador lo guarde y rechace reutilizarlo: un
// código interceptado no sirve dos veces (RFC 6238 §5.2). lastStep es el
// último paso aceptado para esa cuenta.
func Verify(secret, code string, now time.Time, lastStep int64) (int64, bool) {
	code = strings.TrimSpace(code)
	if len(code) != Digits {
		return 0, false
	}
	key, err := b32.DecodeString(strings.ToUpper(secret))
	if err != nil {
		return 0, false
	}
	cur := Step(now)
	matched := int64(0)
	ok := false
	// Se recorren todos los pasos sin cortar al primer acierto: tiempo constante.
	for s := cur - Skew; s <= cur+Skew; s++ {
		if s <= lastStep {
			continue
		}
		if subtle.ConstantTimeCompare([]byte(hotp(key, uint64(s), Digits)), []byte(code)) == 1 { // #nosec G115 -- s > 0
			matched, ok = s, true
		}
	}
	return matched, ok
}

// URI arma el enlace otpauth:// que codifica el QR.
func URI(issuer, account, secret string) string {
	label := url.PathEscape(issuer + ":" + account)
	q := url.Values{}
	q.Set("secret", secret)
	q.Set("issuer", issuer)
	q.Set("algorithm", "SHA1")
	q.Set("digits", fmt.Sprint(Digits))
	q.Set("period", fmt.Sprint(Period))
	return "otpauth://totp/" + label + "?" + q.Encode()
}

// RecoveryCodes genera n códigos de un solo uso de 80 bits (16 caracteres
// base32 en grupos de 4) y sus hashes. Solo se guardan los hashes: SHA-256
// basta porque los códigos tienen entropía completa, no son contraseñas.
func RecoveryCodes(n int) (plain []string, hashes [][]byte, err error) {
	for i := 0; i < n; i++ {
		b := make([]byte, 10)
		if _, err = rand.Read(b); err != nil {
			return nil, nil, err
		}
		s := b32.EncodeToString(b)
		code := s[0:4] + "-" + s[4:8] + "-" + s[8:12] + "-" + s[12:16]
		plain = append(plain, code)
		hashes = append(hashes, HashRecovery(code))
	}
	return plain, hashes, nil
}

// HashRecovery normaliza (mayúsculas, sin guiones ni espacios) y hashea.
func HashRecovery(code string) []byte {
	n := strings.ToUpper(strings.NewReplacer("-", "", " ", "").Replace(code))
	h := sha256.Sum256([]byte(n))
	return h[:]
}
