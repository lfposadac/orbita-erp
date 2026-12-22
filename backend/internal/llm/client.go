// Package llm implementa un cliente mínimo para cualquier API compatible con
// OpenAI Chat Completions (Ollama, OpenAI, Groq, OpenRouter, DeepSeek, Mistral,
// vLLM, LM Studio, Together…). No depende de ningún SDK ni proveedor concreto:
// cambiar de modelo es cambiar AI_BASE_URL y AI_MODEL.
//
// Las respuestas se piden en streaming (SSE) para mostrar el texto a medida que
// el modelo lo escribe. Si el proveedor ignora `stream` y responde el JSON
// completo, también se acepta.
package llm

import (
	"bufio"
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"mime"
	"net/http"
	"sort"
	"strings"
	"time"
)

type Message struct {
	Role       string     `json:"role"`
	Content    string     `json:"content"`
	ToolCalls  []ToolCall `json:"tool_calls,omitempty"`
	ToolCallID string     `json:"tool_call_id,omitempty"`
	Name       string     `json:"name,omitempty"`
}

type ToolCall struct {
	ID       string       `json:"id"`
	Type     string       `json:"type"`
	Function FunctionCall `json:"function"`
}

type FunctionCall struct {
	Name      string `json:"name"`
	Arguments string `json:"arguments"`
}

// Tool describe una función que el modelo puede pedir ejecutar.
// Run recibe los argumentos JSON crudos y devuelve un valor serializable.
type Tool struct {
	Name        string
	Description string
	Parameters  map[string]any
	Run         func(ctx context.Context, args json.RawMessage) (any, error)
}

// Step registra qué herramienta usó el modelo, para mostrarlo en la interfaz.
// La duración solo va a los logs.
type Step struct {
	Tool     string          `json:"tool"`
	Args     json.RawMessage `json:"args"`
	OK       bool            `json:"ok"`
	Duration time.Duration   `json:"-"`
}

// Usage suma los tokens que informó el proveedor en todas las rondas. Algunos
// proveedores no los informan en streaming: entonces quedan en cero.
type Usage struct {
	PromptTokens     int `json:"prompt_tokens"`
	CompletionTokens int `json:"completion_tokens"`
	TotalTokens      int `json:"total_tokens"`
}

func (u *Usage) add(o *Usage) {
	if o == nil {
		return
	}
	u.PromptTokens += o.PromptTokens
	u.CompletionTokens += o.CompletionTokens
	u.TotalTokens += o.TotalTokens
}

// Result es lo que devuelve una conversación completa.
type Result struct {
	Answer string
	Steps  []Step
	Usage  Usage
	Rounds int
}

// Event es lo que se emite mientras el modelo trabaja: un fragmento de texto
// (Delta), una herramienta ya ejecutada (Step) o Reset, que pide descartar el
// texto parcial porque el modelo terminó la ronda pidiendo herramientas (ese
// texto era un borrador, no la respuesta).
type Event struct {
	Delta string
	Step  *Step
	Reset bool
}

type Client struct {
	baseURL string
	apiKey  string
	model   string
	http    *http.Client
}

// NewClient: timeout limita cada llamada al proveedor (no la conversación entera).
func NewClient(baseURL, apiKey, model string, timeout time.Duration) *Client {
	return &Client{baseURL: strings.TrimRight(baseURL, "/"), apiKey: apiKey, model: model, http: &http.Client{Timeout: timeout}}
}

func (c *Client) Model() string { return c.model }

type toolSpec struct {
	Type     string `json:"type"`
	Function struct {
		Name        string         `json:"name"`
		Description string         `json:"description"`
		Parameters  map[string]any `json:"parameters"`
	} `json:"function"`
}

type chatRequest struct {
	Model         string         `json:"model"`
	Messages      []Message      `json:"messages"`
	Tools         []toolSpec     `json:"tools,omitempty"`
	Temperature   float64        `json:"temperature"`
	Stream        bool           `json:"stream"`
	StreamOptions *streamOptions `json:"stream_options,omitempty"`
}

type streamOptions struct {
	IncludeUsage bool `json:"include_usage"`
}

type apiError struct {
	Message string `json:"message"`
}

// Respuesta completa (sin streaming).
type chatResponse struct {
	Choices []struct {
		Message Message `json:"message"`
	} `json:"choices"`
	Usage *Usage    `json:"usage"`
	Error *apiError `json:"error"`
}

