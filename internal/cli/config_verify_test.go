package cli

import (
	"bytes"
	"context"
	"errors"
	"testing"

	configpkg "github.com/issy20/chat-grove/internal/config"
	"github.com/issy20/chat-grove/internal/config/keychain"
	persistencefs "github.com/issy20/chat-grove/internal/persistence/fs"
	providerpkg "github.com/issy20/chat-grove/internal/provider"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// makeMgrWithVerifier は keychain にキー登録済み + 任意の Verifier を注入した
// config.Manager を生成する共通ヘルパ。
func makeMgrWithVerifier(t *testing.T, providerKey string, v configpkg.Verifier) *configpkg.Manager {
	t.Helper()
	mem := persistencefs.NewMem()
	mk := keychain.NewMem()
	if providerKey != "" {
		require.NoError(t, mk.Set("claude", providerKey))
	}
	mgr, err := configpkg.New(
		configpkg.WithBaseDir("/v"),
		configpkg.WithFS(mem),
		configpkg.WithKeychain(mk),
		configpkg.WithVerifier(v),
	)
	require.NoError(t, err)
	return mgr
}

func runConfigVerify(t *testing.T, mgr *configpkg.Manager, args ...string) (stdout, stderr string, err error) {
	t.Helper()
	var so, se bytes.Buffer
	cmd := NewRootCmd(WithStdout(&so), WithStderr(&se), WithConfigManager(mgr))
	cmd.SetArgs(append([]string{"config", "verify"}, args...))
	err = cmd.Execute()
	return so.String(), se.String(), err
}

func TestConfigVerify_Success(t *testing.T) {
	v := configpkg.VerifierFunc(func(_ context.Context, _, _ string) error { return nil })
	mgr := makeMgrWithVerifier(t, "sk-ant-test", v)

	stdout, _, err := runConfigVerify(t, mgr, "apikey.claude")
	require.NoError(t, err)
	assert.Contains(t, stdout, "✓")
	assert.Contains(t, stdout, "claude")
	assert.Contains(t, stdout, "有効")
}

func TestConfigVerify_AuthError(t *testing.T) {
	v := configpkg.VerifierFunc(func(_ context.Context, _, _ string) error {
		return &providerpkg.ProviderError{Provider: "claude", Code: providerpkg.ErrAuth, StatusCode: 401, Message: "bad"}
	})
	mgr := makeMgrWithVerifier(t, "sk-ant-bad", v)

	_, stderr, err := runConfigVerify(t, mgr, "apikey.claude")
	require.Error(t, err)
	assert.Contains(t, stderr, "✗")
	assert.Contains(t, stderr, "401")
}

func TestConfigVerify_RateLimitError(t *testing.T) {
	v := configpkg.VerifierFunc(func(_ context.Context, _, _ string) error {
		return &providerpkg.ProviderError{Provider: "claude", Code: providerpkg.ErrRateLimit, StatusCode: 429}
	})
	mgr := makeMgrWithVerifier(t, "sk-x", v)

	_, stderr, err := runConfigVerify(t, mgr, "apikey.claude")
	require.Error(t, err)
	assert.Contains(t, stderr, "レート制限")
}

func TestConfigVerify_ServerError(t *testing.T) {
	v := configpkg.VerifierFunc(func(_ context.Context, _, _ string) error {
		return &providerpkg.ProviderError{Provider: "claude", Code: providerpkg.ErrServer, StatusCode: 502, Message: "upstream"}
	})
	mgr := makeMgrWithVerifier(t, "sk-x", v)
	_, stderr, err := runConfigVerify(t, mgr, "apikey.claude")
	require.Error(t, err)
	assert.Contains(t, stderr, "サーバエラー")
}

func TestConfigVerify_NetworkError(t *testing.T) {
	v := configpkg.VerifierFunc(func(_ context.Context, _, _ string) error {
		return &providerpkg.ProviderError{Provider: "claude", Code: providerpkg.ErrNetwork, Message: "dns"}
	})
	mgr := makeMgrWithVerifier(t, "sk-x", v)
	_, stderr, err := runConfigVerify(t, mgr, "apikey.claude")
	require.Error(t, err)
	assert.Contains(t, stderr, "ネットワーク")
}

func TestConfigVerify_MalformedResponse(t *testing.T) {
	v := configpkg.VerifierFunc(func(_ context.Context, _, _ string) error {
		return &providerpkg.ProviderError{Provider: "claude", Code: providerpkg.ErrMalformedResponse}
	})
	mgr := makeMgrWithVerifier(t, "sk-x", v)
	_, stderr, err := runConfigVerify(t, mgr, "apikey.claude")
	require.Error(t, err)
	assert.Contains(t, stderr, "不正")
}

func TestConfigVerify_UnknownProvider(t *testing.T) {
	v := configpkg.VerifierFunc(func(_ context.Context, _, _ string) error {
		return &providerpkg.ProviderError{Provider: "x", Code: providerpkg.ErrUnknownProvider}
	})
	mgr := makeMgrWithVerifier(t, "sk-x", v)
	_, stderr, err := runConfigVerify(t, mgr, "apikey.claude")
	require.Error(t, err)
	assert.Contains(t, stderr, "未知のプロバイダー")
}

func TestConfigVerify_KeyNotSet(t *testing.T) {
	// キー未設定で Verifier 注入 → Manager.Verify 内で GetAPIKey が失敗
	v := configpkg.VerifierFunc(func(_ context.Context, _, _ string) error { return nil })
	mgr := makeMgrWithVerifier(t, "", v) // claude キーなし
	_, stderr, err := runConfigVerify(t, mgr, "apikey.claude")
	require.Error(t, err)
	assert.Contains(t, stderr, "✗")
	assert.Contains(t, stderr, "APIキー")
}

func TestConfigVerify_VerifierNotConfigured(t *testing.T) {
	mem := persistencefs.NewMem()
	mk := keychain.NewMem()
	require.NoError(t, mk.Set("claude", "sk"))
	mgr, err := configpkg.New(
		configpkg.WithBaseDir("/v"),
		configpkg.WithFS(mem),
		configpkg.WithKeychain(mk),
		// Verifier なし
	)
	require.NoError(t, err)

	_, stderr, e := runConfigVerify(t, mgr, "apikey.claude")
	require.Error(t, e)
	assert.Contains(t, stderr, "Verifier")
}

func TestConfigVerify_GenericError(t *testing.T) {
	wantErr := errors.New("totally unexpected")
	v := configpkg.VerifierFunc(func(_ context.Context, _, _ string) error { return wantErr })
	mgr := makeMgrWithVerifier(t, "sk-x", v)
	_, stderr, err := runConfigVerify(t, mgr, "apikey.claude")
	require.Error(t, err)
	assert.Contains(t, stderr, "totally unexpected")
}

func TestConfigVerify_NonAPIKeyKeyRejected(t *testing.T) {
	mgr, _, _ := newTestCfgMgr(t)
	_, stderr, err := runConfigVerify(t, mgr, "provider")
	require.Error(t, err)
	assert.Contains(t, stderr, "✗")
}

func TestConfigVerify_InvalidKeySyntax(t *testing.T) {
	mgr, _, _ := newTestCfgMgr(t)
	_, stderr, err := runConfigVerify(t, mgr, "foo.bar")
	require.Error(t, err)
	assert.Contains(t, stderr, "✗")
}

func TestConfigVerify_MissingArg(t *testing.T) {
	mgr, _, _ := newTestCfgMgr(t)
	_, _, err := runConfigVerify(t, mgr)
	require.Error(t, err)
}

func TestConfigVerify_NoCfgMgr(t *testing.T) {
	var so, se bytes.Buffer
	cmd := NewRootCmd(WithStdout(&so), WithStderr(&se))
	cmd.SetArgs([]string{"config", "verify", "apikey.claude"})
	require.Error(t, cmd.Execute())
}
