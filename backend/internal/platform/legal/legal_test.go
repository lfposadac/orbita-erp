package legal

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

const frontendLegal = "../../../../frontend/src/legal"

// La versión que acepta la persona en la web debe ser la que la API registra.
func TestVersionMatchesFrontend(t *testing.T) {
	b, err := os.ReadFile(filepath.Join(frontendLegal, "version.ts"))
	if os.IsNotExist(err) {
		t.Skip("frontend no disponible en este árbol")
	}
	require.NoError(t, err)
	assert.Equal(t, TermsVersion, PrivacyVersion, "términos y privacidad comparten versión")
	assert.Contains(t, string(b), `LEGAL_VERSION = '`+TermsVersion+`'`)

	for _, lang := range []string{"es", "en"} {
		for _, doc := range []string{"privacidad", "terminos", "reembolsos", "cookies"} {
			assert.FileExists(t, filepath.Join(frontendLegal, lang, doc+".md"))
		}
	}
}

func TestKindsHaveCurrentVersions(t *testing.T) {
	assert.Equal(t, map[string]string{"terms": TermsVersion, "privacy": PrivacyVersion}, Kinds)
}
