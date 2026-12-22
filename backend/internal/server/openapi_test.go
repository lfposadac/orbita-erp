package server_test

// El contrato de la API vive en docs/openapi.yaml y de él salen los tipos de la
// web y de la app (@orbita/api-client). Esta prueba falla si el router de Go y
// la especificación dejan de coincidir: una ruta sin documentar, una
// documentada que ya no existe o un método distinto.

import (
	"log/slog"
	"net/http"
	"os"
	"path/filepath"
	"regexp"
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/go-chi/chi/v5"
	"github.com/stretchr/testify/require"
	"go.yaml.in/yaml/v3"

	"orbita/internal/platform/config"
	"orbita/internal/server"
)

const specPath = "../../../docs/openapi.yaml"

type openAPISpec struct {
	OpenAPI string `yaml:"openapi"`
	Servers []struct {
		URL string `yaml:"url"`
	} `yaml:"servers"`
	Paths map[string]map[string]yaml.Node `yaml:"paths"`
}

var httpMethods = []string{"get", "post", "put", "patch", "delete"}

// chiParam convierte {id:[0-9]+} o {id} de chi a {id} de OpenAPI.
var chiParam = regexp.MustCompile(`\{([a-zA-Z_]+)(:[^}]*)?\}`)

func TestOpenAPIMatchesRoutes(t *testing.T) {
	raw, err := os.ReadFile(filepath.Clean(specPath))
	require.NoError(t, err)
	var spec openAPISpec
	require.NoError(t, yaml.Unmarshal(raw, &spec))
	require.True(t, strings.HasPrefix(spec.OpenAPI, "3.1"), "la especificación es OpenAPI 3.1")
	require.Len(t, spec.Servers, 1)
	prefix := spec.Servers[0].URL // las rutas del documento van sin el prefijo /api

	documented := map[string]bool{}
	for path, item := range spec.Paths {
		for method := range item {
			if slices.Contains(httpMethods, method) {
				documented[strings.ToUpper(method)+" "+prefix+path] = true
			}
		}
	}

	// La IA encendida y el modo demo no agregan rutas, pero se activan para que
	// la prueba cubra el router completo si algún día lo hicieran.
	cfg := config.Config{
		JWTSecret: []byte(strings.Repeat("k", 40)), DataKey: []byte(strings.Repeat("d", 40)),
		AccessTTL: 15 * time.Minute, RefreshTTL: time.Hour, SessionMax: 24 * time.Hour,
		DemoMode: true, AIBaseURL: "http://127.0.0.1:1", AIModel: "fake", AITimeout: time.Second,
	}
	h := server.New(cfg, nil, slog.New(slog.DiscardHandler)).Handler()
	routes, ok := h.(chi.Routes)
	require.True(t, ok, "el handler raíz es un router chi")

	mounted := map[string]bool{}
	require.NoError(t, chi.Walk(routes, func(method, route string, _ http.Handler, _ ...func(http.Handler) http.Handler) error {
		mounted[method+" "+chiParam.ReplaceAllString(route, "{$1}")] = true
		return nil
	}))

	var missing, stale []string
	for op := range mounted {
		if !documented[op] {
			missing = append(missing, op)
		}
	}
	for op := range documented {
		if !mounted[op] {
			stale = append(stale, op)
		}
	}
	slices.Sort(missing)
	slices.Sort(stale)
	require.Empty(t, missing, "rutas de Go sin documentar en docs/openapi.yaml")
	require.Empty(t, stale, "rutas de docs/openapi.yaml que Go no expone")
	require.NotEmpty(t, mounted)
}
