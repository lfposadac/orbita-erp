package identity

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"io"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/mock"
	"github.com/stretchr/testify/require"
	"github.com/stretchr/testify/suite"

	"orbita/internal/platform/auth"
	"orbita/internal/platform/httpx"
	"orbita/internal/platform/session"
)

// Pruebas unitarias de los handlers de sesión con testify/mock. El handler
// depende de interfaces (AccessIssuer, Sessions, Sealer), así que se prueba sin
// base de datos: Base.DB es nil a propósito, y si un camino la tocara, la
// prueba fallaría con un pánico. Los flujos completos con PostgreSQL están en
// internal/server (pruebas de integración).

type MockSessions struct{ mock.Mock }

func (m *MockSessions) Start(ctx context.Context, userID, tenantID string) (session.Grant, error) {
	args := m.Called(ctx, userID, tenantID)
	return args.Get(0).(session.Grant), args.Error(1)
}

func (m *MockSessions) Rotate(ctx context.Context, raw string) (session.Grant, error) {
	args := m.Called(ctx, raw)
	return args.Get(0).(session.Grant), args.Error(1)
}

func (m *MockSessions) Revoke(ctx context.Context, raw string) error {
	return m.Called(ctx, raw).Error(0)
}

func (m *MockSessions) RevokeUser(ctx context.Context, userID, exceptFamily string) (int64, error) {
	args := m.Called(ctx, userID, exceptFamily)
	return args.Get(0).(int64), args.Error(1)
}

type MockIssuer struct{ mock.Mock }

func (m *MockIssuer) Issue(p auth.Principal) (string, time.Time, error) {
	args := m.Called(p)
	return args.String(0), args.Get(1).(time.Time), args.Error(2)
}

func (m *MockIssuer) IssueMFAChallenge(userID, tenantID string) (string, error) {
	args := m.Called(userID, tenantID)
	return args.String(0), args.Error(1)
}

func (m *MockIssuer) ParseMFAChallenge(raw string) (string, string, error) {
	args := m.Called(raw)
	return args.String(0), args.String(1), args.Error(2)
}

type MockSealer struct{ mock.Mock }

func (m *MockSealer) Seal(plain, aad []byte) ([]byte, error) {
	args := m.Called(plain, aad)
	return args.Get(0).([]byte), args.Error(1)
}

func (m *MockSealer) Open(sealed, aad []byte) ([]byte, error) {
	args := m.Called(sealed, aad)
	return args.Get(0).([]byte), args.Error(1)
}

var (
	_ Sessions     = (*MockSessions)(nil)
	_ AccessIssuer = (*MockIssuer)(nil)
	_ Sealer       = (*MockSealer)(nil)
)

type HandlerSuite struct {
	suite.Suite
	sessions *MockSessions
	tokens   *MockIssuer
	box      *MockSealer
	h        *Handler
}

func TestHandlerSuite(t *testing.T) {
	suite.Run(t, new(HandlerSuite))
}

func (s *HandlerSuite) SetupTest() {
	s.sessions, s.tokens, s.box = new(MockSessions), new(MockIssuer), new(MockSealer)
	base := httpx.Base{Log: slog.New(slog.NewTextHandler(io.Discard, nil))} // sin DB
	s.h = New(base, s.tokens, s.sessions, s.box, false)
}

func (s *HandlerSuite) TearDownTest() {
	s.sessions.AssertExpectations(s.T())
	s.tokens.AssertExpectations(s.T())
	s.box.AssertExpectations(s.T())
}

func (s *HandlerSuite) call(handler http.HandlerFunc, body any) *httptest.ResponseRecorder {
	b, err := json.Marshal(body)
	s.Require().NoError(err)
	req := httptest.NewRequest(http.MethodPost, "/", bytes.NewReader(b))
	req.Header.Set("Content-Type", "application/json")
	rec := httptest.NewRecorder()
	handler(rec, req)
	return rec
}

