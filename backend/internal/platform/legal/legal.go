// Package legal fija la versión vigente de los documentos que una persona
// acepta (términos y política de tratamiento de datos). La versión es la fecha
// de publicación y debe coincidir con la de frontend/src/legal/*.md: al cambiar
// un documento de forma sustancial se sube aquí y la API vuelve a pedir la
// aceptación a cada usuario (Decreto 1074 de 2015, art. 2.2.2.25.3.1).
package legal

const (
	TermsVersion   = "2026-12-21"
	PrivacyVersion = "2026-12-21"
)

// Kinds son los consentimientos que se registran, con su versión vigente.
var Kinds = map[string]string{
	"terms":   TermsVersion,
	"privacy": PrivacyVersion,
}
