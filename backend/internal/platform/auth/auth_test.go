package auth

import (
	"strings"
	"testing"
	"time"

	"github.com/golang-jwt/jwt/v5"
)

func TestTokenRoundTrip(t *testing.T) {
	tk := NewTokens([]byte(strings.Repeat("s", 32)), time.Hour)
	raw, _, err := tk.Issue(Principal{UserID: "u1", TenantID: "t1", Role: RoleSales, Name: "Ana", SessionID: "s1"})
	if err != nil {
		t.Fatal(err)
	}
	p, err := tk.Parse(raw)
	if err != nil {
		t.Fatal(err)
	}
	if p.UserID != "u1" || p.TenantID != "t1" || p.Role != RoleSales || p.SessionID != "s1" {
		t.Fatalf("principal inesperado: %+v", p)
	}
}

func TestTokenRejections(t *testing.T) {
	secret := []byte(strings.Repeat("s", 32))
	tk := NewTokens(secret, time.Hour)

	expired, _, _ := NewTokens(secret, -time.Minute).Issue(Principal{UserID: "u", TenantID: "t", Role: RoleOwner, SessionID: "s"})
	otherKey, _, _ := NewTokens([]byte(strings.Repeat("x", 32)), time.Hour).Issue(Principal{UserID: "u", TenantID: "t", Role: RoleOwner, SessionID: "s"})
	noSession, _, _ := tk.Issue(Principal{UserID: "u", TenantID: "t", Role: RoleOwner})
	none, _ := jwt.NewWithClaims(jwt.SigningMethodNone, jwt.MapClaims{"sub": "u", "tid": "t", "role": "owner", "iss": "orbita",
		"exp": time.Now().Add(time.Hour).Unix()}).SignedString(jwt.UnsafeAllowNoneSignatureType)
	badRole, _ := jwt.NewWithClaims(jwt.SigningMethodHS256, jwt.MapClaims{"sub": "u", "tid": "t", "role": "god", "iss": "orbita",
		"exp": time.Now().Add(time.Hour).Unix()}).SignedString(secret)
	noExp, _ := jwt.NewWithClaims(jwt.SigningMethodHS256, jwt.MapClaims{"sub": "u", "tid": "t", "role": "owner", "iss": "orbita"}).SignedString(secret)

	for name, raw := range map[string]string{"expirado": expired, "otra clave": otherKey, "alg none": none, "rol inválido": badRole, "sin exp": noExp, "sin sesión": noSession, "basura": "abc.def.ghi"} {
		if _, err := tk.Parse(raw); err == nil {
			t.Errorf("%s: debió rechazarse", name)
		}
	}
}

func TestPasswordHash(t *testing.T) {
	h, err := HashPassword("clave-segura-123")
	if err != nil {
		t.Fatal(err)
	}
	if !CheckPassword(h, "clave-segura-123") || CheckPassword(h, "otra") {
		t.Fatal("verificación de contraseña incorrecta")
	}
}

func TestRolePermissions(t *testing.T) {
	if RoleViewer.CanWrite() || !RoleSales.CanWrite() || RoleSales.CanManage() || !RoleAdmin.CanManage() {
		t.Fatal("matriz de permisos incorrecta")
	}
}
