package openai

import (
	"context"
	"encoding/json"
	"errors"
	"io"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"github.com/issy20/chat-grove/internal/provider"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

var _ provider.Provider = New(WithAPIKey("k"))

func newSrv(handler http.HandlerFunc) (*httptest.Server, provider.Provider) {
	srv := httptest.NewServer(handler)
	p := New(
		WithAPIKey("test-key"),
		WithModel("gpt-4o"),
		WithBaseURL(srv.URL),
		WithHTTPDoer(srv.Client()),
	)
	return srv, p
}

func writeJSON(t *testing.T, w http.ResponseWriter, status int, body interface{}) {
	t.Helper()
	w.Header().Set("content-type", "application/json")
	w.WriteHeader(status)
	require.NoError(t, json.NewEncoder(w).Encode(body))
}

func TestName(t *testing.T) {
	assert.Equal(t, "openai", New(WithAPIKey("k")).Name())
}

func TestChat_RequestShapeAndHeaders(t *testing.T) {
	var captured *http.Request
	var capturedBody chatCompletionRequest

	srv, p := newSrv(func(w http.ResponseWriter, r *http.Request) {
		captured = r
		require.NoError(t, json.NewDecoder(r.Body).Decode(&capturedBody))
		writeJSON(t, w, http.StatusOK, chatCompletionResponse{
			Choices: []choice{{Message: oaiMessage{Role: "assistant", Content: "ok"}}},
		})
	})
	defer srv.Close()

	resp, err := p.Chat(context.Background(), provider.ChatRequest{
		System:   "be brief",
		Messages: []provider.Message{{Role: provider.RoleUser, Content: "hi"}},
	})
	require.NoError(t, err)
	assert.Equal(t, "ok", resp.Reply)

	assert.Equal(t, http.MethodPost, captured.Method)
	assert.Equal(t, "/v1/chat/completions", captured.URL.Path)
	assert.Equal(t, "Bearer test-key", captured.Header.Get("Authorization"))
	assert.Equal(t, "application/json", captured.Header.Get("content-type"))

	assert.Equal(t, "gpt-4o", capturedBody.Model)
	require.Len(t, capturedBody.Messages, 2)
	assert.Equal(t, "system", capturedBody.Messages[0].Role)
	assert.Equal(t, "be brief", capturedBody.Messages[0].Content)
	assert.Equal(t, "user", capturedBody.Messages[1].Role)
}

func TestChat_GenerateTitle(t *testing.T) {
	var capturedBody chatCompletionRequest
	srv, p := newSrv(func(w http.ResponseWriter, r *http.Request) {
		require.NoError(t, json.NewDecoder(r.Body).Decode(&capturedBody))
		writeJSON(t, w, http.StatusOK, chatCompletionResponse{
			Choices: []choice{{Message: oaiMessage{Role: "assistant", Content: "本文。\n[TITLE: 機械学習]"}}},
		})
	})
	defer srv.Close()

	resp, err := p.Chat(context.Background(), provider.ChatRequest{
		System:        "base",
		Messages:      []provider.Message{{Role: "user", Content: "x"}},
		GenerateTitle: true,
	})
	require.NoError(t, err)
	assert.Equal(t, "機械学習", resp.SessionTitle)
	assert.Equal(t, "本文。", resp.Reply)
	// system message に title 指示が追記されている
	assert.Contains(t, capturedBody.Messages[0].Content, "[TITLE:")
}

func TestChat_401ToErrAuth(t *testing.T) {
	srv, p := newSrv(func(w http.ResponseWriter, r *http.Request) {
		writeJSON(t, w, http.StatusUnauthorized, map[string]any{
			"error": map[string]string{"message": "invalid api key"},
		})
	})
	defer srv.Close()
	_, err := p.Chat(context.Background(), provider.ChatRequest{Messages: []provider.Message{{Role: "user", Content: "x"}}})
	require.Error(t, err)
	assert.True(t, errors.Is(err, provider.ErrAuth))
	var pe *provider.ProviderError
	require.True(t, errors.As(err, &pe))
	assert.Equal(t, "invalid api key", pe.Message)
}

func TestChat_429ToErrRateLimit(t *testing.T) {
	srv, p := newSrv(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusTooManyRequests)
	})
	defer srv.Close()
	_, err := p.Chat(context.Background(), provider.ChatRequest{Messages: []provider.Message{{Role: "user", Content: "x"}}})
	assert.True(t, errors.Is(err, provider.ErrRateLimit))
}

