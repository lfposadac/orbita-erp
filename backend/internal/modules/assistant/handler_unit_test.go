package assistant

import (
	"context"
	"encoding/json"
	"io"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/mock"
	"github.com/stretchr/testify/require"

	"orbita/internal/llm"
	"orbita/internal/platform/auth"
	"orbita/internal/platform/httpx"
)

// MockChatter reemplaza al proveedor de IA (testify/mock).
type MockChatter struct{ mock.Mock }

func (m *MockChatter) Run(ctx context.Context, msgs []llm.Message, tools []llm.Tool, emit func(llm.Event)) (llm.Result, error) {
	args := m.Called(ctx, msgs, tools, emit)
	res, _ := args.Get(0).(llm.Result)
	return res, args.Error(1)
}

func (m *MockChatter) Model() string { return m.Called().String(0) }

var _ Chatter = (*MockChatter)(nil)

func newHandler(ai Chatter, slots int) *Handler {
	return New(httpx.Base{Log: slog.New(slog.NewTextHandler(io.Discard, nil))}, ai, slots) // sin DB
}

func chat(h *Handler, userID string) *httptest.ResponseRecorder {
	req := httptest.NewRequest(http.MethodPost, "/api/ai/chat", strings.NewReader(`{"messages":[{"role":"user","content":"¿cuánto vendimos?"}]}`))
	req.Header.Set("Content-Type", "application/json")
	req = req.WithContext(auth.WithPrincipal(req.Context(), auth.Principal{UserID: userID, TenantID: "t1", Role: auth.RoleSales}))
	rec := httptest.NewRecorder()
	h.aiChat(rec, req)
	return rec
}

func TestChatWithoutModelIs503(t *testing.T) {
	rec := chat(newHandler(nil, 2), "u1")
	assert.Equal(t, http.StatusServiceUnavailable, rec.Code)
}

func TestStatusReportsTheModel(t *testing.T) {
	ai := new(MockChatter)
	ai.On("Model").Return("llama-3.3-70b").Once()
	rec := httptest.NewRecorder()
	newHandler(ai, 1).aiStatus(rec, httptest.NewRequest(http.MethodGet, "/api/ai/status", nil))

	require.Equal(t, http.StatusOK, rec.Code)
	assert.JSONEq(t, `{"enabled":true,"model":"llama-3.3-70b"}`, rec.Body.String())
	ai.AssertExpectations(t)
}

// Con todos los cupos ocupados se responde «ocupado» al instante: no se encola
// ni se llama al proveedor.
func TestChatWhenAllSlotsBusyIs503AndSkipsTheModel(t *testing.T) {
	ai := new(MockChatter)
	h := newHandler(ai, 2)
	h.slots <- struct{}{}
	h.slots <- struct{}{}

	rec := chat(h, "u1")

	assert.Equal(t, http.StatusServiceUnavailable, rec.Code)
	assert.Contains(t, rec.Body.String(), "muchas preguntas")
	ai.AssertNotCalled(t, "Run", mock.Anything, mock.Anything, mock.Anything, mock.Anything)
	assert.Len(t, h.slots, 2, "la petición rechazada no toma ni libera cupos")
}

func TestChatPerUserLimitIs429AndOnlyAffectsThatUser(t *testing.T) {
	ai := new(MockChatter)
	h := newHandler(ai, 1)
	for range questionsPerUser {
		require.True(t, h.perUser.Allow("u1"))
	}

	rec := chat(h, "u1")

	assert.Equal(t, http.StatusTooManyRequests, rec.Code)
	ai.AssertNotCalled(t, "Run", mock.Anything, mock.Anything, mock.Anything, mock.Anything)
	assert.True(t, h.perUser.Allow("u2"), "el límite es por persona")
}

// Las herramientas no aceptan una empresa como parámetro: la empresa va fija
// en el cierre, así que ni una inyección de prompt puede pedir datos de otra.
func TestToolsNeverExposeTenantParameter(t *testing.T) {
	h := newHandler(nil, 1)
	tools := h.assistantTools("tenant-fijo")
	require.NotEmpty(t, tools)
	for _, tool := range tools {
		params, err := json.Marshal(tool.Parameters)
		require.NoError(t, err)
		assert.NotContains(t, strings.ToLower(string(params)), "tenant", "herramienta %s", tool.Name)
		assert.NotContains(t, strings.ToLower(string(params)), "empresa", "herramienta %s", tool.Name)
		assert.NotNil(t, tool.Run, "herramienta %s", tool.Name)
	}
}

// safeTools no deja pasar errores internos de la base al modelo.
func TestSafeToolsHidesDatabaseErrors(t *testing.T) {
	h := newHandler(nil, 1)
	tools := h.safeTools([]llm.Tool{{Name: "x", Run: func(context.Context, json.RawMessage) (any, error) {
		return nil, &fakePgErr{}
	}}})

	_, err := tools[0].Run(context.Background(), nil)

	require.Error(t, err)
	assert.Equal(t, "no se pudieron consultar los datos", err.Error())
}

type fakePgErr struct{}

func (*fakePgErr) Error() string    { return `relation "users" does not exist at 10.0.0.5` }
func (*fakePgErr) SQLState() string { return "42P01" }
