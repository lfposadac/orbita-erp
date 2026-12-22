package auth

import (
	"strings"
	"testing"
	"time"

	"github.com/golang-jwt/jwt/v5"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestTokenRoundTrip(t *testing.T) {
	tk := NewTokens([]byte(strings.Repeat("s", 32)), time.Hour)
	raw, exp, err := tk.Issue(Principal{UserID: "u1", TenantID: "t1", Role: RoleSales, Name: "Ana", SessionID: "s1"})
	require.NoError(t, err)
	assert.WithinDuration(t, time.Now().Add(time.Hour), exp, 5*time.Second)

	p, err := tk.Parse(raw)
	require.NoError(t, err)
	assert.Equal(t, Principal{UserID: "u1", TenantID: "t1", Role: RoleSales, Name: "Ana", SessionID: "s1"}, p)
}

func TestTokenRejections(t *testing.T) {
	secret := []byte(strings.Repeat("s", 32))
	tk := NewTokens(secret, time.Hour)
	who := Principal{UserID: "u", TenantID: "t", Role: RoleOwner, SessionID: "s"}
	sign := func(m jwt.SigningMethod, claims jwt.MapClaims, key any) string {
		raw, err := jwt.NewWithClaims(m, claims).SignedString(key)
		require.NoError(t, err)
		return raw
	}
	future := time.Now().Add(time.Hour).Unix()

	expired, _, _ := NewTokens(secret, -time.Minute).Issue(who)
	otherKey, _, _ := NewTokens([]byte(strings.Repeat("x", 32)), time.Hour).Issue(who)
	noSession, _, _ := tk.Issue(Principal{UserID: "u", TenantID: "t", Role: RoleOwner})
	mfaChallenge, err := tk.IssueMFAChallenge("u", "t")
	require.NoError(t, err)

	cases := map[string]string{
		"expirado":     expired,
		"otra clave":   otherKey,
		"sin sesión":   noSession,
		"basura":       "abc.def.ghi",
		"token de MFA": mfaChallenge, // otra audiencia: no sirve como access token
		"alg none": sign(jwt.SigningMethodNone, jwt.MapClaims{"sub": "u", "tid": "t", "role": "owner", "iss": "orbita", "exp": future},
			jwt.UnsafeAllowNoneSignatureType),
		"rol inválido": sign(jwt.SigningMethodHS256, jwt.MapClaims{"sub": "u", "tid": "t", "role": "god", "iss": "orbita", "exp": future}, secret),
		"sin exp":      sign(jwt.SigningMethodHS256, jwt.MapClaims{"sub": "u", "tid": "t", "role": "owner", "iss": "orbita"}, secret),
	}
	for name, raw := range cases {
		t.Run(name, func(t *testing.T) {
			_, err := tk.Parse(raw)
			assert.Error(t, err)
		})
	}
}

func TestMFAChallengeRoundTrip(t *testing.T) {
	tk := NewTokens([]byte(strings.Repeat("s", 32)), time.Hour)
	raw, err := tk.IssueMFAChallenge("u1", "t1")
	require.NoError(t, err)

	u, ten, err := tk.ParseMFAChallenge(raw)
	require.NoError(t, err)
	assert.Equal(t, "u1", u)
	assert.Equal(t, "t1", ten)

	access, _, err := tk.Issue(Principal{UserID: "u1", TenantID: "t1", Role: RoleOwner, SessionID: "s"})
	require.NoError(t, err)
	_, _, err = tk.ParseMFAChallenge(access)
	assert.Error(t, err, "un access token no sirve como desafío de MFA")
}

func TestPasswordHash(t *testing.T) {
	h, err := HashPassword("clave-segura-123")
	require.NoError(t, err)
	assert.True(t, CheckPassword(h, "clave-segura-123"))
	assert.False(t, CheckPassword(h, "otra"))
}

func TestRolePermissions(t *testing.T) {
	tests := []struct {
		role          Role
		write, manage bool
	}{
		{RoleOwner, true, true},
		{RoleAdmin, true, true},
		{RoleSales, true, false},
		{RoleViewer, false, false},
	}
	for _, tt := range tests {
		assert.Equal(t, tt.write, tt.role.CanWrite(), "%s escribe", tt.role)
		assert.Equal(t, tt.manage, tt.role.CanManage(), "%s administra", tt.role)
	}
}
