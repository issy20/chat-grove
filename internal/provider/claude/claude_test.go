package claude

import (
	"context"
	"encoding/json"
	"errors"
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/issy20/chat-grove/internal/provider"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// 静的アサート: 公開コンストラクタは provider.Provider を返す
var _ provider.Provider = New(WithAPIKey("dummy"))

func newSrv(handler http.HandlerFunc) (*httptest.Server, provider.Provider) {
	srv := httptest.NewServer(handler)
	p := New(
		WithAPIKey("test-key"),
		WithModel("claude-sonnet-4-6"),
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

// --- Name ---

func TestName(t *testing.T) {
	p := New(WithAPIKey("k"))
	assert.Equal(t, "claude", p.Name())
}

// --- Chat: happy path ---

func TestChat_RequestShapeAndHeaders(t *testing.T) {
	var captured *http.Request
	var capturedBody messagesRequest

	srv, p := newSrv(func(w http.ResponseWriter, r *http.Request) {
		captured = r
		require.NoError(t, json.NewDecoder(r.Body).Decode(&capturedBody))
		writeJSON(t, w, http.StatusOK, messagesResponse{
			Content: []contentBlock{{Type: "text", Text: "hi back"}},
		})
	})
	defer srv.Close()

	resp, err := p.Chat(context.Background(), provider.ChatRequest{
		System:   "be helpful",
		Messages: []provider.Message{{Role: provider.RoleUser, Content: "hi"}},
	})
	require.NoError(t, err)
	assert.Equal(t, "hi back", resp.Reply)

	// URL / method / headers
	assert.Equal(t, http.MethodPost, captured.Method)
	assert.Equal(t, "/v1/messages", captured.URL.Path)
	assert.Equal(t, "test-key", captured.Header.Get("x-api-key"))
	assert.Equal(t, "2023-06-01", captured.Header.Get("anthropic-version"))
	assert.Equal(t, "application/json", captured.Header.Get("content-type"))

	// body shape
	assert.Equal(t, "claude-sonnet-4-6", capturedBody.Model)
	assert.Equal(t, 4096, capturedBody.MaxTokens)
	assert.Equal(t, "be helpful", capturedBody.System)
	require.Len(t, capturedBody.Messages, 1)
	assert.Equal(t, "user", capturedBody.Messages[0].Role)
	assert.Equal(t, "hi", capturedBody.Messages[0].Content)
}

// --- Chat: GenerateTitle ---

func TestChat_GenerateTitle_AppendsInstructionAndExtractsTitle(t *testing.T) {
	var capturedSystem string

	srv, p := newSrv(func(w http.ResponseWriter, r *http.Request) {
		var body messagesRequest
		require.NoError(t, json.NewDecoder(r.Body).Decode(&body))
		capturedSystem = body.System
		writeJSON(t, w, http.StatusOK, messagesResponse{
			Content: []contentBlock{{Type: "text", Text: "本文。\n[TITLE: 機械学習]"}},
		})
	})
	defer srv.Close()

	resp, err := p.Chat(context.Background(), provider.ChatRequest{
		System:        "base",
		Messages:      []provider.Message{{Role: provider.RoleUser, Content: "ml please"}},
		GenerateTitle: true,
	})
	require.NoError(t, err)
	assert.Contains(t, capturedSystem, "[TITLE:")
	assert.True(t, strings.HasPrefix(capturedSystem, "base"))
	assert.Equal(t, "機械学習", resp.SessionTitle)
	assert.Equal(t, "本文。", resp.Reply)
}

func TestChat_GenerateTitleFalse_NoExtraction(t *testing.T) {
	srv, p := newSrv(func(w http.ResponseWriter, r *http.Request) {
		writeJSON(t, w, http.StatusOK, messagesResponse{
			Content: []contentBlock{{Type: "text", Text: "本文。\n[TITLE: 含まれていても]"}},
		})
	})
	defer srv.Close()

	resp, err := p.Chat(context.Background(), provider.ChatRequest{
		Messages: []provider.Message{{Role: provider.RoleUser, Content: "x"}},
	})
	require.NoError(t, err)
	assert.Empty(t, resp.SessionTitle, "GenerateTitle=false なので抽出しない")
	assert.Contains(t, resp.Reply, "[TITLE:")
}

// --- Chat: error mappings ---

func TestChat_401MapsToErrAuth(t *testing.T) {
	srv, p := newSrv(func(w http.ResponseWriter, r *http.Request) {
		writeJSON(t, w, http.StatusUnauthorized, map[string]any{
			"type": "error",
			"error": map[string]string{
				"type":    "authentication_error",
				"message": "invalid x-api-key",
			},
		})
	})
	defer srv.Close()

	_, err := p.Chat(context.Background(), provider.ChatRequest{
		Messages: []provider.Message{{Role: provider.RoleUser, Content: "x"}},
	})
	require.Error(t, err)
	assert.True(t, errors.Is(err, provider.ErrAuth))

	var pe *provider.ProviderError
	require.True(t, errors.As(err, &pe))
	assert.Equal(t, "claude", pe.Provider)
	assert.Equal(t, 401, pe.StatusCode)
	assert.Equal(t, "invalid x-api-key", pe.Message)
}

func TestChat_429MapsToRateLimit(t *testing.T) {
	srv, p := newSrv(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusTooManyRequests)
		_, _ = io.WriteString(w, `{"type":"error","error":{"type":"rate_limit","message":"slow down"}}`)
	})
	defer srv.Close()
	_, err := p.Chat(context.Background(), provider.ChatRequest{Messages: []provider.Message{{Role: "user", Content: "x"}}})
	assert.True(t, errors.Is(err, provider.ErrRateLimit))
}

func TestChat_500MapsToServer(t *testing.T) {
	srv, p := newSrv(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusInternalServerError)
		_, _ = io.WriteString(w, "boom")
	})
	defer srv.Close()
	_, err := p.Chat(context.Background(), provider.ChatRequest{Messages: []provider.Message{{Role: "user", Content: "x"}}})
	assert.True(t, errors.Is(err, provider.ErrServer))
	var pe *provider.ProviderError
	require.True(t, errors.As(err, &pe))
	assert.Equal(t, "boom", pe.Message)
}

