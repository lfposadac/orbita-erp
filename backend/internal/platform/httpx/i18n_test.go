package httpx

import (
	"go/ast"
	"go/parser"
	"go/token"
	"io/fs"
	"path/filepath"
	"strconv"
	"strings"
	"testing"
)

func TestPickLanguage(t *testing.T) {
	cases := map[string]string{
		"":                                 LangES,
		"en-US,en;q=0.9":                   LangEN,
		"es-CO,es;q=0.9,en;q=0.8":          LangES,
		"fr-FR,fr;q=0.9,en;q=0.7,es;q=0.6": LangEN,
		"de":                               LangES,
		"en;q=0.2, es;q=0.9":               LangES,
		"EN-gb":                            LangEN,
	}
	for header, want := range cases {
		if got := PickLanguage(header); got != want {
			t.Errorf("PickLanguage(%q) = %q, quería %q", header, got, want)
		}
	}
}

func TestTranslateDynamicMessages(t *testing.T) {
	cases := map[string]string{
		"línea 3: falta la descripción":                           "line 3: missing description",
		"línea 2: el producto LAP-15 está inactivo":               "line 2: product LAP-15 is inactive",
		"el pago supera el saldo pendiente (1000.00)":             "the payment exceeds the outstanding balance (1000.00)",
		"stock insuficiente: A (disponible 1.00, requerido 2.00)": "insufficient stock: A (available 1.00, required 2.00)",
		"fecha de vencimiento inválida (AAAA-MM-DD)":              "invalid due date (YYYY-MM-DD)",
		"cliente no existe":                                       "customer does not exist",
		"no se puede pasar de draft a paid":                       "cannot change from draft to paid",
	}
	for in, want := range cases {
		if got := Translate(LangEN, in); got != want {
			t.Errorf("Translate(%q) = %q, quería %q", in, got, want)
		}
	}
	if Translate(LangES, "no encontrado") != "no encontrado" {
		t.Error("en español el mensaje no debe cambiar")
	}
}

// TestEveryUserMessageHasEnglish recorre el código y exige traducción para
// cada mensaje literal que llega al usuario por Error() o Errf(). Así un
// mensaje nuevo sin traducir rompe la CI en lugar de llegar en español a
// quien usa la app en inglés.
func TestEveryUserMessageHasEnglish(t *testing.T) {
	root := filepath.Join("..", "..")
	fset := token.NewFileSet()
	checked := 0
	err := filepath.WalkDir(root, func(path string, d fs.DirEntry, err error) error {
		if err != nil || d.IsDir() || !strings.HasSuffix(path, ".go") || strings.HasSuffix(path, "_test.go") {
			return err
		}
		f, err := parser.ParseFile(fset, path, nil, 0)
		if err != nil {
			return err
		}
		ast.Inspect(f, func(n ast.Node) bool {
			call, ok := n.(*ast.CallExpr)
			if !ok || len(call.Args) == 0 {
				return true
			}
			name := ""
			switch fn := call.Fun.(type) {
			case *ast.SelectorExpr:
				name = fn.Sel.Name
			case *ast.Ident:
				name = fn.Name
			}
			if name != "Error" && name != "Errf" && name != "ErrorCode" {
				return true
			}
			lit, ok := call.Args[len(call.Args)-1].(*ast.BasicLit)
			if !ok || lit.Kind != token.STRING {
				return true
			}
			msg, _ := strconv.Unquote(lit.Value)
			checked++
			if Translate(LangEN, msg) == msg {
				t.Errorf("%s: falta traducción al inglés de %q", fset.Position(lit.Pos()), msg)
			}
			return true
		})
		return nil
	})
	if err != nil {
		t.Fatal(err)
	}
	if checked < 30 {
		t.Fatalf("solo se revisaron %d mensajes; ¿cambió la ruta del código?", checked)
	}
}
