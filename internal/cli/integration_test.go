package cli_test

import (
	"bytes"
	"context"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/issy20/chat-grove/internal/cli"
	configpkg "github.com/issy20/chat-grove/internal/config"
	"github.com/issy20/chat-grove/internal/config/keychain"
	persistencefs "github.com/issy20/chat-grove/internal/persistence/fs"
	providerpkg "github.com/issy20/chat-grove/internal/provider"
	"github.com/issy20/chat-grove/internal/provider/claude"
	"github.com/issy20/chat-grove/internal/provider/registry"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// TestIntegration_SetAndVerifyAPIKey は config set apikey.claude → config verify apikey.claude
// が provider レイヤまで貫通することを確認する E2E。
func TestIntegration_SetAndVerifyAPIKey(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		assert.Equal(t, "/v1/messages", r.URL.Path)
		assert.Equal(t, "sk-ant-test", r.Header.Get("x-api-key"))
		w.Header().Set("content-type", "application/json")
		_, _ = w.Write([]byte(`{"content":[{"type":"text","text":"ok"}]}`))
	}))
	defer srv.Close()

	mem := persistencefs.NewMem()
	mk := keychain.NewMem()

	// claude を test サーバに向けるため Resolver を直接構築
	resolver := claudeOverrideResolver{srv: srv, mk: mk}
	verifier := registry.NewVerifier(resolver)

	mgr, err := configpkg.New(
		configpkg.WithBaseDir("/v"),
		configpkg.WithFS(mem),
		configpkg.WithKeychain(mk),
		configpkg.WithVerifier(verifier),
	)
	require.NoError(t, err)

	// 1. config set apikey.claude
	var stdout, stderr bytes.Buffer
	cmd := cli.NewRootCmd(
		cli.WithStdout(&stdout),
		cli.WithStderr(&stderr),
		cli.WithConfigManager(mgr),
	)
	cmd.SetArgs([]string{"config", "set", "apikey.claude", "sk-ant-test"})
	require.NoError(t, cmd.Execute())
	assert.Contains(t, stdout.String(), "✓")

	// 2. config verify apikey.claude
	stdout.Reset()
	stderr.Reset()
	cmd2 := cli.NewRootCmd(
		cli.WithStdout(&stdout),
		cli.WithStderr(&stderr),
		cli.WithConfigManager(mgr),
	)
	cmd2.SetArgs([]string{"config", "verify", "apikey.claude"})
	require.NoError(t, cmd2.Execute())
	assert.Contains(t, stdout.String(), "✓")
	assert.Contains(t, stdout.String(), "claude")
}

// claudeOverrideResolver は claude を httptest サーバに向ける test 専用 Resolver。
type claudeOverrideResolver struct {
	srv *httptest.Server
	mk  keychain.Keychain
}

func (r claudeOverrideResolver) Get(name string) (providerpkg.Provider, error) {
	if name != "claude" {
		return nil, &providerpkg.ProviderError{Provider: name, Code: providerpkg.ErrUnknownProvider}
	}
	key, err := r.mk.Get(name)
	if err != nil {
		return nil, err
	}
	return claude.New(
		claude.WithAPIKey(key),
		claude.WithBaseURL(r.srv.URL),
		claude.WithHTTPDoer(r.srv.Client()),
	), nil
}

// 念のため context import を維持
var _ = context.Background