func TestChat_MalformedJSON(t *testing.T) {
	srv, p := newSrv(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("content-type", "application/json")
		w.WriteHeader(http.StatusOK)
		_, _ = io.WriteString(w, "not json{")
	})
	defer srv.Close()
	_, err := p.Chat(context.Background(), provider.ChatRequest{Messages: []provider.Message{{Role: "user", Content: "x"}}})
	require.Error(t, err)
	assert.True(t, errors.Is(err, provider.ErrMalformedResponse))
}

// --- Chat: context cancel ---

func TestChat_ContextCanceled(t *testing.T) {
	srv, p := newSrv(func(w http.ResponseWriter, r *http.Request) {
		select {
		case <-r.Context().Done():
		case <-time.After(2 * time.Second):
		}
		w.WriteHeader(http.StatusOK)
		_, _ = w.Write([]byte("{}"))
	})
	defer srv.Close()

	ctx, cancel := context.WithCancel(context.Background())
	go func() {
		time.Sleep(20 * time.Millisecond)
		cancel()
	}()

	_, err := p.Chat(ctx, provider.ChatRequest{Messages: []provider.Message{{Role: "user", Content: "x"}}})
	require.Error(t, err)
	assert.True(t, errors.Is(err, context.Canceled), "expected context.Canceled, got: %v", err)
}

// --- Chat: API キーが Error/Message に含まれていないこと (security) ---

func TestChat_APIKeyNotLeakedInError(t *testing.T) {
	const secret = "sk-ant-very-secret-key-do-not-leak"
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

func TestVerify_Success(t *testing.T) {
	srv, p := newSrv(func(w http.ResponseWriter, r *http.Request) {
		// max_tokens=1 が来ていることを軽く確認
		var body messagesRequest
		require.NoError(t, json.NewDecoder(r.Body).Decode(&body))
		assert.Equal(t, 1, body.MaxTokens)
		assert.Equal(t, "test-override-key", r.Header.Get("x-api-key"))
		writeJSON(t, w, http.StatusOK, messagesResponse{Content: []contentBlock{{Type: "text", Text: "ok"}}})
	})
	defer srv.Close()

	type apiKeyVerifier interface {
		Verify(ctx context.Context, apiKey string) error
	}
	v, ok := p.(apiKeyVerifier)
	require.True(t, ok)
	require.NoError(t, v.Verify(context.Background(), "test-override-key"))
}

func TestVerify_AuthFailure(t *testing.T) {
	srv, p := newSrv(func(w http.ResponseWriter, r *http.Request) {
		writeJSON(t, w, http.StatusUnauthorized, map[string]any{
			"error": map[string]string{"message": "invalid"},
		})
	})
	defer srv.Close()

	type apiKeyVerifier interface {
		Verify(ctx context.Context, apiKey string) error
	}
	v := p.(apiKeyVerifier)
	err := v.Verify(context.Background(), "bad-key")
	require.Error(t, err)
	assert.True(t, errors.Is(err, provider.ErrAuth))
}

func TestVerify_NetworkError(t *testing.T) {
	// closed server → connection refused
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {}))
	srvURL := srv.URL
	srv.Close()

	p := New(WithAPIKey("k"), WithBaseURL(srvURL), WithHTTPDoer(provider.NewHTTPClient()))
	type apiKeyVerifier interface {
		Verify(ctx context.Context, apiKey string) error
	}
	v := p.(apiKeyVerifier)

	err := v.Verify(context.Background(), "k")
	require.Error(t, err)
	assert.True(t, errors.Is(err, provider.ErrNetwork), "want ErrNetwork, got %v", err)
}
