package session

import (
	"context"
	"errors"
	"testing"
	"time"

	"github.com/stretchr/testify/mock"
	"github.com/stretchr/testify/suite"
)

// ManagerSuite prueba Manager aislado de la base con MockStore y MockTx.
type ManagerSuite struct {
	suite.Suite
	store *MockStore
	tx    *MockTx
	now   time.Time
	m     *Manager
	ctx   context.Context
}

func TestManagerSuite(t *testing.T) {
	suite.Run(t, new(ManagerSuite))
}

func (s *ManagerSuite) SetupTest() {
	s.store, s.tx = new(MockStore), new(MockTx)
	s.now = time.Date(2026, 12, 22, 10, 0, 0, 0, time.UTC)
	s.ctx = context.Background()
	s.m = NewManager(s.store, Config{RefreshTTL: 24 * time.Hour, MaxLifetime: 7 * 24 * time.Hour}, func() time.Time { return s.now })
}

func (s *ManagerSuite) TearDownTest() {
	s.store.AssertExpectations(s.T())
	s.tx.AssertExpectations(s.T())
}

// rawToken devuelve un refresh token con formato válido y su hash.
func (s *ManagerSuite) rawToken() (string, []byte) {
	raw, hash, err := newSecret()
	s.Require().NoError(err)
	return raw, hash
}

func (s *ManagerSuite) TestStartInsertsTokenWithFamilyLifetime() {
	s.store.On("Insert", s.ctx, mock.MatchedBy(func(t Token) bool {
		return t.UserID == "u1" && t.TenantID == "t1" && len(t.Hash) == 32 &&
			t.ExpiresAt.Equal(s.now.Add(24*time.Hour)) && t.FamilyExpiresAt.Equal(s.now.Add(7*24*time.Hour))
	})).Return(nil).Once()

	g, err := s.m.Start(s.ctx, "u1", "t1")

	s.Require().NoError(err)
	s.Len(g.Refresh, 43, "32 bytes en base64url")
	s.Equal("u1", g.UserID)
	s.NotEmpty(g.FamilyID)
}

func (s *ManagerSuite) TestStartPropagatesStoreError() {
	dbErr := errors.New("conexión perdida")
	s.store.On("Insert", s.ctx, mock.Anything).Return(dbErr).Once()

	_, err := s.m.Start(s.ctx, "u1", "t1")

	s.ErrorIs(err, dbErr)
}

func (s *ManagerSuite) TestRotateIssuesNewTokenInSameFamily() {
	raw, hash := s.rawToken()
	old := Token{ID: "tok-1", FamilyID: "fam-1", UserID: "u1", TenantID: "t1", Hash: hash,
		ExpiresAt: s.now.Add(time.Hour), FamilyExpiresAt: s.now.Add(10 * time.Hour)}
	s.store.On("InTx", s.ctx).Return(nil, s.tx).Once()
	s.tx.On("LockByHash", s.ctx, hash).Return(old, nil).Once()
	s.tx.On("MarkUsed", s.ctx, "tok-1", s.now).Return(nil).Once()
	s.tx.On("Insert", s.ctx, mock.MatchedBy(func(t Token) bool {
		// Misma familia, otro secreto y sin pasar la vida máxima de la familia.
		return t.FamilyID == "fam-1" && string(t.Hash) != string(hash) && t.ExpiresAt.Equal(old.FamilyExpiresAt)
	})).Return(nil).Once()

	g, err := s.m.Rotate(s.ctx, raw)

	s.Require().NoError(err)
	s.Equal("fam-1", g.FamilyID)
	s.NotEqual(raw, g.Refresh)
	s.tx.AssertNotCalled(s.T(), "RevokeFamily", mock.Anything, mock.Anything, mock.Anything)
}

// Detección de reutilización (RFC 9700): un token ya rotado revoca toda la
// familia, no emite nada nuevo y devuelve de quién era para auditarlo.
func (s *ManagerSuite) TestRotateReusedTokenRevokesWholeFamily() {
	raw, hash := s.rawToken()
	used := s.now.Add(-time.Minute)
	s.store.On("InTx", s.ctx).Return(nil, s.tx).Once()
	s.tx.On("LockByHash", s.ctx, hash).Return(Token{ID: "tok-1", FamilyID: "fam-1", UserID: "u1", TenantID: "t1",
		UsedAt: &used, ExpiresAt: s.now.Add(time.Hour), FamilyExpiresAt: s.now.Add(time.Hour)}, nil).Once()
	s.tx.On("RevokeFamily", s.ctx, "fam-1", s.now).Return(nil).Once()

	g, err := s.m.Rotate(s.ctx, raw)

	s.ErrorIs(err, ErrReused)
	s.Equal("u1", g.UserID)
	s.Equal("t1", g.TenantID)
	s.Empty(g.Refresh, "no se entrega un token nuevo")
	s.tx.AssertNotCalled(s.T(), "MarkUsed", mock.Anything, mock.Anything, mock.Anything)
	s.tx.AssertNotCalled(s.T(), "Insert", mock.Anything, mock.Anything)
}

