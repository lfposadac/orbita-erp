package secretbox

import (
	"strings"
	"testing"
)

func TestSealOpen(t *testing.T) {
	b, err := New([]byte(strings.Repeat("k", 32)))
	if err != nil {
		t.Fatal(err)
	}
	sealed, err := b.Seal([]byte("JBSWY3DPEHPK3PXP"), []byte("user-1"))
	if err != nil {
		t.Fatal(err)
	}
	if got, err := b.Open(sealed, []byte("user-1")); err != nil || string(got) != "JBSWY3DPEHPK3PXP" {
		t.Fatalf("no se recuperó el texto: %q %v", got, err)
	}
	if _, err := b.Open(sealed, []byte("user-2")); err == nil {
		t.Fatal("con otra fila (AAD) no debe descifrar")
	}
	sealed[len(sealed)-1] ^= 1
	if _, err := b.Open(sealed, []byte("user-1")); err == nil {
		t.Fatal("un texto alterado no debe descifrar")
	}
	other, _ := New([]byte(strings.Repeat("x", 32)))
	again, _ := b.Seal([]byte("dato"), nil)
	if _, err := other.Open(again, nil); err == nil {
		t.Fatal("con otra clave no debe descifrar")
	}
	if _, err := New([]byte("corta")); err == nil {
		t.Fatal("debe exigir 32 caracteres")
	}
	s1, _ := b.Seal([]byte("dato"), nil)
	s2, _ := b.Seal([]byte("dato"), nil)
	if string(s1) == string(s2) {
		t.Fatal("cada cifrado debe usar un nonce distinto")
	}
}
