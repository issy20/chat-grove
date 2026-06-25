package openaicompat

import (
	"context"
	"encoding/json"
	"errors"
	"io"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/issy20/chat-grove/internal/provider"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestJoinPath(t *testing.T) {
	cases := []struct {
		endpoint, path, want string
	}{
		{"https://api.groq.com/openai/v1", "chat/completions", "https://api.groq.com/openai/v1/chat/completions"},
		{"https://api.groq.com/openai/v1/", "chat/completions", "https://api.groq.com/openai/v1/chat/completions"},
		{"https://api.groq.com/openai/v1", "/chat/completions", "https://api.groq.com/openai/v1/chat/completions"},
		{"https://api.groq.com/openai/v1/", "/chat/completions", "https://api.groq.com/openai/v1/chat/completions"},
		{"http://localhost:11434/v1", "models", "http://localhost:11434/v1/models"},
	}
	for _, tc := range cases {
		assert.Equal(t, tc.want, joinPath(tc.endpoint, tc.path))
	}
}

func TestName(t *testing.T) {
	p := New(WithEndpoint("https://x"), WithModel("m"))
	assert.Equal(t, "openaicompat", p.Name())
}

func TestChat_AuthorizationHeader_WhenAPIKeySet(t *testing.T) {
	var captured *http.Request
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		captured = r
		w.Header().Set("content-type", "application/json")
		w.WriteHeader(http.StatusOK)
		_ = json.NewEncoder(w).Encode(chatCompletionResponse{
			Choices: []choice{{Message: oaiMessage{Role: "assistant", Content: "ok"}}},
		})
	}))
	defer srv.Close()

	p := New(
		WithEndpoint(srv.URL),
		WithAPIKey("gsk_test"),
		WithModel("llama-3.3"),
		WithHTTPDoer(srv.Client()),
	)
	_, err := p.Chat(context.Background(), provider.ChatRequest{
		Messages: []provider.Message{{Role: "user", Content: "x"}},
	})
	require.NoError(t, err)
	assert.Equal(t, "Bearer gsk_test", captured.Header.Get("Authorization"))
	assert.Equal(t, "/chat/completions", captured.URL.Path)
}

func TestChat_NoAuthorizationHeader_WhenAPIKeyEmpty(t *testing.T) {
	var captured *http.Request
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		captured = r
		w.Header().Set("content-type", "application/json")
		w.WriteHeader(http.StatusOK)
		_ = json.NewEncoder(w).Encode(chatCompletionResponse{
			Choices: []choice{{Message: oaiMessage{Role: "assistant", Content: "ok"}}},
		})
	}))
	defer srv.Close()

	p := New(
		WithEndpoint(srv.URL),
		// WithAPIKey 未指定
		WithModel("llama3.2"),
		WithHTTPDoer(srv.Client()),
	)
	_, err := p.Chat(context.Background(), provider.ChatRequest{
		Messages: []provider.Message{{Role: "user", Content: "x"}},
	})
	require.NoError(t, err)
	assert.Empty(t, captured.Header.Get("Authorization"), "apiKey 未指定なら Authorization は送らない")
}

func TestChat_EndpointTrailingSlashOK(t *testing.T) {
	var captured *http.Request
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		captured = r
		w.Header().Set("content-type", "application/json")
		w.WriteHeader(http.StatusOK)
		_ = json.NewEncoder(w).Encode(chatCompletionResponse{
			Choices: []choice{{Message: oaiMessage{Role: "assistant", Content: "ok"}}},
		})
	}))
	defer srv.Close()

	// 末尾スラッシュ付きでも正しく結合
	p := New(
		WithEndpoint(srv.URL+"/"),
		WithModel("m"),
		WithHTTPDoer(srv.Client()),
	)
	_, err := p.Chat(context.Background(), provider.ChatRequest{
		Messages: []provider.Message{{Role: "user", Content: "x"}},
	})
	require.NoError(t, err)
	assert.Equal(t, "/chat/completions", captured.URL.Path)
	assert.NotContains(t, captured.URL.Path, "//")
}

func TestChat_MalformedJSON(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusOK)
		_, _ = io.WriteString(w, "junk")
	}))
	defer srv.Close()
	p := New(WithEndpoint(srv.URL), WithModel("m"), WithHTTPDoer(srv.Client()))
	_, err := p.Chat(context.Background(), provider.ChatRequest{Messages: []provider.Message{{Role: "user", Content: "x"}}})
	assert.True(t, errors.Is(err, provider.ErrMalformedResponse))
}

func TestChat_HappyPath(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("content-type", "application/json")
		_ = json.NewEncoder(w).Encode(chatCompletionResponse{
			Choices: []choice{{Message: oaiMessage{Role: "assistant", Content: "hello"}}},
		})
	}))
	defer srv.Close()
	p := New(WithEndpoint(srv.URL), WithModel("m"), WithHTTPDoer(srv.Client()))
	resp, err := p.Chat(context.Background(), provider.ChatRequest{Messages: []provider.Message{{Role: "user", Content: "x"}}})
	require.NoError(t, err)
	assert.Equal(t, "hello", resp.Reply)
}

