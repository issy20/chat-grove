package cli

import (
	"bytes"
	"strings"
	"testing"

	configpkg "github.com/issy20/chat-grove/internal/config"
	"github.com/issy20/chat-grove/internal/config/keychain"
	persistencefs "github.com/issy20/chat-grove/internal/persistence/fs"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// newTestCfgMgr は memfs + memkc 注入の config.Manager を生成する共通ヘルパ。
func newTestCfgMgr(t *testing.T) (*configpkg.Manager, persistencefs.FS, keychain.Keychain) {
	t.Helper()
	mem := persistencefs.NewMem()
	mk := keychain.NewMem()
	mgr, err := configpkg.New(
		configpkg.WithBaseDir("/chat-grove"),
		configpkg.WithFS(mem),
		configpkg.WithKeychain(mk),
	)
	require.NoError(t, err)
	return mgr, mem, mk
}

func TestConfigGet_DefaultsShowsAllUnset(t *testing.T) {
	mgr, _, _ := newTestCfgMgr(t)
	var stdout bytes.Buffer
	cmd := NewRootCmd(WithStdout(&stdout), WithConfigManager(mgr))
	cmd.SetArgs([]string{"config", "get"})
	require.NoError(t, cmd.Execute())

	out := stdout.String()
	assert.Contains(t, out, "provider:")
	assert.Contains(t, out, "(未設定)")
	assert.Contains(t, out, "apikey.claude:")
	assert.Contains(t, out, "apikey.openai:")
	assert.Contains(t, out, "apikey.gemini:")
	assert.Contains(t, out, "summary.auto:")
	// claude/openai/gemini はキー未設定なので "未設定"
	for _, p := range []string{"claude", "openai", "gemini"} {
		assert.Contains(t, out, "apikey."+p+":", p)
	}
}

func TestConfigGet_MaskedKeysAndStorageType(t *testing.T) {
	mgr, _, mk := newTestCfgMgr(t)
	require.NoError(t, mgr.SetProvider("claude"))
	require.NoError(t, mk.Set("claude", "sk-ant-1234567890"))

	var stdout bytes.Buffer
	cmd := NewRootCmd(WithStdout(&stdout), WithConfigManager(mgr))
	cmd.SetArgs([]string{"config", "get"})
	require.NoError(t, cmd.Execute())

	out := stdout.String()
	assert.Contains(t, out, "provider:")
	assert.Contains(t, out, "claude")
	// マスク済みキー (config.maskAPIKey: 先頭6 + ... + 末尾4)
	assert.Contains(t, out, "sk-ant...7890")
	assert.Contains(t, out, "(keychain)")
	// 未設定 provider
	assert.Contains(t, out, "apikey.openai:")
}

func TestConfigGet_SummaryAutoIncluded(t *testing.T) {
	mgr, _, _ := newTestCfgMgr(t)
	require.NoError(t, mgr.SetSummaryAuto(false))
	var stdout bytes.Buffer
	cmd := NewRootCmd(WithStdout(&stdout), WithConfigManager(mgr))
	cmd.SetArgs([]string{"config", "get"})
	require.NoError(t, cmd.Execute())
	out := stdout.String()
	assert.Contains(t, out, "summary.auto:")
	assert.Contains(t, out, "false")
}

func TestConfigGet_NoManagerInjected_Error(t *testing.T) {
	var stdout, stderr bytes.Buffer
	cmd := NewRootCmd(WithStdout(&stdout), WithStderr(&stderr))
	cmd.SetArgs([]string{"config", "get"})
	err := cmd.Execute()
	require.Error(t, err)
	// stderr に何らかの "config manager" or "not configured" 系メッセージ
	assert.True(t, strings.Contains(stderr.String(), "config") ||
		strings.Contains(err.Error(), "config"))
}