func (s *ManagerSuite) TestRotateRejectsWithoutTouchingTheStore() {
	for _, raw := range []string{"", "corto", "no-es-base64-*************************************"} {
		_, err := s.m.Rotate(s.ctx, raw)
		s.ErrorIs(err, ErrInvalid, "token %q", raw)
	}
	s.store.AssertNotCalled(s.T(), "InTx", mock.Anything)
}

func (s *ManagerSuite) TestRotateInvalidCases() {
	revoked := s.now.Add(-time.Minute)
	cases := map[string]struct {
		token Token
		err   error
	}{
		"desconocido":     {Token{}, ErrNotFound},
		"revocado":        {Token{ID: "t", RevokedAt: &revoked, ExpiresAt: s.now.Add(time.Hour), FamilyExpiresAt: s.now.Add(time.Hour)}, nil},
		"vencido":         {Token{ID: "t", ExpiresAt: s.now, FamilyExpiresAt: s.now.Add(time.Hour)}, nil},
		"familia vencida": {Token{ID: "t", ExpiresAt: s.now.Add(time.Hour), FamilyExpiresAt: s.now}, nil},
	}
	for name, tc := range cases {
		s.Run(name, func() {
			s.SetupTest()
			raw, hash := s.rawToken()
			s.store.On("InTx", s.ctx).Return(nil, s.tx).Once()
			s.tx.On("LockByHash", s.ctx, hash).Return(tc.token, tc.err).Once()

			_, err := s.m.Rotate(s.ctx, raw)

			s.ErrorIs(err, ErrInvalid)
			s.tx.AssertNotCalled(s.T(), "MarkUsed", mock.Anything, mock.Anything, mock.Anything)
			s.tx.AssertNotCalled(s.T(), "Insert", mock.Anything, mock.Anything)
		})
	}
}

// Un fallo de la base no debe disfrazarse de «sesión inválida»: el cliente
// cerraría sesión por un error transitorio.
func (s *ManagerSuite) TestRotateDatabaseErrorIsNotReportedAsInvalid() {
	raw, hash := s.rawToken()
	dbErr := errors.New("deadlock detected")
	s.store.On("InTx", s.ctx).Return(nil, s.tx).Once()
	s.tx.On("LockByHash", s.ctx, hash).Return(Token{ID: "tok-1", FamilyID: "fam-1",
		ExpiresAt: s.now.Add(time.Hour), FamilyExpiresAt: s.now.Add(time.Hour)}, nil).Once()
	s.tx.On("MarkUsed", s.ctx, "tok-1", s.now).Return(dbErr).Once()

	_, err := s.m.Rotate(s.ctx, raw)

	s.ErrorIs(err, dbErr)
	s.NotErrorIs(err, ErrInvalid)
	s.tx.AssertNotCalled(s.T(), "Insert", mock.Anything, mock.Anything)
}

func (s *ManagerSuite) TestRotateLockErrorIsPropagated() {
	raw, hash := s.rawToken()
	dbErr := errors.New("connection reset by peer")
	s.store.On("InTx", s.ctx).Return(nil, s.tx).Once()
	s.tx.On("LockByHash", s.ctx, hash).Return(Token{}, dbErr).Once()

	_, err := s.m.Rotate(s.ctx, raw)

	s.ErrorIs(err, dbErr)
	s.NotErrorIs(err, ErrInvalid, "antes cualquier error de la base se reportaba como sesión inválida")
}

func (s *ManagerSuite) TestRevokeAndRevokeUserUseTheClock() {
	raw, hash := s.rawToken()
	s.store.On("RevokeByHash", s.ctx, hash, s.now).Return(nil).Once()
	s.store.On("RevokeUser", s.ctx, "u1", "fam-actual", s.now).Return(int64(3), nil).Once()

	s.NoError(s.m.Revoke(s.ctx, raw))
	n, err := s.m.RevokeUser(s.ctx, "u1", "fam-actual")
	s.NoError(err)
	s.Equal(int64(3), n)

	s.NoError(s.m.Revoke(s.ctx, "basura"), "logout con un token malformado es idempotente y no toca la base")
}

func (s *ManagerSuite) TestActiveIsFalseOnStoreError() {
	s.store.On("FamilyActive", s.ctx, "fam-1", s.now).Return(true, errors.New("timeout")).Once()
	s.False(s.m.Active(s.ctx, "fam-1"), "ante la duda, la sesión no se considera activa (fallo cerrado)")
}
