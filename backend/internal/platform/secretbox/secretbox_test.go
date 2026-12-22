package secretbox

import (
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"github.com/stretchr/testify/suite"
)

type BoxSuite struct {
	suite.Suite
	box *Box
}

func TestBoxSuite(t *testing.T) { suite.Run(t, new(BoxSuite)) }

func (s *BoxSuite) SetupTest() {
	b, err := New([]byte(strings.Repeat("k", 32)))
	s.Require().NoError(err)
	s.box = b
}

func (s *BoxSuite) TestRoundTrip() {
	sealed, err := s.box.Seal([]byte("JBSWY3DPEHPK3PXP"), []byte("user-1"))
	s.Require().NoError(err)
	got, err := s.box.Open(sealed, []byte("user-1"))
	s.Require().NoError(err)
	s.Equal("JBSWY3DPEHPK3PXP", string(got))
}

func (s *BoxSuite) TestOtherRowCannotOpen() {
	sealed, err := s.box.Seal([]byte("secreto"), []byte("user-1"))
	s.Require().NoError(err)
	_, err = s.box.Open(sealed, []byte("user-2"))
	s.Error(err, "copiar el secreto cifrado a otro usuario no sirve (AAD)")
}

func (s *BoxSuite) TestTamperingIsDetected() {
	sealed, err := s.box.Seal([]byte("secreto"), nil)
	s.Require().NoError(err)
	sealed[len(sealed)-1] ^= 1
	_, err = s.box.Open(sealed, nil)
	s.Error(err)
}

func (s *BoxSuite) TestOtherKeyCannotOpen() {
	other, err := New([]byte(strings.Repeat("x", 32)))
	s.Require().NoError(err)
	sealed, err := s.box.Seal([]byte("dato"), nil)
	s.Require().NoError(err)
	_, err = other.Open(sealed, nil)
	s.Error(err)
}

func (s *BoxSuite) TestNonceIsUniquePerSeal() {
	a, err := s.box.Seal([]byte("dato"), nil)
	s.Require().NoError(err)
	b, err := s.box.Seal([]byte("dato"), nil)
	s.Require().NoError(err)
	s.NotEqual(a, b)
}

func TestNewRequiresLongKey(t *testing.T) {
	_, err := New([]byte("corta"))
	require.Error(t, err)
	assert.NotPanics(t, func() { _, _ = New(nil) })
}
