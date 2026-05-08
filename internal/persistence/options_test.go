package persistence

import (
	"errors"
	"path/filepath"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// envFunc は env() のテスト用スタブを生成する。指定された key だけ値を返し、
// それ以外は空文字列を返す。
func envFunc(values map[string]string) func(string) string {
	return func(key string) string { return values[key] }
}

func TestResolveDefaultBaseDir_VEERHomePriority(t *testing.T) {
	got, err := resolveDefaultBaseDir(envFunc(map[string]string{
		"VEER_HOME":       "/explicit/path",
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
	assert.Equal(t, filepath.Join("/xdg", "veer"), got)
}

func TestResolveDefaultBaseDir_HomeDotConfigFallback(t *testing.T) {
	got, err := resolveDefaultBaseDir(envFunc(map[string]string{
		"HOME": "/home/u",
	}), "darwin")
	require.NoError(t, err)
	assert.Equal(t, filepath.Join("/home", "u", ".config", "veer"), got)
}

func TestResolveDefaultBaseDir_WindowsAppData(t *testing.T) {
	got, err := resolveDefaultBaseDir(envFunc(map[string]string{
		"APPDATA": `C:\Users\u\AppData\Roaming`,
	}), "windows")
	require.NoError(t, err)
	assert.Equal(t, filepath.Join(`C:\Users\u\AppData\Roaming`, "veer"), got)
}

func TestResolveDefaultBaseDir_NoEnvFails(t *testing.T) {
	_, err := resolveDefaultBaseDir(envFunc(map[string]string{}), "linux")
	require.Error(t, err)
}

func TestResolveDefaultBaseDir_WindowsNoAppDataFails(t *testing.T) {
	_, err := resolveDefaultBaseDir(envFunc(map[string]string{}), "windows")
	require.Error(t, err)
}

func TestResolveDefaultBaseDir_VEERHomeOnWindows(t *testing.T) {
	// Windows でも VEER_HOME が最優先される
	got, err := resolveDefaultBaseDir(envFunc(map[string]string{
		"VEER_HOME": `C:\veer-data`,
		"APPDATA":   `C:\AppData`,
	}), "windows")
	require.NoError(t, err)
	assert.Equal(t, `C:\veer-data`, got)
}

func TestResolveDefaultBaseDir_NoSuitableErrorMessage(t *testing.T) {
	_, err := resolveDefaultBaseDir(envFunc(map[string]string{}), "linux")
	require.Error(t, err)
	assert.True(t, errors.Is(err, errNoBaseDir),
		"error should wrap errNoBaseDir, got: %v", err)
}
