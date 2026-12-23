package llm

import (
	"strings"
	"testing"
)

// FuzzReadStream: cualquier cosa que mande un proveedor (o alguien en medio)
// se lee sin entrar en pánico, y si se acepta, cada llamada a herramienta
// queda con un ID y el texto emitido coincide con el contenido final.
func FuzzReadStream(f *testing.F) {
	f.Add("data: {\"choices\":[{\"delta\":{\"content\":\"hola\"}}]}\n\ndata: [DONE]\n\n")
	f.Add("data: {\"choices\":[{\"delta\":{\"tool_calls\":[{\"index\":3,\"function\":{\"name\":\"x\",\"arguments\":\"{\"}}]}}]}\n\n")
	f.Add("data: {\"choices\":[{\"delta\":{\"tool_calls\":[{\"index\":-1,\"id\":\"a\"}]}}]}\n\n")
	f.Add(": comentario\nevent: ping\ndata:\n\n")
	f.Add("data: {\"error\":{\"message\":\"overloaded\"}}\n\n")
	f.Add("data: " + strings.Repeat("x", 70_000) + "\n\n")
	f.Fuzz(func(t *testing.T, body string) {
		var streamed strings.Builder
		msg, _, err := readStream(strings.NewReader(body), func(d string) { streamed.WriteString(d) })
		if err != nil {
			return
		}
		if streamed.String() != msg.Content {
			t.Fatalf("texto emitido %q distinto del contenido %q", streamed.String(), msg.Content)
		}
		for _, c := range msg.ToolCalls {
			if c.ID == "" || c.Type != "function" {
				t.Fatalf("llamada a herramienta incompleta: %+v", c)
			}
		}
	})
}
