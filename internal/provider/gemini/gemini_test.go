package gemini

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

var _ provider.Provider = New(WithAPIKey("k"))

func newSrv(handler http.HandlerFunc) (*httptest.Server, provider.Provider) {
	srv := httptest.NewServer(handler)
	p := New(
		WithAPIKey("test-key"),
		WithModel("gemini-2.5-pro"),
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
	assert.Equal(t, "gemini", New(WithAPIKey("k")).Name())
}

func TestChat_URLAndQueryParam(t *testing.T) {
	var captured *http.Request
	srv, p := newSrv(func(w http.ResponseWriter, r *http.Request) {
		captured = r
		writeJSON(t, w, http.StatusOK, generateContentResponse{
			Candidates: []candidate{{Content: geminiContent{Parts: []geminiPart{{Text: "hi"}}}}},
		})
	})
	defer srv.Close()

	resp, err := p.Chat(context.Background(), provider.ChatRequest{
		Messages: []provider.Message{{Role: provider.RoleUser, Content: "x"}},
	})
	require.NoError(t, err)
	assert.Equal(t, "hi", resp.Reply)

	assert.Equal(t, http.MethodPost, captured.Method)
	assert.True(t, strings.HasPrefix(captured.URL.Path, "/v1beta/models/"),
		"path: %s", captured.URL.Path)
	assert.Contains(t, captured.URL.Path, "gemini-2.5-pro:generateContent")
	assert.Equal(t, "test-key", captured.URL.Query().Get("key"))
}

func TestChat_ModelOverridePropagatesToURL(t *testing.T) {
	var captured *http.Request
	srv, p := newSrv(func(w http.ResponseWriter, r *http.Request) {
		captured = r
		writeJSON(t, w, http.StatusOK, generateContentResponse{
			Candidates: []candidate{{Content: geminiContent{Parts: []geminiPart{{Text: "x"}}}}},
		})
	})
	defer srv.Close()
	_, err := p.Chat(context.Background(), provider.ChatRequest{
		Model:    "gemini-flash",
		Messages: []provider.Message{{Role: "user", Content: "x"}},
	})
	require.NoError(t, err)
	assert.Contains(t, captured.URL.Path, "gemini-flash:generateContent")
}

func TestChat_SystemAndAssistantRoleConversion(t *testing.T) {
	var capturedBody generateContentRequest
	srv, p := newSrv(func(w http.ResponseWriter, r *http.Request) {
		require.NoError(t, json.NewDecoder(r.Body).Decode(&capturedBody))
		writeJSON(t, w, http.StatusOK, generateContentResponse{
			Candidates: []candidate{{Content: geminiContent{Parts: []geminiPart{{Text: "ok"}}}}},
		})
	})
	defer srv.Close()

	_, err := p.Chat(context.Background(), provider.ChatRequest{
		System: "be brief",
		Messages: []provider.Message{
			{Role: provider.RoleUser, Content: "u1"},
			{Role: provider.RoleAssistant, Content: "a1"},
		},
	})
	require.NoError(t, err)
	require.NotNil(t, capturedBody.SystemInstruction)
	assert.Equal(t, "be brief", capturedBody.SystemInstruction.Parts[0].Text)
	require.Len(t, capturedBody.Contents, 2)
	assert.Equal(t, "user", capturedBody.Contents[0].Role)
	assert.Equal(t, "model", capturedBody.Contents[1].Role)
}

func TestChat_GenerateTitle(t *testing.T) {
	srv, p := newSrv(func(w http.ResponseWriter, r *http.Request) {
		writeJSON(t, w, http.StatusOK, generateContentResponse{
			Candidates: []candidate{{Content: geminiContent{Parts: []geminiPart{{Text: "本文。\n[TITLE: 機械学習]"}}}}},
		})
	})
	defer srv.Close()

	resp, err := p.Chat(context.Background(), provider.ChatRequest{
		Messages:      []provider.Message{{Role: "user", Content: "x"}},
		GenerateTitle: true,
	})
	require.NoError(t, err)
	assert.Equal(t, "機械学習", resp.SessionTitle)
	assert.Equal(t, "本文。", resp.Reply)
}

func TestChat_401ToErrAuth(t *testing.T) {
	srv, p := newSrv(func(w http.ResponseWriter, r *http.Request) {
		writeJSON(t, w, http.StatusUnauthorized, map[string]any{
			"error": map[string]any{"code": 401, "message": "API key not valid"},
		})
	})
	defer srv.Close()
	_, err := p.Chat(context.Background(), provider.ChatRequest{Messages: []provider.Message{{Role: "user", Content: "x"}}})
	require.Error(t, err)
	assert.True(t, errors.Is(err, provider.ErrAuth))
	var pe *provider.ProviderError
	require.True(t, errors.As(err, &pe))
	assert.Equal(t, "API key not valid", pe.Message)
}

func TestChat_500ToErrServer(t *testing.T) {
	srv, p := newSrv(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusInternalServerError)
	})
	defer srv.Close()
	_, err := p.Chat(context.Background(), provider.ChatRequest{Messages: []provider.Message{{Role: "user", Content: "x"}}})
	assert.True(t, errors.Is(err, provider.ErrServer))
}

func TestChat_MalformedJSON(t *testing.T) {
	srv, p := newSrv(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusOK)
		_, _ = io.WriteString(w, "junk")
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
	const secret = "AIzaSecretKey-do-not-leak"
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

func TestVerify_HitsModelsListEndpoint(t *testing.T) {
	srv, p := newSrv(func(w http.ResponseWriter, r *http.Request) {
		assert.Equal(t, http.MethodGet, r.Method)
		assert.Equal(t, "/v1beta/models", r.URL.Path)
		assert.Equal(t, "probe-key", r.URL.Query().Get("key"))
		w.WriteHeader(http.StatusOK)
		_, _ = io.WriteString(w, `{"models":[]}`)
	})
	defer srv.Close()
	v := p.(apiKeyVerifier)
	require.NoError(t, v.Verify(context.Background(), "probe-key"))
}

func TestVerify_AuthFailure(t *testing.T) {
	srv, p := newSrv(func(w http.ResponseWriter, r *http.Request) {
		writeJSON(t, w, http.StatusUnauthorized, map[string]any{"error": map[string]any{"message": "x"}})
	})
	defer srv.Close()
	v := p.(apiKeyVerifier)
	err := v.Verify(context.Background(), "bad")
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
