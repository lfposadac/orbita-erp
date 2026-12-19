// Package auth maneja contraseñas, tokens JWT y el contexto del usuario autenticado.
package auth

import (
	"context"
	"errors"
	"time"

	"github.com/golang-jwt/jwt/v5"
	"golang.org/x/crypto/bcrypt"
)

type Role string

const (
	RoleOwner  Role = "owner"
	RoleAdmin  Role = "admin"
	RoleSales  Role = "sales"
	RoleViewer Role = "viewer"
)

func ValidRole(r string) bool {
	switch Role(r) {
	case RoleOwner, RoleAdmin, RoleSales, RoleViewer:
		return true
	}
	return false
}

// CanWrite: todos menos viewer pueden crear y editar registros de negocio.
func (r Role) CanWrite() bool { return r != RoleViewer }

// CanManage: owner y admin administran usuarios y configuración.
func (r Role) CanManage() bool { return r == RoleOwner || r == RoleAdmin }

// Principal es la identidad que viaja en el contexto de cada petición.
type Principal struct {
	UserID   string
	TenantID string
	Role     Role
	Name     string
	// SessionID es la familia de refresh tokens que originó el access token.
	// Permite que cerrar sesión invalide también el access token vigente.
	SessionID string
}

type ctxKey struct{}

func WithPrincipal(ctx context.Context, p Principal) context.Context {
	return context.WithValue(ctx, ctxKey{}, p)
}

func From(ctx context.Context) (Principal, bool) {
	p, ok := ctx.Value(ctxKey{}).(Principal)
	return p, ok
}

func HashPassword(pw string) (string, error) {
	b, err := bcrypt.GenerateFromPassword([]byte(pw), 12)
	return string(b), err
}

func CheckPassword(hash, pw string) bool {
	return bcrypt.CompareHashAndPassword([]byte(hash), []byte(pw)) == nil
}

// dummyHash se usa cuando el email no existe, para que el tiempo de respuesta
// no revele qué cuentas están registradas.
var dummyHash, _ = bcrypt.GenerateFromPassword([]byte("orbita-timing-equalizer"), 12)

func BurnTime(pw string) { _ = bcrypt.CompareHashAndPassword(dummyHash, []byte(pw)) }

type claims struct {
	TenantID string `json:"tid"`
	Role     string `json:"role"`
	Name     string `json:"name"`
	SID      string `json:"sid"`
	jwt.RegisteredClaims
}

type Tokens struct {
	secret []byte
	ttl    time.Duration
}

func NewTokens(secret []byte, ttl time.Duration) *Tokens { return &Tokens{secret: secret, ttl: ttl} }

// TTL es la vida del access token.
func (t *Tokens) TTL() time.Duration { return t.ttl }

// Issue firma un access token. Devuelve también su vencimiento para que el
// cliente sepa cuándo renovarlo sin decodificar el JWT.
func (t *Tokens) Issue(p Principal) (string, time.Time, error) {
	now := time.Now()
	exp := now.Add(t.ttl)
	c := claims{
		TenantID: p.TenantID,
		Role:     string(p.Role),
		Name:     p.Name,
		SID:      p.SessionID,
		RegisteredClaims: jwt.RegisteredClaims{
			Subject:   p.UserID,
			Issuer:    "orbita",
			Audience:  jwt.ClaimStrings{audienceAPI},
			IssuedAt:  jwt.NewNumericDate(now),
			ExpiresAt: jwt.NewNumericDate(exp),
		},
	}
	raw, err := jwt.NewWithClaims(jwt.SigningMethodHS256, c).SignedString(t.secret)
	return raw, exp, err
}

// Audiencias: un token emitido para un propósito no sirve para otro. Sin
// esto, el token del segundo paso de MFA (que prueba solo la contraseña)
// podría usarse como access token.
const (
	audienceAPI = "orbita-api"
	audienceMFA = "orbita-mfa"
	mfaTTL      = 5 * time.Minute
)

// IssueMFAChallenge firma el token intermedio que devuelve el login cuando la
// cuenta tiene verificación en dos pasos: prueba que la contraseña fue
// correcta y dura 5 minutos. Solo lo acepta ParseMFAChallenge.
func (t *Tokens) IssueMFAChallenge(userID, tenantID string) (string, error) {
	now := time.Now()
	c := claims{TenantID: tenantID, RegisteredClaims: jwt.RegisteredClaims{
		Subject:   userID,
		Issuer:    "orbita",
		Audience:  jwt.ClaimStrings{audienceMFA},
		IssuedAt:  jwt.NewNumericDate(now),
		ExpiresAt: jwt.NewNumericDate(now.Add(mfaTTL)),
	}}
	return jwt.NewWithClaims(jwt.SigningMethodHS256, c).SignedString(t.secret)
}

// ParseMFAChallenge valida el token intermedio de MFA y devuelve usuario y empresa.
func (t *Tokens) ParseMFAChallenge(raw string) (userID, tenantID string, err error) {
	var c claims
	_, err = jwt.ParseWithClaims(raw, &c, func(*jwt.Token) (any, error) { return t.secret, nil },
		jwt.WithValidMethods([]string{"HS256"}), jwt.WithIssuer("orbita"), jwt.WithAudience(audienceMFA), jwt.WithExpirationRequired())
	if err != nil || c.Subject == "" || c.TenantID == "" {
		return "", "", errors.New("token de verificación inválido")
	}
	return c.Subject, c.TenantID, nil
}

func (t *Tokens) Parse(raw string) (Principal, error) {
	var c claims
	_, err := jwt.ParseWithClaims(raw, &c, func(tok *jwt.Token) (any, error) {
		return t.secret, nil
	}, jwt.WithValidMethods([]string{"HS256"}), jwt.WithIssuer("orbita"), jwt.WithAudience(audienceAPI), jwt.WithExpirationRequired())
	if err != nil {
		return Principal{}, err
	}
	if c.Subject == "" || c.TenantID == "" || c.SID == "" || !ValidRole(c.Role) {
		return Principal{}, errors.New("token incompleto")
	}
	return Principal{UserID: c.Subject, TenantID: c.TenantID, Role: Role(c.Role), Name: c.Name, SessionID: c.SID}, nil
}
