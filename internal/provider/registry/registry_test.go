package registry

import (
	"context"
	"errors"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/issy20/chat-grove/internal/config"
	"github.com/issy20/chat-grove/internal/provider"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// fakeConfig は ConfigSource の test 用スタブ。
type fakeConfig struct {
	provider  string
	apiKeys   map[string]string
	keyErr    error // GetAPIKey が常に返すエラー (provider 不問)
	providers map[string]config.ProviderConfig
}

func (f *fakeConfig) GetProvider() string { return f.provider }

func (f *fakeConfig) GetAPIKey(name string) (string, error) {
	if f.keyErr != nil {
		return "", f.keyErr
	}
	if v, ok := f.apiKeys[name]; ok {
		return v, nil
	}
	return "", &config.KeyNotSetError{Provider: name}
}

func (f *fakeConfig) Snapshot() config.Config {
	return config.Config{Provider: f.provider, Providers: f.providers}
}

var _ ConfigSource = (*fakeConfig)(nil)

func TestGet_Claude_NativeResolution(t *testing.T) {
	cfg := &fakeConfig{apiKeys: map[string]string{"claude": "sk-ant-xxx"}}
	r := Default(http.DefaultClient, cfg)
	p, err := r.Get("claude")
	require.NoError(t, err)
	assert.Equal(t, "claude", p.Name())
}

func TestGet_OpenAI_Native(t *testing.T) {
	cfg := &fakeConfig{apiKeys: map[string]string{"openai": "sk-xxx"}}
	r := Default(http.DefaultClient, cfg)
	p, err := r.Get("openai")
	require.NoError(t, err)
	assert.Equal(t, "openai", p.Name())
}

func TestGet_Gemini_Native(t *testing.T) {
	cfg := &fakeConfig{apiKeys: map[string]string{"gemini": "AIza..."}}
	r := Default(http.DefaultClient, cfg)
	p, err := r.Get("gemini")
	require.NoError(t, err)
	assert.Equal(t, "gemini", p.Name())
}

func TestGet_NativeKeyNotSet_PropagatesKeyNotSetError(t *testing.T) {
	cfg := &fakeConfig{apiKeys: map[string]string{}}
	r := Default(http.DefaultClient, cfg)
	_, err := r.Get("claude")
	require.Error(t, err)
	assert.True(t, errors.Is(err, config.ErrKeyNotSet))
}

func TestGet_OpenAICompat_FromProvidersMap(t *testing.T) {
	cfg := &fakeConfig{
		providers: map[string]config.ProviderConfig{
			"groq": {
				Type:     "openai-compat",
				Endpoint: "https://api.groq.com/openai/v1",
				Model:    "llama-3.3",
			},
		},
		apiKeys: map[string]string{"groq": "gsk-..."},
	}
	r := Default(http.DefaultClient, cfg)
	p, err := r.Get("groq")
	require.NoError(t, err)
	assert.Equal(t, "openaicompat", p.Name())
}

func TestGet_OpenAICompat_NoAPIKey_FallsBackToProviderConfigAPIKey(t *testing.T) {
	// cfg.GetAPIKey は KeyNotSet を返すが、ProviderConfig.APIKey に直書きあり (Ollama 想定)
	cfg := &fakeConfig{
		providers: map[string]config.ProviderConfig{
			"ollama": {
				Type:     "openai-compat",
				Endpoint: "http://localhost:11434/v1",
				Model:    "llama3.2",
				APIKey:   "ollama",
			},
		},
	}
	// httptest 経由で実際にリクエストが走り Authorization ヘッダが期待値であることを確認する
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		assert.Equal(t, "Bearer ollama", r.Header.Get("Authorization"))
		w.Header().Set("content-type", "application/json")
		_, _ = w.Write([]byte(`{"choices":[{"message":{"role":"assistant","content":"x"}}]}`))
	}))
	defer srv.Close()

	cfg.providers["ollama"] = config.ProviderConfig{
		Type:     "openai-compat",
		Endpoint: srv.URL,
		Model:    "llama3.2",
		APIKey:   "ollama",
	}
	r := Default(srv.Client(), cfg)
	p, err := r.Get("ollama")
	require.NoError(t, err)
	_, err = p.Chat(context.Background(), provider.ChatRequest{
		Messages: []provider.Message{{Role: "user", Content: "x"}},
	})
	require.NoError(t, err)
}

func TestGet_OpenAICompat_NoAPIKeyAnywhere_NoAuthHeader(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		assert.Empty(t, r.Header.Get("Authorization"), "apiKey なしなら Authorization は送らない")
		w.Header().Set("content-type", "application/json")
		_, _ = w.Write([]byte(`{"choices":[{"message":{"role":"assistant","content":"x"}}]}`))
	}))
	defer srv.Close()

	cfg := &fakeConfig{
		providers: map[string]config.ProviderConfig{
			"local": {Type: "openai-compat", Endpoint: srv.URL, Model: "m"},
		},
	}
	r := Default(srv.Client(), cfg)
	p, err := r.Get("local")
	require.NoError(t, err)
	_, err = p.Chat(context.Background(), provider.ChatRequest{
		Messages: []provider.Message{{Role: "user", Content: "x"}},
	})
	require.NoError(t, err)
}

func TestGet_OpenAICompat_KeychainKeyTakesPrecedenceOverProviderConfigAPIKey(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		assert.Equal(t, "Bearer keychain-key", r.Header.Get("Authorization"))
		w.Header().Set("content-type", "application/json")
		_, _ = w.Write([]byte(`{"choices":[{"message":{"role":"assistant","content":"x"}}]}`))
	}))
	defer srv.Close()

	cfg := &fakeConfig{
		apiKeys: map[string]string{"groq": "keychain-key"},
		providers: map[string]config.ProviderConfig{
			"groq": {
				Type:     "openai-compat",
				Endpoint: srv.URL,
				Model:    "m",
				APIKey:   "config-key", // keychain が優先されるべき
			},
		},
	}
	r := Default(srv.Client(), cfg)
	p, err := r.Get("groq")
	require.NoError(t, err)
	_, err = p.Chat(context.Background(), provider.ChatRequest{
		Messages: []provider.Message{{Role: "user", Content: "x"}},
	})
	require.NoError(t, err)
}

func TestGet_UnknownProvider_ReturnsErrUnknownProvider(t *testing.T) {
	cfg := &fakeConfig{}
	r := Default(http.DefaultClient, cfg)
	_, err := r.Get("nonexistent")
	require.Error(t, err)
	assert.True(t, errors.Is(err, provider.ErrUnknownProvider))

	var pe *provider.ProviderError
	require.True(t, errors.As(err, &pe))
	assert.Equal(t, "nonexistent", pe.Provider)
}
