// Package secretbox cifra datos sensibles en reposo (columnas de la base) con
// AES-256-GCM: confidencialidad e integridad. Se usa para los secretos TOTP,
// que permitirían generar códigos válidos si la base se filtrara.
//
// Formato: versión (1 byte) || nonce (12 bytes) || texto cifrado + etiqueta.
// El dato asociado (AAD) ata cada valor a su fila (por ejemplo el id del
// usuario): copiar el secreto cifrado de una cuenta a otra no funciona.
package secretbox

import (
	"crypto/aes"
	"crypto/cipher"
	"crypto/rand"
	"crypto/sha256"
	"errors"
)

const version byte = 1

var ErrDecrypt = errors.New("no se pudo descifrar")

type Box struct{ aead cipher.AEAD }

// New deriva la clave AES-256 de un secreto de al menos 32 caracteres. Con
// SHA-256 basta: el secreto de entrada ya tiene alta entropía (no es una
// contraseña). Para rotar la clave hace falta volver a cifrar (ver docs).
func New(secret []byte) (*Box, error) {
	if len(secret) < 32 {
		return nil, errors.New("la clave de cifrado debe tener al menos 32 caracteres")
	}
	key := sha256.Sum256(append([]byte("orbita/secretbox/v1:"), secret...))
	block, err := aes.NewCipher(key[:])
	if err != nil {
		return nil, err
	}
	aead, err := cipher.NewGCM(block)
	if err != nil {
		return nil, err
	}
	return &Box{aead: aead}, nil
}

func (b *Box) Seal(plain, aad []byte) ([]byte, error) {
	nonce := make([]byte, b.aead.NonceSize())
	if _, err := rand.Read(nonce); err != nil {
		return nil, err
	}
	out := append([]byte{version}, nonce...)
	return b.aead.Seal(out, nonce, plain, aad), nil
}

func (b *Box) Open(sealed, aad []byte) ([]byte, error) {
	ns := b.aead.NonceSize()
	if len(sealed) < 1+ns+b.aead.Overhead() || sealed[0] != version {
		return nil, ErrDecrypt
	}
	plain, err := b.aead.Open(nil, sealed[1:1+ns], sealed[1+ns:], aad)
	if err != nil {
		return nil, ErrDecrypt
	}
	return plain, nil
}
