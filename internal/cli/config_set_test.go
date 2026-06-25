package cli

import (
	"bytes"
	"errors"
	"testing"

	configpkg "github.com/issy20/chat-grove/internal/config"
	"github.com/issy20/chat-grove/internal/config/keychain"
	persistencefs "github.com/issy20/chat-grove/internal/persistence/fs"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func runConfigSet(t *testing.T, mgr *configpkg.Manager, args ...string) (stdout, stderr string, err error) {
	t.Helper()
	var so, se bytes.Buffer
	cmd := NewRootCmd(WithStdout(&so), WithStderr(&se), WithConfigManager(mgr))
	cmd.SetArgs(append([]string{"config", "set"}, args...))
	err = cmd.Execute()
	return so.String(), se.String(), err
}

func TestConfigSet_Provider(t *testing.T) {
	mgr, _, _ := newTestCfgMgr(t)
	stdout, _, err := runConfigSet(t, mgr, "provider", "claude")
	require.NoError(t, err)
	assert.Contains(t, stdout, "✓")
	assert.Equal(t, "claude", mgr.GetProvider())
}

func TestConfigSet_APIKey_Keychain(t *testing.T) {
	mgr, _, mk := newTestCfgMgr(t)
	stdout, _, err := runConfigSet(t, mgr, "apikey.claude", "sk-ant-1234567890")
	require.NoError(t, err)
	assert.Contains(t, stdout, "✓")
	assert.Contains(t, stdout, "キーチェーン")
	got, _ := mk.Get("claude")
	assert.Equal(t, "sk-ant-1234567890", got)
}

func TestConfigSet_APIKey_FallbackToConfig(t *testing.T) {
	mem := persistencefs.NewMem()
	failing := &fallbackKeychain{}
	mgr, err := configpkg.New(
		configpkg.WithBaseDir("/v"),
		configpkg.WithFS(mem),
		configpkg.WithKeychain(failing),
	)
	require.NoError(t, err)

	stdout, _, err := runConfigSet(t, mgr, "apikey.openai", "sk-fallback-1234")
	require.NoError(t, err)
	assert.Contains(t, stdout, "⚠")
	assert.Contains(t, stdout, "キーチェーン")
	assert.Equal(t, "sk-fallback-1234", mgr.Snapshot().APIKeys["openai"])
}

func TestConfigSet_Model(t *testing.T) {
	mgr, _, _ := newTestCfgMgr(t)
	_, _, err := runConfigSet(t, mgr, "model.groq", "llama-3.3")
	require.NoError(t, err)
	assert.Equal(t, "llama-3.3", mgr.Snapshot().Providers["groq"].Model)
	assert.Equal(t, "openai-compat", mgr.Snapshot().Providers["groq"].Type)
}

func TestConfigSet_Model_PreservesExistingFields(t *testing.T) {
	mgr, _, _ := newTestCfgMgr(t)
	// 事前に endpoint を設定してから model を変更 → endpoint 残るか
	_, _, err := runConfigSet(t, mgr, "custom.endpoint", "http://x/v1")
	require.NoError(t, err)
	_, _, err = runConfigSet(t, mgr, "model.custom", "llama-x")
	require.NoError(t, err)
	pc := mgr.Snapshot().Providers["custom"]
	assert.Equal(t, "http://x/v1", pc.Endpoint)
	assert.Equal(t, "llama-x", pc.Model)
}

func TestConfigSet_CustomEndpoint(t *testing.T) {
	mgr, _, _ := newTestCfgMgr(t)
	_, _, err := runConfigSet(t, mgr, "custom.endpoint", "http://localhost:11434/v1")
	require.NoError(t, err)
	assert.Equal(t, "http://localhost:11434/v1", mgr.Snapshot().Providers["custom"].Endpoint)
	assert.Equal(t, "openai-compat", mgr.Snapshot().Providers["custom"].Type)
}

func TestConfigSet_CustomModel(t *testing.T) {
	mgr, _, _ := newTestCfgMgr(t)
	_, _, err := runConfigSet(t, mgr, "custom.model", "llama3.2")
	require.NoError(t, err)
	assert.Equal(t, "llama3.2", mgr.Snapshot().Providers["custom"].Model)
}

func TestConfigSet_SummaryAuto(t *testing.T) {
	mgr, _, _ := newTestCfgMgr(t)
	_, _, err := runConfigSet(t, mgr, "summary.auto", "false")
	require.NoError(t, err)
	assert.False(t, mgr.Snapshot().Summary.Auto)
}

func TestConfigSet_SummaryAuto_InvalidBool(t *testing.T) {
	mgr, _, _ := newTestCfgMgr(t)
	_, stderr, err := runConfigSet(t, mgr, "summary.auto", "yes-please")
	require.Error(t, err)
	assert.Contains(t, stderr, "✗")
}

func TestConfigSet_InvalidProvider(t *testing.T) {
	mgr, _, _ := newTestCfgMgr(t)
	_, stderr, err := runConfigSet(t, mgr, "apikey.../etc", "badkey")
	require.Error(t, err)
	assert.Contains(t, stderr, "✗")
}

func TestConfigSet_InvalidKey(t *testing.T) {
	mgr, _, _ := newTestCfgMgr(t)
	_, stderr, err := runConfigSet(t, mgr, "foo.bar", "x")
	require.Error(t, err)
	assert.Contains(t, stderr, "✗")
}

func TestConfigSet_TooFewArgs(t *testing.T) {
	mgr, _, _ := newTestCfgMgr(t)
	_, _, err := runConfigSet(t, mgr, "provider")
	require.Error(t, err)
}

func TestConfigSet_SummaryAuto_True(t *testing.T) {
	mgr, _, _ := newTestCfgMgr(t)
	require.NoError(t, mgr.SetSummaryAuto(false)) // 一旦 false に
	_, _, err := runConfigSet(t, mgr, "summary.auto", "true")
	require.NoError(t, err)
	assert.True(t, mgr.Snapshot().Summary.Auto)
}

func TestConfigSet_NoCfgMgr_Error(t *testing.T) {
	var so, se bytes.Buffer
	cmd := NewRootCmd(WithStdout(&so), WithStderr(&se))
	cmd.SetArgs([]string{"config", "set", "provider", "claude"})
	err := cmd.Execute()
	require.Error(t, err)
	assert.Contains(t, se.String(), "✗")
}

func TestConfigSet_InvalidProviderName_FromValidationLayer(t *testing.T) {
	// "provider" 設定で validateProviderName が拒否するパスを通す
	mgr, _, _ := newTestCfgMgr(t)
	_, stderr, err := runConfigSet(t, mgr, "provider", "../etc")
	require.Error(t, err)
	assert.Contains(t, stderr, "✗")
}

func TestConfigGet_WithProviders(t *testing.T) {
	mgr, _, _ := newTestCfgMgr(t)
	_, _, err := runConfigSet(t, mgr, "custom.endpoint", "http://x/v1")
	require.NoError(t, err)
	_, _, err = runConfigSet(t, mgr, "custom.model", "llama-x")
	require.NoError(t, err)

	var so bytes.Buffer
	cmd := NewRootCmd(WithStdout(&so), WithConfigManager(mgr))
	cmd.SetArgs([]string{"config", "get"})
	require.NoError(t, cmd.Execute())
	assert.Contains(t, so.String(), "providers.custom")
	assert.Contains(t, so.String(), "http://x/v1")
}

// --- helpers ---

// fallbackKeychain は Set だけ失敗させる test スタブ (フォールバック検証用)。
type fallbackKeychain struct{}

func (fallbackKeychain) Get(_ string) (string, error) { return "", keychain.ErrNotInKeychain }
func (fallbackKeychain) Set(_, _ string) error        { return errors.New("backend offline") }
func (fallbackKeychain) Delete(_ string) error        { return nil }

var _ keychain.Keychain = (*fallbackKeychain)(nil)
