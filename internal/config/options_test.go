package config

import (
	"context"
	"errors"
	"path/filepath"
	"testing"

	persistencefs "github.com/issy20/chat-grove/internal/persistence/fs"

	"github.com/issy20/chat-grove/internal/config/keychain"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// envFunc は env() のテスト用スタブを生成する。指定された key だけ値を返し、
// それ以外は空文字列を返す。
func envFunc(values map[string]string) func(string) string {
	return func(key string) string { return values[key] }
}

func TestDefaultManagerConfig_HasDefaults(t *testing.T) {
	c := defaultManagerConfig()

	assert.NotNil(t, c.fs, "fs default should be non-nil (OS FS)")
	assert.NotNil(t, c.keystore, "keystore default should be non-nil (OS Keychain)")
	assert.Nil(t, c.verifier, "verifier should be nil by default; injected by caller")
	assert.Empty(t, c.baseDir, "baseDir is unresolved; caller resolves via resolveDefaultBaseDir")
}

func TestWithBaseDir_Overrides(t *testing.T) {
	c := defaultManagerConfig()
	WithBaseDir("/explicit/dir")(&c)
	assert.Equal(t, "/explicit/dir", c.baseDir)
}

func TestWithFS_Overrides(t *testing.T) {
	c := defaultManagerConfig()
	mem := persistencefs.NewMem()
	WithFS(mem)(&c)
	assert.Same(t, mem, c.fs)
}

func TestWithKeychain_Overrides(t *testing.T) {
	c := defaultManagerConfig()
	mk := keychain.NewMem()
	WithKeychain(mk)(&c)
	assert.Same(t, mk, c.keystore)
}

func TestWithVerifier_Overrides(t *testing.T) {
	c := defaultManagerConfig()
	v := stubVerifier{}
	WithVerifier(v)(&c)
	assert.Equal(t, v, c.verifier)
}

func TestOptions_AppliedInOrder(t *testing.T) {
	// 後に適用された Option が前のものを上書きすることを確認
	c := defaultManagerConfig()
	WithBaseDir("/first")(&c)
	WithBaseDir("/second")(&c)
	assert.Equal(t, "/second", c.baseDir)
}

// --- resolveDefaultBaseDir ---

func TestResolveDefaultBaseDir_CHATGROVEHomePriority(t *testing.T) {
	got, err := resolveDefaultBaseDir(envFunc(map[string]string{
		"CHATGROVE_HOME":       "/explicit/path",
		"XDG_CONFIG_HOME": "/should/be/ignored",
		"HOME":            "/home/u",
		"APPDATA":         `C:\AppData`,
	}), "linux")
	require.NoError(t, err)
	assert.Equal(t, "/explicit/path", got)
}

func TestResolveDefaultBaseDir_XDGFallback(t *testing.T) {
	got, err := resolveDefaultBaseDir(envFunc(map[string]string{
		"XDG_CONFIG_HOME": "/xdg",
		"HOME":            "/home/u",
	}), "linux")
	require.NoError(t, err)
	assert.Equal(t, filepath.Join("/xdg", "chat-grove"), got)
}

func TestResolveDefaultBaseDir_HomeDotConfigFallback(t *testing.T) {
	got, err := resolveDefaultBaseDir(envFunc(map[string]string{
		"HOME": "/home/u",
	}), "darwin")
	require.NoError(t, err)
	assert.Equal(t, filepath.Join("/home", "u", ".config", "chat-grove"), got)
}

func TestResolveDefaultBaseDir_WindowsAppData(t *testing.T) {
	got, err := resolveDefaultBaseDir(envFunc(map[string]string{
		"APPDATA": `C:\Users\u\AppData\Roaming`,
	}), "windows")
	require.NoError(t, err)
	assert.Equal(t, filepath.Join(`C:\Users\u\AppData\Roaming`, "chat-grove"), got)
}

func TestResolveDefaultBaseDir_CHATGROVEHomeOnWindows(t *testing.T) {
	got, err := resolveDefaultBaseDir(envFunc(map[string]string{
		"CHATGROVE_HOME": `C:\chat-grove-data`,
		"APPDATA":   `C:\AppData`,
	}), "windows")
	require.NoError(t, err)
	assert.Equal(t, `C:\chat-grove-data`, got)
}

func TestResolveDefaultBaseDir_NoEnvFails(t *testing.T) {
	_, err := resolveDefaultBaseDir(envFunc(map[string]string{}), "linux")
	require.Error(t, err)
	assert.True(t, errors.Is(err, errNoBaseDir),
		"error should wrap errNoBaseDir, got: %v", err)
}

func TestResolveDefaultBaseDir_WindowsNoAppDataFails(t *testing.T) {
	_, err := resolveDefaultBaseDir(envFunc(map[string]string{}), "windows")
	require.Error(t, err)
	assert.True(t, errors.Is(err, errNoBaseDir))
}

// stubVerifier は WithVerifier のテスト用スタブ (Verifier インターフェース実装)。
type stubVerifier struct{}

func (stubVerifier) Verify(_ context.Context, _, _ string) error { return nil }
