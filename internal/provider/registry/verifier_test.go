package registry

import (
	"context"
	"errors"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/issy20/chat-grove/internal/config"
	"github.com/issy20/chat-grove/internal/provider"
	"github.com/issy20/chat-grove/internal/provider/claude"
	"github.com/issy20/chat-grove/internal/provider/gemini"
	"github.com/issy20/chat-grove/internal/provider/openai"
	"github.com/issy20/chat-grove/internal/provider/openaicompat"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// 静的アサート: 全プロバイダー実装が apiKeyVerifier を満たす
var (
	_ apiKeyVerifier = claude.New().(apiKeyVerifier)
	_ apiKeyVerifier = openai.New().(apiKeyVerifier)
	_ apiKeyVerifier = gemini.New().(apiKeyVerifier)
	_ apiKeyVerifier = openaicompat.New(openaicompat.WithEndpoint("x"), openaicompat.WithModel("m")).(apiKeyVerifier)
)

// resolverFunc は Resolver を関数で実装するアダプタ (テスト便利型)。
type resolverFunc func(name string) (provider.Provider, error)

func (f resolverFunc) Get(name string) (provider.Provider, error) { return f(name) }

func TestVerifier_Success_DelegatesToProviderVerify(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		assert.Equal(t, "test-key", r.Header.Get("x-api-key"))
		w.Header().Set("content-type", "application/json")
		_, _ = w.Write([]byte(`{"content":[{"type":"text","text":"ok"}]}`))
	}))
	defer srv.Close()

	r := resolverFunc(func(name string) (provider.Provider, error) {
		return claude.New(claude.WithBaseURL(srv.URL), claude.WithHTTPDoer(srv.Client())), nil
	})
	v := NewVerifier(r)
	require.NoError(t, v.Verify(context.Background(), "claude", "test-key"))
}

func TestVerifier_AuthFailure_PropagatesErrAuth(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusUnauthorized)
	}))
	defer srv.Close()

	r := resolverFunc(func(name string) (provider.Provider, error) {
		return claude.New(claude.WithBaseURL(srv.URL), claude.WithHTTPDoer(srv.Client())), nil
	})
	v := NewVerifier(r)
	err := v.Verify(context.Background(), "claude", "bad")
	require.Error(t, err)
	assert.True(t, errors.Is(err, provider.ErrAuth))
}

func TestVerifier_ResolverErrorPropagated(t *testing.T) {
	want := errors.New("resolver failed")
	r := resolverFunc(func(name string) (provider.Provider, error) { return nil, want })
	v := NewVerifier(r)
	err := v.Verify(context.Background(), "any", "k")
	assert.ErrorIs(t, err, want)
}

func TestVerifier_UnknownProviderViaDefaultRegistry(t *testing.T) {
	cfg := &fakeConfig{}
	v := NewVerifier(Default(http.DefaultClient, cfg))
	err := v.Verify(context.Background(), "unknown", "k")
	require.Error(t, err)
	assert.True(t, errors.Is(err, provider.ErrUnknownProvider))
}

func TestVerifier_KeyNotSetViaDefaultRegistry(t *testing.T) {
	cfg := &fakeConfig{apiKeys: map[string]string{}} // claude キーなし
	v := NewVerifier(Default(http.DefaultClient, cfg))
	err := v.Verify(context.Background(), "claude", "ignored")
	require.Error(t, err)
	assert.True(t, errors.Is(err, config.ErrKeyNotSet))
}

func TestVerifier_NonApiKeyVerifierProvider_ReturnsErrServer(t *testing.T) {
	// apiKeyVerifier を満たさない (Verify メソッドなし) Provider 実装で、
	// 防御コードが ErrServer を返すことを確認する。
	r := resolverFunc(func(name string) (provider.Provider, error) {
		return chatOnlyProvider{}, nil
	})
	v := NewVerifier(r)
	err := v.Verify(context.Background(), "x", "k")
	require.Error(t, err)
	assert.True(t, errors.Is(err, provider.ErrServer))
}

// chatOnlyProvider は Verify メソッドを持たない provider.Provider 実装。
type chatOnlyProvider struct{}

func (chatOnlyProvider) Name() string { return "chat-only" }

func (chatOnlyProvider) Chat(_ context.Context, _ provider.ChatRequest) (provider.ChatResponse, error) {
	return provider.ChatResponse{}, nil
}
