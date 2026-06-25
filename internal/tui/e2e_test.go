package tui

import (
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

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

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

// TestE2E_ChatFlowWithRealHTTP は httptest を Claude API として、
// dispatchChat → chatCmd → onChatReply のフルフローを実 HTTP で検証する。
func TestE2E_ChatFlowWithRealHTTP(t *testing.T) {
	// Claude API の /v1/messages へのモック応答
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		assert.Equal(t, "/v1/messages", r.URL.Path)
		assert.Equal(t, "sk-ant-test", r.Header.Get("x-api-key"))
		w.Header().Set("content-type", "application/json")
		_, _ = w.Write([]byte(`{"content":[{"type":"text","text":"返答です\n[TITLE: 機械学習]"}]}`))
	}))
	defer srv.Close()

	// config / repo
	mem := persistencefs.NewMem()
	mk := keychain.NewMem()
	require.NoError(t, mk.Set("claude", "sk-ant-test"))

	mgr, err := configpkg.New(
		configpkg.WithBaseDir("/v"),
		configpkg.WithFS(mem),
		configpkg.WithKeychain(mk),
	)
	require.NoError(t, err)
	require.NoError(t, mgr.SetProvider("claude"))

	repo := newTestRepo(t)

	resolver := claudeOverrideResolver{srv: srv, mk: mk}

	r, err := NewRunner(
		WithResolver(resolver),
		WithRepository(repo),
		WithConfigManager(mgr),
	)
	require.NoError(t, err)

	m, err := r.setupModel(context.Background(), cli.RunOpts{IsNew: true})
	require.NoError(t, err)
	require.Equal(t, "無題", m.session.Title())

	// dispatchChat → chatCmd を直接実行
	m, cmd := m.dispatchChat("機械学習について学びたい")
	require.NotNil(t, cmd)
	msg := cmd()
	reply, ok := msg.(chatReplyMsg)
	require.True(t, ok, "want chatReplyMsg, got %T", msg)

	// onChatReply で session 更新
	m, _ = m.onChatReply(reply)
	assert.Equal(t, "機械学習", m.session.Title())
	msgs := m.session.CurrentNode().Messages()
	require.Len(t, msgs, 2)
	assert.Equal(t, "機械学習について学びたい", msgs[0].Content)
	assert.Contains(t, msgs[1].Content, "返答")
}

// TestE2E_AuthError_FlashRendered は 401 応答を flash error に変換することを確認する。
func TestE2E_AuthError_FlashRendered(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusUnauthorized)
		_, _ = w.Write([]byte(`{"error":{"message":"invalid api key"}}`))
	}))
	defer srv.Close()

	mem := persistencefs.NewMem()
	mk := keychain.NewMem()
	require.NoError(t, mk.Set("claude", "sk-ant-bad"))
	mgr, err := configpkg.New(
		configpkg.WithBaseDir("/v"),
		configpkg.WithFS(mem),
		configpkg.WithKeychain(mk),
	)
	require.NoError(t, err)
	require.NoError(t, mgr.SetProvider("claude"))

	r, err := NewRunner(
		WithResolver(claudeOverrideResolver{srv: srv, mk: mk}),
		WithRepository(newTestRepo(t)),
		WithConfigManager(mgr),
	)
	require.NoError(t, err)

	m, err := r.setupModel(context.Background(), cli.RunOpts{IsNew: true})
	require.NoError(t, err)
	m, cmd := m.dispatchChat("hello")
	require.NotNil(t, cmd)
	errMsg, ok := cmd().(chatErrorMsg)
	require.True(t, ok)
	m, _ = m.onChatError(errMsg)
	assert.Equal(t, flashError, m.flash.Level)
}
