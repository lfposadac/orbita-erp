package legal

import (
	"os"
	"strings"
	"testing"
)

// La versión que acepta la persona en la web debe ser la que la API registra.
func TestVersionMatchesFrontend(t *testing.T) {
	b, err := os.ReadFile("../../../../frontend/src/legal/version.ts")
	if os.IsNotExist(err) {
		t.Skip("frontend no disponible en este árbol")
	}
	if err != nil {
		t.Fatal(err)
	}
	want := `LEGAL_VERSION = '` + TermsVersion + `'`
	if !strings.Contains(string(b), want) || TermsVersion != PrivacyVersion {
		t.Fatalf("frontend/src/legal/version.ts debe declarar %s (y términos y privacidad deben compartir versión)", want)
	}
	for _, lang := range []string{"es", "en"} {
		for _, doc := range []string{"privacidad", "terminos", "reembolsos", "cookies"} {
			if _, err := os.Stat("../../../../frontend/src/legal/" + lang + "/" + doc + ".md"); err != nil {
				t.Errorf("falta el documento %s/%s.md", lang, doc)
			}
		}
	}
}