func errorOf(t *testing.T, rec *httptest.ResponseRecorder) string {
	var body struct {
		Error string `json:"error"`
	}
	require.NoError(t, json.Unmarshal(rec.Body.Bytes(), &body))
	return body.Error
}

func (s *HandlerSuite) TestLogoutRevokesTheSession() {
	s.sessions.On("Revoke", mock.Anything, "refresh-abc").Return(nil).Once()

	rec := s.call(s.h.logout, map[string]string{"refresh_token": "refresh-abc"})

	s.Equal(http.StatusNoContent, rec.Code)
}

func (s *HandlerSuite) TestLogoutStoreFailureDoesNotLeakDetails() {
	s.sessions.On("Revoke", mock.Anything, "refresh-abc").
		Return(errors.New("dial tcp 10.0.0.5:5432: connection refused")).Once()

	rec := s.call(s.h.logout, map[string]string{"refresh_token": "refresh-abc"})

	s.Equal(http.StatusInternalServerError, rec.Code)
	s.Equal("error interno", errorOf(s.T(), rec))
	s.NotContains(rec.Body.String(), "10.0.0.5", "la dirección interna no llega al cliente")
}

// La reutilización (ErrReused) también es 401, pero además registra un
// evento de seguridad en la base: esa ruta la cubre la prueba de integración
// TestRefreshRotatesAndDetectsReuse.
func (s *HandlerSuite) TestRefreshInvalidIs401WithoutTouchingTheDatabase() {
	s.sessions.On("Rotate", mock.Anything, "viejo").Return(session.Grant{}, session.ErrInvalid).Once()

	rec := s.call(s.h.refresh, map[string]string{"refresh_token": "viejo"})

	s.Equal(http.StatusUnauthorized, rec.Code)
	s.sessions.AssertNotCalled(s.T(), "Start", mock.Anything, mock.Anything, mock.Anything)
}

// Un error de la base al rotar es un 500, no un 401: el cliente no debe
// cerrar la sesión por una falla transitoria.
func (s *HandlerSuite) TestRefreshDatabaseErrorIs500() {
	s.sessions.On("Rotate", mock.Anything, "vigente").Return(session.Grant{}, errors.New("deadlock")).Once()

	rec := s.call(s.h.refresh, map[string]string{"refresh_token": "vigente"})

	s.Equal(http.StatusInternalServerError, rec.Code)
}

func (s *HandlerSuite) TestMFALoginRejectsExpiredChallengeBeforeTouchingData() {
	s.tokens.On("ParseMFAChallenge", "token-vencido").Return("", "", errors.New("token is expired")).Once()

	rec := s.call(s.h.mfaLogin, map[string]string{"mfa_token": "token-vencido", "code": "123456"})

	s.Equal(http.StatusUnauthorized, rec.Code)
	s.Equal("la verificación venció; vuelve a iniciar sesión", errorOf(s.T(), rec))
	s.sessions.AssertNotCalled(s.T(), "Start", mock.Anything, mock.Anything, mock.Anything)
}

func (s *HandlerSuite) TestSignupDisabledNeverCreatesAnything() {
	rec := s.call(s.h.signup, map[string]any{"company": "X", "name": "Y", "email": "y@x.co", "password": "tornillo-azul-77",
		"accept_terms": true, "accept_privacy": true})

	s.Equal(http.StatusForbidden, rec.Code)
	s.sessions.AssertNotCalled(s.T(), "Start", mock.Anything, mock.Anything, mock.Anything)
}

// Prueba de tabla independiente de la suite.
func TestMFARequired(t *testing.T) {
	tests := []struct {
		role    auth.Role
		require bool
		want    bool
	}{
		{auth.RoleOwner, true, true},
		{auth.RoleAdmin, true, true},
		{auth.RoleSales, true, false},
		{auth.RoleViewer, true, false},
		{auth.RoleOwner, false, false},
	}
	for _, tt := range tests {
		assert.Equal(t, tt.want, MFARequired(tt.role, tt.require), "rol %s, política %v", tt.role, tt.require)
	}
}
