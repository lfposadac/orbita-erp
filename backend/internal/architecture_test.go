package internal_test

import (
	"go/parser"
	"go/token"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// Reglas del monolito modular, verificadas en cada `go test` en vez de vivir
// solo en la documentación:
//
//   - platform es la base: no conoce módulos, servidor ni IA.
//   - Un módulo solo importa platform y los módulos que tiene permitidos, en
//     una sola dirección (sin ciclos).
//   - Nadie importa server ni demo salvo los ejecutables.
var allowedModuleDeps = map[string][]string{
	"identity":   {},
	"crm":        {},
	"inventory":  {},
	"sales":      {"inventory"},      // MoveStock al confirmar pedidos
	"purchases":  {"inventory"},      // ReceiveStock al recibir mercancía
	"einvoicing": {},                 // lee facturas y contactos por SQL; no importa sales
	"reports":    {"crm"},            // lecturas de actividades
	"assistant":  {"crm", "reports"}, // consultas de solo lectura
}

const mod = "orbita/internal/"

// imports devuelve los paquetes de orbita/internal que importa el código (no
// las pruebas) de dir.
func imports(t *testing.T, dir string) []string {
	t.Helper()
	entries, err := os.ReadDir(dir)
	require.NoError(t, err)
	seen := map[string]bool{}
	for _, e := range entries {
		name := e.Name()
		if e.IsDir() || !strings.HasSuffix(name, ".go") || strings.HasSuffix(name, "_test.go") {
			continue
		}
		f, err := parser.ParseFile(token.NewFileSet(), filepath.Join(dir, name), nil, parser.ImportsOnly)
		require.NoError(t, err)
		for _, imp := range f.Imports {
			if p := strings.Trim(imp.Path.Value, `"`); strings.HasPrefix(p, mod) {
				seen[strings.TrimPrefix(p, mod)] = true
			}
		}
	}
	var out []string
	for p := range seen {
		out = append(out, p)
	}
	slices.Sort(out)
	return out
}

func subdirs(t *testing.T, dir string) []string {
	t.Helper()
	entries, err := os.ReadDir(dir)
	require.NoError(t, err)
	var out []string
	for _, e := range entries {
		if e.IsDir() {
			out = append(out, e.Name())
		}
	}
	return out
}

func TestModulesOnlyDependOnAllowedModules(t *testing.T) {
	modules := subdirs(t, "modules")
	require.ElementsMatch(t, keys(allowedModuleDeps), modules,
		"cada módulo debe declarar sus dependencias en allowedModuleDeps")

	for _, m := range modules {
		t.Run(m, func(t *testing.T) {
			for _, imp := range imports(t, filepath.Join("modules", m)) {
				switch {
				case strings.HasPrefix(imp, "platform/"):
				case imp == "llm":
					assert.Equal(t, "assistant", m, "solo el asistente habla con el modelo de IA")
				case strings.HasPrefix(imp, "modules/"):
					dep := strings.TrimPrefix(imp, "modules/")
					assert.Contains(t, allowedModuleDeps[m], dep, "%s no debe importar el módulo %s", m, dep)
				default:
					assert.Failf(t, "dependencia prohibida", "%s importa %s", m, imp)
				}
			}
		})
	}
}

func TestPlatformDoesNotDependOnUpperLayers(t *testing.T) {
	for _, p := range subdirs(t, "platform") {
		for _, imp := range imports(t, filepath.Join("platform", p)) {
			assert.True(t, strings.HasPrefix(imp, "platform/"), "platform/%s no debe importar %s", p, imp)
		}
	}
	for _, imp := range imports(t, "llm") {
		assert.True(t, strings.HasPrefix(imp, "platform/"), "llm no debe importar %s", imp)
	}
}

func TestModuleGraphHasNoCycles(t *testing.T) {
	state := map[string]int{} // 0 sin visitar, 1 en el camino, 2 listo
	var visit func(m string, path []string)
	visit = func(m string, path []string) {
		switch state[m] {
		case 1:
			assert.Failf(t, "ciclo entre módulos", "%s → %s", strings.Join(path, " → "), m)
			return
		case 2:
			return
		}
		state[m] = 1
		for _, d := range allowedModuleDeps[m] {
			visit(d, append(path, m))
		}
		state[m] = 2
	}
	for m := range allowedModuleDeps {
		visit(m, nil)
	}
}

func keys(m map[string][]string) []string {
	out := make([]string, 0, len(m))
	for k := range m {
		out = append(out, k)
	}
	return out
}