func TestChat_500ToErrServer(t *testing.T) {
	srv, p := newSrv(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusBadGateway)
		_, _ = io.WriteString(w, "upstream down")
	})
	defer srv.Close()
	_, err := p.Chat(context.Background(), provider.ChatRequest{Messages: []provider.Message{{Role: "user", Content: "x"}}})
	assert.True(t, errors.Is(err, provider.ErrServer))
}

func TestChat_MalformedJSON(t *testing.T) {
	srv, p := newSrv(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusOK)
		_, _ = io.WriteString(w, "not json{")
	})
	defer srv.Close()
	_, err := p.Chat(context.Background(), provider.ChatRequest{Messages: []provider.Message{{Role: "user", Content: "x"}}})
	assert.True(t, errors.Is(err, provider.ErrMalformedResponse))
}

func TestChat_ContextCanceled(t *testing.T) {
	srv, p := newSrv(func(w http.ResponseWriter, r *http.Request) {
		select {
		case <-r.Context().Done():
		case <-time.After(2 * time.Second):
		}
	})
	defer srv.Close()
	ctx, cancel := context.WithCancel(context.Background())
	go func() {
		time.Sleep(20 * time.Millisecond)
		cancel()
	}()
	_, err := p.Chat(ctx, provider.ChatRequest{Messages: []provider.Message{{Role: "user", Content: "x"}}})
	assert.True(t, errors.Is(err, context.Canceled))
}

func TestChat_APIKeyNotLeakedInError(t *testing.T) {
	const secret = "sk-very-secret-key-123"
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusUnauthorized)
		_, _ = io.WriteString(w, `{"error":{"message":"bad"}}`)
	}))
	defer srv.Close()
	p := New(WithAPIKey(secret), WithBaseURL(srv.URL), WithHTTPDoer(srv.Client()))
	_, err := p.Chat(context.Background(), provider.ChatRequest{Messages: []provider.Message{{Role: "user", Content: "x"}}})
	require.Error(t, err)
	assert.NotContains(t, err.Error(), secret)
}

// --- Verify ---

type apiKeyVerifier interface {
	Verify(ctx context.Context, apiKey string) error
}

func TestVerify_HitsModelsEndpoint(t *testing.T) {
	srv, p := newSrv(func(w http.ResponseWriter, r *http.Request) {
		assert.Equal(t, http.MethodGet, r.Method)
		assert.Equal(t, "/v1/models", r.URL.Path)
		assert.Equal(t, "Bearer probe-key", r.Header.Get("Authorization"))
		w.WriteHeader(http.StatusOK)
		_, _ = io.WriteString(w, `{"data":[]}`)
	})
	defer srv.Close()

	v := p.(apiKeyVerifier)
	require.NoError(t, v.Verify(context.Background(), "probe-key"))
}

func TestVerify_AuthFailure(t *testing.T) {
	srv, p := newSrv(func(w http.ResponseWriter, r *http.Request) {
		writeJSON(t, w, http.StatusUnauthorized, map[string]any{
			"error": map[string]string{"message": "invalid"},
		})
	})
	defer srv.Close()
	v := p.(apiKeyVerifier)
	err := v.Verify(context.Background(), "bad")
	require.Error(t, err)
	assert.True(t, errors.Is(err, provider.ErrAuth))
}

func TestVerify_NetworkError(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {}))
	url := srv.URL
	srv.Close()
	p := New(WithAPIKey("k"), WithBaseURL(url), WithHTTPDoer(provider.NewHTTPClient()))
	v := p.(apiKeyVerifier)
	err := v.Verify(context.Background(), "k")
	assert.True(t, errors.Is(err, provider.ErrNetwork))
}