// Fragmento de una respuesta en streaming.
type chatChunk struct {
	Choices []struct {
		Delta struct {
			Content   string `json:"content"`
			ToolCalls []struct {
				Index    int    `json:"index"`
				ID       string `json:"id"`
				Type     string `json:"type"`
				Function struct {
					Name      string `json:"name"`
					Arguments string `json:"arguments"`
				} `json:"function"`
			} `json:"tool_calls"`
		} `json:"delta"`
	} `json:"choices"`
	Usage *Usage    `json:"usage"`
	Error *apiError `json:"error"`
}

const maxResponseBytes = 4 << 20

// complete pide una respuesta al modelo. onDelta recibe el texto a medida que
// llega; puede ser nil.
func (c *Client) complete(ctx context.Context, msgs []Message, tools []Tool, onDelta func(string)) (Message, *Usage, error) {
	req := chatRequest{Model: c.model, Messages: msgs, Temperature: 0.2, Stream: true, StreamOptions: &streamOptions{IncludeUsage: true}}
	for _, t := range tools {
		var spec toolSpec
		spec.Type = "function"
		spec.Function.Name, spec.Function.Description, spec.Function.Parameters = t.Name, t.Description, t.Parameters
		req.Tools = append(req.Tools, spec)
	}
	body, err := json.Marshal(req)
	if err != nil {
		return Message{}, nil, err
	}
	httpReq, err := http.NewRequestWithContext(ctx, http.MethodPost, c.baseURL+"/chat/completions", bytes.NewReader(body))
	if err != nil {
		return Message{}, nil, err
	}
	httpReq.Header.Set("Content-Type", "application/json")
	httpReq.Header.Set("Accept", "text/event-stream, application/json")
	if c.apiKey != "" {
		httpReq.Header.Set("Authorization", "Bearer "+c.apiKey)
	}
	resp, err := c.http.Do(httpReq)
	if err != nil {
		return Message{}, nil, fmt.Errorf("proveedor de IA no disponible: %w", err)
	}
	defer resp.Body.Close()
	limited := io.LimitReader(resp.Body, maxResponseBytes)

	mediaType, _, _ := mime.ParseMediaType(resp.Header.Get("Content-Type"))
	if resp.StatusCode < 400 && mediaType == "text/event-stream" {
		return readStream(limited, onDelta)
	}

	raw, err := io.ReadAll(limited)
	if err != nil {
		return Message{}, nil, err
	}
	var out chatResponse
	if err := json.Unmarshal(raw, &out); err != nil {
		return Message{}, nil, fmt.Errorf("respuesta inválida del proveedor (HTTP %d)", resp.StatusCode)
	}
	if resp.StatusCode >= 400 || out.Error != nil {
		msg := fmt.Sprintf("HTTP %d", resp.StatusCode)
		if out.Error != nil {
			msg = out.Error.Message
		}
		return Message{}, nil, fmt.Errorf("el proveedor de IA respondió con error: %s", msg)
	}
	if len(out.Choices) == 0 {
		return Message{}, nil, errors.New("el proveedor de IA no devolvió respuesta")
	}
	msg := out.Choices[0].Message
	if onDelta != nil && msg.Content != "" {
		onDelta(msg.Content)
	}
	return msg, out.Usage, nil
}

