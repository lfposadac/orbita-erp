// Package llm implementa un cliente mínimo para cualquier API compatible con
// OpenAI Chat Completions (Ollama, OpenAI, Groq, OpenRouter, DeepSeek, Mistral,
// vLLM, LM Studio, Together…). No depende de ningún SDK ni proveedor concreto:
// cambiar de modelo es cambiar AI_BASE_URL y AI_MODEL.
package llm

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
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
	ID       string `json:"id"`
	Type     string `json:"type"`
	Function struct {
		Name      string `json:"name"`
		Arguments string `json:"arguments"`
	} `json:"function"`
}

// Tool describe una función que el modelo puede pedir ejecutar.
// Run recibe los argumentos JSON crudos y devuelve un valor serializable.
type Tool struct {
	Name        string
	Description string
	Parameters  map[string]any
	Run         func(ctx context.Context, args json.RawMessage) (any, error)
}

type Client struct {
	baseURL string
	apiKey  string
	model   string
	http    *http.Client
}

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
	Model       string     `json:"model"`
	Messages    []Message  `json:"messages"`
	Tools       []toolSpec `json:"tools,omitempty"`
	Temperature float64    `json:"temperature"`
	Stream      bool       `json:"stream"`
}

type chatResponse struct {
	Choices []struct {
		Message      Message `json:"message"`
		FinishReason string  `json:"finish_reason"`
	} `json:"choices"`
	Error *struct {
		Message string `json:"message"`
	} `json:"error"`
}

func (c *Client) complete(ctx context.Context, msgs []Message, tools []Tool) (Message, error) {
	req := chatRequest{Model: c.model, Messages: msgs, Temperature: 0.2}
	for _, t := range tools {
		var spec toolSpec
		spec.Type = "function"
		spec.Function.Name, spec.Function.Description, spec.Function.Parameters = t.Name, t.Description, t.Parameters
		req.Tools = append(req.Tools, spec)
	}
	body, _ := json.Marshal(req)
	httpReq, err := http.NewRequestWithContext(ctx, http.MethodPost, c.baseURL+"/chat/completions", bytes.NewReader(body))
	if err != nil {
		return Message{}, err
	}
	httpReq.Header.Set("Content-Type", "application/json")
	if c.apiKey != "" {
		httpReq.Header.Set("Authorization", "Bearer "+c.apiKey)
	}
	resp, err := c.http.Do(httpReq)
	if err != nil {
		return Message{}, fmt.Errorf("proveedor de IA no disponible: %w", err)
	}
	defer resp.Body.Close()
	raw, err := io.ReadAll(io.LimitReader(resp.Body, 4<<20))
	if err != nil {
		return Message{}, err
	}
	var out chatResponse
	if err := json.Unmarshal(raw, &out); err != nil {
		return Message{}, fmt.Errorf("respuesta inválida del proveedor (HTTP %d)", resp.StatusCode)
	}
	if resp.StatusCode >= 400 || out.Error != nil {
		msg := fmt.Sprintf("HTTP %d", resp.StatusCode)
		if out.Error != nil {
			msg = out.Error.Message
		}
		return Message{}, fmt.Errorf("el proveedor de IA respondió con error: %s", msg)
	}
	if len(out.Choices) == 0 {
		return Message{}, errors.New("el proveedor de IA no devolvió respuesta")
	}
	return out.Choices[0].Message, nil
}

// Step registra qué herramienta usó el modelo, para mostrarlo en la interfaz.
type Step struct {
	Tool string          `json:"tool"`
	Args json.RawMessage `json:"args"`
	OK   bool            `json:"ok"`
}

const maxRounds = 6

// Run ejecuta el ciclo pregunta → llamadas a herramientas → respuesta final.
func (c *Client) Run(ctx context.Context, msgs []Message, tools []Tool) (string, []Step, error) {
	byName := map[string]Tool{}
	for _, t := range tools {
		byName[t.Name] = t
	}
	steps := []Step{}
	for round := 0; round < maxRounds; round++ {
		reply, err := c.complete(ctx, msgs, tools)
		if err != nil {
			return "", steps, err
		}
		if len(reply.ToolCalls) == 0 {
			return strings.TrimSpace(reply.Content), steps, nil
		}
		reply.Role = "assistant"
		msgs = append(msgs, reply)
		for _, call := range reply.ToolCalls {
			args := json.RawMessage(call.Function.Arguments)
			if len(bytes.TrimSpace(args)) == 0 || !json.Valid(args) {
				args = json.RawMessage(`{}`)
			}
			step := Step{Tool: call.Function.Name, Args: args}
			var result any
			if t, ok := byName[call.Function.Name]; !ok {
				result = map[string]string{"error": "herramienta desconocida"}
			} else if v, err := t.Run(ctx, args); err != nil {
				result = map[string]string{"error": err.Error()}
			} else {
				result, step.OK = v, true
			}
			b, _ := json.Marshal(result)
			if len(b) > 24000 { // no saturar el contexto del modelo
				b = append(b[:24000], []byte(`…(truncado)`)...)
			}
			msgs = append(msgs, Message{Role: "tool", ToolCallID: call.ID, Name: call.Function.Name, Content: string(b)})
			steps = append(steps, step)
		}
	}
	return "", steps, ErrNoAnswer
}

// ErrNoAnswer: el modelo agotó las rondas de herramientas sin responder.
var ErrNoAnswer = errors.New("el asistente no llegó a una respuesta; intenta con una pregunta más concreta")
