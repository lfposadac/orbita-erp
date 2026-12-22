package llm

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
	"strings"
	"sync/atomic"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// provider simula un proveedor compatible con OpenAI. rounds[i] es la respuesta
// a la i-ésima llamada; cada una es una lista de fragmentos SSE (sin "data: ").
func provider(t *testing.T, rounds ...[]string) (*httptest.Server, *atomic.Int32, *[]chatRequest) {
	t.Helper()
	var n atomic.Int32
	var reqs []chatRequest
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		var req chatRequest
		require.NoError(t, json.NewDecoder(r.Body).Decode(&req))
		reqs = append(reqs, req)
		i := int(n.Add(1)) - 1
		require.Less(t, i, len(rounds), "llamada de más al proveedor")
		w.Header().Set("Content-Type", "text/event-stream")
		for _, c := range rounds[i] {
			fmt.Fprintf(w, "data: %s\n\n", c)
			w.(http.Flusher).Flush()
		}
		fmt.Fprint(w, "data: [DONE]\n\n")
	}))
	t.Cleanup(srv.Close)
	return srv, &n, &reqs
}

func text(s string) string {
	b, _ := json.Marshal(s)
	return fmt.Sprintf(`{"choices":[{"delta":{"content":%s}}]}`, b)
}

const usageChunk = `{"choices":[],"usage":{"prompt_tokens":100,"completion_tokens":20,"total_tokens":120}}`

func echoTool(calls *[]string) Tool {
	return Tool{Name: "ventas", Run: func(_ context.Context, args json.RawMessage) (any, error) {
		*calls = append(*calls, string(args))
		return map[string]int{"total": 42}, nil
	}}
}

func TestRunStreamsTextAndAddsUsage(t *testing.T) {
	srv, _, reqs := provider(t, []string{text("Hola"), text(", "), text("mundo."), usageChunk})
	c := NewClient(srv.URL, "k", "m", time.Second)

	var deltas []string
	res, err := c.Run(context.Background(), []Message{{Role: "user", Content: "hola"}}, nil, func(e Event) { deltas = append(deltas, e.Delta) })

	require.NoError(t, err)
	assert.Equal(t, "Hola, mundo.", res.Answer)
	assert.Equal(t, []string{"Hola", ", ", "mundo."}, deltas)
	assert.Equal(t, Usage{PromptTokens: 100, CompletionTokens: 20, TotalTokens: 120}, res.Usage)
	assert.Equal(t, 1, res.Rounds)
	require.Len(t, *reqs, 1)
	assert.True(t, (*reqs)[0].Stream)
	require.NotNil(t, (*reqs)[0].StreamOptions)
	assert.True(t, (*reqs)[0].StreamOptions.IncludeUsage)
}

func TestRunJoinsToolCallFragmentsByIndex(t *testing.T) {
	// El proveedor parte el nombre y los argumentos en varios fragmentos y
	// mezcla dos llamadas; además escribe un borrador antes de pedir herramientas.
	round1 := []string{
		text("Déjame revisar…"),
		`{"choices":[{"delta":{"tool_calls":[{"index":0,"id":"a","type":"function","function":{"name":"ven","arguments":"{\"desde\":"}}]}}]}`,
		`{"choices":[{"delta":{"tool_calls":[{"index":1,"id":"b","type":"function","function":{"name":"desconocida","arguments":"{}"}}]}}]}`,
		`{"choices":[{"delta":{"tool_calls":[{"index":0,"function":{"name":"tas","arguments":"\"2026-12-01\"}"}}]}}]}`,
		usageChunk,
	}
	round2 := []string{text("Vendiste 42."), usageChunk}
	srv, _, reqs := provider(t, round1, round2)
	c := NewClient(srv.URL, "", "m", time.Second)

	var calls []string
	var events []Event
	res, err := c.Run(context.Background(), []Message{{Role: "user", Content: "¿cuánto vendí?"}}, []Tool{echoTool(&calls)}, func(e Event) { events = append(events, e) })

	require.NoError(t, err)
	assert.Equal(t, "Vendiste 42.", res.Answer)
	assert.Equal(t, []string{`{"desde":"2026-12-01"}`}, calls)
	require.Len(t, res.Steps, 2)
	assert.Equal(t, "ventas", res.Steps[0].Tool)
	assert.True(t, res.Steps[0].OK)
	assert.Equal(t, "desconocida", res.Steps[1].Tool)
	assert.False(t, res.Steps[1].OK)
	assert.Equal(t, 240, res.Usage.TotalTokens, "suma las dos rondas")
	assert.Equal(t, 2, res.Rounds)

	// Borrador → descartado → dos herramientas → respuesta.
	require.Len(t, events, 5)
	assert.Equal(t, "Déjame revisar…", events[0].Delta)
	assert.True(t, events[1].Reset)
	assert.Equal(t, "ventas", events[2].Step.Tool)
	assert.Equal(t, "desconocida", events[3].Step.Tool)
	assert.Equal(t, "Vendiste 42.", events[4].Delta)

	// La segunda ronda le devuelve al modelo el resultado de cada herramienta.
	second := (*reqs)[1].Messages
	require.Len(t, second, 4)
	assert.Equal(t, "assistant", second[1].Role)
	assert.Equal(t, "tool", second[2].Role)
	assert.Equal(t, "a", second[2].ToolCallID)
	assert.JSONEq(t, `{"total":42}`, second[2].Content)
	assert.JSONEq(t, `{"error":"herramienta desconocida"}`, second[3].Content)
}