// readStream arma el mensaje a partir de los fragmentos SSE. Las llamadas a
// herramientas llegan por partes (nombre y argumentos troceados) y se juntan
// por índice.
func readStream(r io.Reader, onDelta func(string)) (Message, *Usage, error) {
	msg := Message{Role: "assistant"}
	var content strings.Builder
	calls := map[int]*ToolCall{}
	var usage *Usage

	sc := bufio.NewScanner(r)
	sc.Buffer(make([]byte, 0, 64<<10), 1<<20)
	done := false
	for sc.Scan() {
		line := sc.Text()
		data, ok := strings.CutPrefix(line, "data:")
		if !ok {
			continue // comentarios, "event:", líneas vacías
		}
		data = strings.TrimSpace(data)
		if data == "[DONE]" {
			done = true
			break
		}
		var ch chatChunk
		if err := json.Unmarshal([]byte(data), &ch); err != nil {
			return Message{}, nil, errors.New("fragmento inválido del proveedor de IA")
		}
		if ch.Error != nil {
			return Message{}, nil, fmt.Errorf("el proveedor de IA respondió con error: %s", ch.Error.Message)
		}
		if ch.Usage != nil {
			usage = ch.Usage
		}
		for _, choice := range ch.Choices {
			if d := choice.Delta.Content; d != "" {
				content.WriteString(d)
				if onDelta != nil {
					onDelta(d)
				}
			}
			for _, tc := range choice.Delta.ToolCalls {
				call := calls[tc.Index]
				if call == nil {
					call = &ToolCall{Type: "function"}
					calls[tc.Index] = call
				}
				if tc.ID != "" {
					call.ID = tc.ID
				}
				if tc.Function.Name != "" {
					call.Function.Name += tc.Function.Name
				}
				call.Function.Arguments += tc.Function.Arguments
			}
		}
	}
	if err := sc.Err(); err != nil {
		return Message{}, nil, fmt.Errorf("se cortó la respuesta del proveedor de IA: %w", err)
	}
	if !done && content.Len() == 0 && len(calls) == 0 {
		return Message{}, nil, errors.New("el proveedor de IA no devolvió respuesta")
	}
	msg.Content = content.String()
	idx := make([]int, 0, len(calls))
	for i := range calls {
		idx = append(idx, i)
	}
	sort.Ints(idx)
	for _, i := range idx {
		c := calls[i]
		if c.ID == "" {
			c.ID = fmt.Sprintf("call_%d", i)
		}
		msg.ToolCalls = append(msg.ToolCalls, *c)
	}
	return msg, usage, nil
}

const maxRounds = 6

// Run ejecuta el ciclo pregunta → llamadas a herramientas → respuesta final.
// emit (opcional) recibe el texto a medida que llega y cada herramienta usada.
func (c *Client) Run(ctx context.Context, msgs []Message, tools []Tool, emit func(Event)) (Result, error) {
	byName := map[string]Tool{}
	for _, t := range tools {
		byName[t.Name] = t
	}
	if emit == nil {
		emit = func(Event) {}
	}
	res := Result{Steps: []Step{}}
	for round := 0; round < maxRounds; round++ {
		res.Rounds++
		streamed := false
		reply, usage, err := c.complete(ctx, msgs, tools, func(d string) {
			streamed = true
			emit(Event{Delta: d})
		})
		res.Usage.add(usage)
		if err != nil {
			return res, err
		}
		if len(reply.ToolCalls) == 0 {
			res.Answer = strings.TrimSpace(reply.Content)
			return res, nil
		}
		if streamed {
			emit(Event{Reset: true})
		}
		reply.Role = "assistant"
		msgs = append(msgs, reply)
		for _, call := range reply.ToolCalls {
			step, content := runTool(ctx, byName, call)
			msgs = append(msgs, Message{Role: "tool", ToolCallID: call.ID, Name: call.Function.Name, Content: content})
			res.Steps = append(res.Steps, step)
			emit(Event{Step: &step})
		}
	}
	return res, ErrNoAnswer
}

func runTool(ctx context.Context, byName map[string]Tool, call ToolCall) (Step, string) {
	args := json.RawMessage(call.Function.Arguments)
	if len(bytes.TrimSpace(args)) == 0 || !json.Valid(args) {
		args = json.RawMessage(`{}`)
	}
	step := Step{Tool: call.Function.Name, Args: args}
	start := time.Now()
	var result any
	if t, ok := byName[call.Function.Name]; !ok {
		result = map[string]string{"error": "herramienta desconocida"}
	} else if v, err := t.Run(ctx, args); err != nil {
		result = map[string]string{"error": err.Error()}
	} else {
		result, step.OK = v, true
	}
	step.Duration = time.Since(start)
	b, err := json.Marshal(result)
	if err != nil {
		b = []byte(`{"error":"resultado no serializable"}`)
	}
	if len(b) > 24000 { // no saturar el contexto del modelo
		b = append(b[:24000], []byte(`…(truncado)`)...)
	}
	return step, string(b)
}

// ErrNoAnswer: el modelo agotó las rondas de herramientas sin responder.
var ErrNoAnswer = errors.New("el asistente no llegó a una respuesta; intenta con una pregunta más concreta")
