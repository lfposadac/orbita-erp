package auth

import (
	_ "embed"
	"errors"
	"strings"
	"unicode"
)

// Política de contraseñas según NIST SP 800-63B §5.1.1.2 (referenciada por
// ISO/IEC 27002:2022 control 5.17): longitud mínima, sin reglas de
// composición arbitrarias, y rechazo de contraseñas conocidas o derivadas de
// datos de la propia cuenta. El máximo de 72 bytes es el límite de bcrypt.
const (
	PasswordMin = 10
	PasswordMax = 72
)

var (
	ErrPasswordLength   = errors.New("longitud de contraseña fuera de rango")
	ErrPasswordCommon   = errors.New("contraseña común")
	ErrPasswordPersonal = errors.New("contraseña con datos de la cuenta")
)

// common_passwords.txt: contraseñas de 10 a 72 caracteres de la lista pública
// "100k most used passwords" del NCSC del Reino Unido (vía SecLists), más
// variantes comunes en español. Las más cortas ya las descarta la longitud.
//
//go:embed common_passwords.txt
var commonRaw string

var common = func() map[string]struct{} {
	m := make(map[string]struct{}, 10_000)
	for _, l := range strings.Split(commonRaw, "\n") {
		if l = strings.TrimSpace(l); l != "" {
			m[l] = struct{}{}
		}
	}
	return m
}()

// ValidatePassword aplica la política. related son datos de la cuenta
// (parte local del correo, nombre, empresa): la contraseña no puede contener ninguna de sus
// palabras de 5 letras o más.
func ValidatePassword(pw string, related ...string) error {
	if len(pw) < PasswordMin || len(pw) > PasswordMax {
		return ErrPasswordLength
	}
	low := strings.ToLower(pw)
	if _, bad := common[low]; bad {
		return ErrPasswordCommon
	}
	// Una sola letra o dígito repetido ("aaaaaaaaaa") o una secuencia obvia.
	if allSame(low) || strings.Contains("0123456789012345678901234567890123456789", low) || strings.Contains("abcdefghijklmnopqrstuvwxyzabcdefghijklmnopqrstuvwxyz", low) {
		return ErrPasswordCommon
	}
	for _, r := range related {
		for _, word := range strings.FieldsFunc(strings.ToLower(r), func(c rune) bool { return !unicode.IsLetter(c) && !unicode.IsDigit(c) }) {
			if len([]rune(word)) >= 5 && strings.Contains(low, word) {
				return ErrPasswordPersonal
			}
		}
	}
	return nil
}

func allSame(s string) bool {
	for i := 1; i < len(s); i++ {
		if s[i] != s[0] {
			return false
		}
	}
	return true
}
