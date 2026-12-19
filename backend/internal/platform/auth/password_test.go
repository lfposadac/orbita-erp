package auth

import (
	"errors"
	"testing"
)

func TestValidatePassword(t *testing.T) {
	cases := []struct {
		pw      string
		related []string
		want    error
	}{
		{"corta", nil, ErrPasswordLength},
		{"1234567890", nil, ErrPasswordCommon},
		{"Password123", nil, ErrPasswordCommon},
		{"qwertyuiop", nil, ErrPasswordCommon},
		{"aaaaaaaaaaaa", nil, ErrPasswordCommon},
		{"abcdefghijkl", nil, ErrPasswordCommon},
		{"valentina2026!", []string{"Valentina Ríos", "vrios"}, ErrPasswordPersonal},
		{"andinasecure99", []string{"Ana", "ana", "Andina Tech"}, ErrPasswordPersonal},
		{"tornillo-azul-cafetal", []string{"Ana Gómez", "ana", "Andina Tech"}, nil},
		{"demo-orbita-2026", []string{"Valentina Ríos", "demo", "Andina Tech Supply"}, nil},
	}
	for _, c := range cases {
		if err := ValidatePassword(c.pw, c.related...); !errors.Is(err, c.want) && !(err == nil && c.want == nil) {
			t.Errorf("%q: %v, quería %v", c.pw, err, c.want)
		}
	}
}