func TestRunAcceptsProvidersWithoutStreaming(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		fmt.Fprint(w, `{"choices":[{"message":{"role":"assistant","content":"Listo."}}],"usage":{"prompt_tokens":5,"completion_tokens":2,"total_tokens":7}}`)
	}))
	defer srv.Close()

	var deltas []string
	res, err := NewClient(srv.URL, "", "m", time.Second).Run(context.Background(), nil, nil, func(e Event) { deltas = append(deltas, e.Delta) })

	require.NoError(t, err)
	assert.Equal(t, "Listo.", res.Answer)
	assert.Equal(t, []string{"Listo."}, deltas)
	assert.Equal(t, 7, res.Usage.TotalTokens)
}

func TestRunProviderErrors(t *testing.T) {
	cases := []struct {
		name    string
		handler http.HandlerFunc
		want    string
	}{
		{"HTTP con error JSON", func(w http.ResponseWriter, _ *http.Request) {
			w.WriteHeader(http.StatusUnauthorized)
			fmt.Fprint(w, `{"error":{"message":"invalid api key sk-123"}}`)
		}, "invalid api key"},
		{"error dentro del stream", func(w http.ResponseWriter, _ *http.Request) {
			w.Header().Set("Content-Type", "text/event-stream")
			fmt.Fprint(w, "data: {\"error\":{\"message\":\"overloaded\"}}\n\n")
		}, "overloaded"},
		{"stream vacío", func(w http.ResponseWriter, _ *http.Request) {
			w.Header().Set("Content-Type", "text/event-stream")
		}, "no devolvió respuesta"},
		{"fragmento roto", func(w http.ResponseWriter, _ *http.Request) {
			w.Header().Set("Content-Type", "text/event-stream")
			fmt.Fprint(w, "data: {no es json\n\n")
		}, "fragmento inválido"},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			srv := httptest.NewServer(tc.handler)
			defer srv.Close()
			_, err := NewClient(srv.URL, "", "m", time.Second).Run(context.Background(), nil, nil, nil)
			require.Error(t, err)
			assert.Contains(t, err.Error(), tc.want)
		})
	}
}

func TestRunGivesUpAfterMaxRounds(t *testing.T) {
	loop := []string{`{"choices":[{"delta":{"tool_calls":[{"index":0,"id":"x","function":{"name":"ventas","arguments":"{}"}}]}}]}`}
	rounds := make([][]string, maxRounds)
	for i := range rounds {
		rounds[i] = loop
	}
	srv, n, _ := provider(t, rounds...)
	var calls []string
	res, err := NewClient(srv.URL, "", "m", time.Second).Run(context.Background(), nil, []Tool{echoTool(&calls)}, nil)
	require.ErrorIs(t, err, ErrNoAnswer)
	assert.EqualValues(t, maxRounds, n.Load())
	assert.Len(t, res.Steps, maxRounds)
}

func TestRunTruncatesLargeToolResults(t *testing.T) {
	big := Tool{Name: "ventas", Run: func(context.Context, json.RawMessage) (any, error) { return strings.Repeat("x", 30000), nil }}
	round1 := []string{`{"choices":[{"delta":{"tool_calls":[{"index":0,"id":"x","function":{"name":"ventas","arguments":""}}]}}]}`}
	srv, _, reqs := provider(t, round1, []string{text("ok")})
	_, err := NewClient(srv.URL, "", "m", time.Second).Run(context.Background(), nil, []Tool{big}, nil)
	require.NoError(t, err)
	tool := (*reqs)[1].Messages[1]
	assert.LessOrEqual(t, len(tool.Content), 24100)
	assert.True(t, strings.HasSuffix(tool.Content, "(truncado)"))
}
