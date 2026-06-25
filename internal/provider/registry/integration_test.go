package registry_test

import (
	"context"
	"errors"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/issy20/chat-grove/internal/config"
	"github.com/issy20/chat-grove/internal/config/keychain"
	persistencefs "github.com/issy20/chat-grove/internal/persistence/fs"
	"github.com/issy20/chat-grove/internal/provider"
	"github.com/issy20/chat-grove/internal/provider/claude"
	"github.com/issy20/chat-grove/internal/provider/registry"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// TestIntegration_ManagerVerify_Claude は config.Manager.Verify("claude") を
// 呼ぶと、registry.NewVerifier 経由で claude 実装の Verify が httptest に
// 到達することを検証する。
func TestIntegration_ManagerVerify_Claude(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		assert.Equal(t, "/v1/messages", r.URL.Path)
		assert.Equal(t, "sk-ant-real-key", r.Header.Get("x-api-key"))
		w.Header().Set("content-type", "application/json")
		_, _ = w.Write([]byte(`{"content":[{"type":"text","text":"ok"}]}`))
	}))
	defer srv.Close()

	mem := persistencefs.NewMem()
	mk := keychain.NewMem()
	require.NoError(t, mk.Set("claude", "sk-ant-real-key"))

	// 通常の registry は claude.New に baseURL を渡せないため、
	// テスト用の resolver で claude を baseURL=srv.URL で構築する
	r := resolverWithClaudeURL(t, mem, mk, srv)

	mgr, err := config.New(
		config.WithBaseDir("/chat-grove"),
		config.WithFS(mem),
		config.WithKeychain(mk),
		config.WithVerifier(registry.NewVerifier(r)),
	)
	require.NoError(t, err)
	require.NoError(t, mgr.SetProvider("claude"))

	require.NoError(t, mgr.Verify(context.Background(), "claude"))
}

func TestIntegration_ManagerVerify_KeyNotSet(t *testing.T) {
	mem := persistencefs.NewMem()
	mk := keychain.NewMem() // 空

	mgr, err := config.New(
		config.WithBaseDir("/chat-grove"),
		config.WithFS(mem),
		config.WithKeychain(mk),
		config.WithVerifier(registry.NewVerifier(registry.Default(http.DefaultClient, configAdapter{}))),
	)
	require.NoError(t, err)

	err = mgr.Verify(context.Background(), "claude")
	require.Error(t, err)
	assert.True(t, errors.Is(err, config.ErrKeyNotSet))
}

func TestIntegration_ManagerVerify_UnknownProvider(t *testing.T) {
	mem := persistencefs.NewMem()
	mk := keychain.NewMem()
	require.NoError(t, mk.Set("unknown", "k"))

	mgr, err := config.New(
		config.WithBaseDir("/chat-grove"),
		config.WithFS(mem),
		config.WithKeychain(mk),
		config.WithVerifier(registry.NewVerifier(registry.Default(http.DefaultClient, configAdapter{mgr: nil}))),
	)
	require.NoError(t, err)
	// adapter は GetAPIKey に対し常に KeyNotSet を返すので unknown は到達不能だが、
	// Manager.Verify の引数チェックは provider 名に対して行われる。
	// ここでは config.Manager 経由ではなく、直接 verifier を使って ErrUnknownProvider を確認する。
	v := registry.NewVerifier(registry.Default(http.DefaultClient, configAdapter{mgr: mgr}))
	err = v.Verify(context.Background(), "unknown", "k")
	require.Error(t, err)
	assert.True(t, errors.Is(err, provider.ErrUnknownProvider))
}

// --- helpers ---

// resolverWithClaudeURL は claude を test 用 baseURL で組み立てる Resolver を返す。
type claudeURLResolver struct {
	mgr     *config.Manager
	baseURL string
	httpDoer provider.HTTPDoer
}

func (c claudeURLResolver) Get(name string) (provider.Provider, error) {
	if name == "claude" {
		key, err := c.mgr.GetAPIKey(name)
		if err != nil {
			return nil, err
		}
		return claude.New(claude.WithAPIKey(key), claude.WithBaseURL(c.baseURL), claude.WithHTTPDoer(c.httpDoer)), nil
	}
	// 他のプロバイダーはデフォルト Registry に委譲
	return registry.Default(c.httpDoer, configAdapter{mgr: c.mgr}).Get(name)
}

func resolverWithClaudeURL(t *testing.T, mem persistencefs.FS, mk keychain.Keychain, srv *httptest.Server) registry.Resolver {
	mgr, err := config.New(
		config.WithBaseDir("/chat-grove"),
		config.WithFS(mem),
		config.WithKeychain(mk),
	)
	require.NoError(t, err)
	return claudeURLResolver{mgr: mgr, baseURL: srv.URL, httpDoer: srv.Client()}
}

// configAdapter は *config.Manager を registry.ConfigSource にアダプトする。
// (Manager は既に GetProvider / GetAPIKey / Snapshot を持つので簡単に満たせる)
type configAdapter struct {
	mgr *config.Manager
}

func (a configAdapter) GetProvider() string {
	if a.mgr == nil {
		return ""
	}
	return a.mgr.GetProvider()
}

func (a configAdapter) GetAPIKey(name string) (string, error) {
	if a.mgr == nil {
		return "", &config.KeyNotSetError{Provider: name}
	}
	return a.mgr.GetAPIKey(name)
}

func (a configAdapter) Snapshot() config.Config {
	if a.mgr == nil {
		return config.Config{}
	}
	return a.mgr.Snapshot()
}