func TestChat_GenerateTitle(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("content-type", "application/json")
		_ = json.NewEncoder(w).Encode(chatCompletionResponse{
			Choices: []choice{{Message: oaiMessage{Role: "assistant", Content: "本文。\n[TITLE: タイトル]"}}},
		})
	}))
	defer srv.Close()
	p := New(WithEndpoint(srv.URL), WithModel("m"), WithHTTPDoer(srv.Client()))
	resp, err := p.Chat(context.Background(), provider.ChatRequest{
		Messages:      []provider.Message{{Role: "user", Content: "x"}},
		GenerateTitle: true,
	})
	require.NoError(t, err)
	assert.Equal(t, "タイトル", resp.SessionTitle)
	assert.Equal(t, "本文。", resp.Reply)
}

func TestChat_401ToErrAuth(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusUnauthorized)
		_, _ = io.WriteString(w, `{"error":{"message":"bad key"}}`)
	}))
	defer srv.Close()
	p := New(WithEndpoint(srv.URL), WithModel("m"), WithHTTPDoer(srv.Client()))
	_, err := p.Chat(context.Background(), provider.ChatRequest{Messages: []provider.Message{{Role: "user", Content: "x"}}})
	require.Error(t, err)
	assert.True(t, errors.Is(err, provider.ErrAuth))
}

func TestChat_500ToErrServer(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusInternalServerError)
		_, _ = io.WriteString(w, "boom")
	}))
	defer srv.Close()
	p := New(WithEndpoint(srv.URL), WithModel("m"), WithHTTPDoer(srv.Client()))
	_, err := p.Chat(context.Background(), provider.ChatRequest{Messages: []provider.Message{{Role: "user", Content: "x"}}})
	assert.True(t, errors.Is(err, provider.ErrServer))
}

func TestChat_NetworkError(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {}))
	url := srv.URL
	srv.Close()
	p := New(WithEndpoint(url), WithModel("m"), WithHTTPDoer(provider.NewHTTPClient()))
	_, err := p.Chat(context.Background(), provider.ChatRequest{Messages: []provider.Message{{Role: "user", Content: "x"}}})
	assert.True(t, errors.Is(err, provider.ErrNetwork))
}

func TestVerify_NetworkError(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {}))
	url := srv.URL
	srv.Close()
	p := New(WithEndpoint(url), WithModel("m"), WithHTTPDoer(provider.NewHTTPClient()))
	v := p.(apiKeyVerifier)
	err := v.Verify(context.Background(), "k")
	assert.True(t, errors.Is(err, provider.ErrNetwork))
}

func TestTruncate(t *testing.T) {
	assert.Equal(t, "abc", truncate("abc", 5))
	assert.Equal(t, "abcde...", truncate("abcdefgh", 5))
}

// --- Verify ---

type apiKeyVerifier interface {
	Verify(ctx context.Context, apiKey string) error
}

func TestVerify_HitsModelsEndpoint(t *testing.T) {
	var captured *http.Request
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		captured = r
		w.WriteHeader(http.StatusOK)
		_, _ = io.WriteString(w, `{"data":[]}`)
	}))
	defer srv.Close()

	p := New(WithEndpoint(srv.URL), WithModel("m"), WithHTTPDoer(srv.Client()))
	v := p.(apiKeyVerifier)
	require.NoError(t, v.Verify(context.Background(), "probe"))
	assert.Equal(t, http.MethodGet, captured.Method)
	assert.Equal(t, "/models", captured.URL.Path)
	assert.Equal(t, "Bearer probe", captured.Header.Get("Authorization"))
}

func TestVerify_NoAPIKey_NoAuthHeader(t *testing.T) {
	var captured *http.Request
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		captured = r
		w.WriteHeader(http.StatusOK)
		_, _ = io.WriteString(w, `{"data":[]}`)
	}))
	defer srv.Close()
	p := New(WithEndpoint(srv.URL), WithModel("m"), WithHTTPDoer(srv.Client()))
	v := p.(apiKeyVerifier)
	require.NoError(t, v.Verify(context.Background(), ""))
	assert.Empty(t, captured.Header.Get("Authorization"))
}

func TestVerify_AuthFailure(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusUnauthorized)
		_, _ = io.WriteString(w, `{"error":{"message":"bad"}}`)
	}))
	defer srv.Close()
	p := New(WithEndpoint(srv.URL), WithModel("m"), WithHTTPDoer(srv.Client()))
	v := p.(apiKeyVerifier)
	err := v.Verify(context.Background(), "bad")
	require.Error(t, err)
	assert.True(t, errors.Is(err, provider.ErrAuth))
}
