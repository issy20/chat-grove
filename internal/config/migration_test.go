package config

import (
	"path/filepath"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestLegacyMigrationDirs_HomeBased(t *testing.T) {
	env := func(k string) string {
		if k == "HOME" {
			return "/home/u"
		}
		return ""
	}
	newDir, oldDir, ok, err := legacyMigrationDirs(env, "linux")
	require.NoError(t, err)
	assert.True(t, ok)
	assert.Equal(t, filepath.Join("/home/u", ".config", "chat-grove"), newDir)
	assert.Equal(t, filepath.Join("/home/u", ".config", "veer"), oldDir,
		"同じ親ディレクトリ配下の veer が移行元")
}

func TestLegacyMigrationDirs_WindowsAppData(t *testing.T) {
	env := func(k string) string {
		if k == "APPDATA" {
			return `C:\Users\u\AppData\Roaming`
		}
		return ""
	}
	newDir, oldDir, ok, err := legacyMigrationDirs(env, "windows")
	require.NoError(t, err)
	assert.True(t, ok)
	assert.Equal(t, filepath.Join(`C:\Users\u\AppData\Roaming`, "chat-grove"), newDir)
	assert.Equal(t, filepath.Join(`C:\Users\u\AppData\Roaming`, "veer"), oldDir)
}

func TestLegacyMigrationDirs_CustomHomeNotDerivable(t *testing.T) {
	// CHATGROVE_HOME が任意パス (basename != chat-grove) の場合、レガシー位置を
	// 機械的に導出できないので ok=false (移行はスキップ)。
	env := func(k string) string {
		if k == "CHATGROVE_HOME" {
			return "/custom/data-dir"
		}
		return ""
	}
	_, _, ok, err := legacyMigrationDirs(env, "linux")
	require.NoError(t, err)
	assert.False(t, ok, "basename が chat-grove でないと移行元を導出しない")
}

func TestLegacyMigrationDirs_ResolveError(t *testing.T) {
	env := func(string) string { return "" } // 何も設定なし
	_, _, ok, err := legacyMigrationDirs(env, "linux")
	require.Error(t, err)
	assert.False(t, ok)
}
