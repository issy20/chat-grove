package config

import (
	"errors"
	"testing"

	"github.com/issy20/chat-grove/internal/config/keychain"
	persistencefs "github.com/issy20/chat-grove/internal/persistence/fs"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// TestIntegration_KeychainHappyPath は典型的なユーザフローを memfs + memkc で
// 実行し、別 Manager インスタンスで再ロードしても設定が保たれていることを確認する。
//
// シナリオ: New → SetProvider → SetProviderConfig → SetAPIKey (keychain) →
// 別 Manager で New → 状態の完全一致 + キー取得成功。
func TestIntegration_KeychainHappyPath(t *testing.T) {
	mem := persistencefs.NewMem()
	mk := keychain.NewMem()

	// 第 1 セッション: 設定書き込み
	{
		m, err := New(WithBaseDir("/chat-grove"), WithFS(mem), WithKeychain(mk))
		require.NoError(t, err)

		require.NoError(t, m.SetProvider("claude"))
		require.NoError(t, m.SetProviderConfig("groq",
			ProviderConfig{Type: "openai-compat", Endpoint: "https://api.groq.com/openai/v1", Model: "llama-3.3"}))

		out, err := m.SetAPIKey("claude", "sk-ant-secret-1234567890")
		require.NoError(t, err)
		assert.True(t, out.UsedKeychain)
		assert.False(t, out.FallbackUsed)

		require.NoError(t, m.SetSummaryAuto(false))
	}

	// 第 2 セッション: 同じ baseDir で New し、状態を読み戻す
	m2, err := New(WithBaseDir("/chat-grove"), WithFS(mem), WithKeychain(mk))
	require.NoError(t, err)

	assert.Equal(t, "claude", m2.GetProvider())
	assert.False(t, m2.Snapshot().Summary.Auto)
	assert.Equal(t, "llama-3.3", m2.Snapshot().Providers["groq"].Model)

	got, err := m2.GetAPIKey("claude")
	require.NoError(t, err)
	assert.Equal(t, "sk-ant-secret-1234567890", got)

	// keychain にあるので config.json には書かれていない
	assert.NotContains(t, m2.Snapshot().APIKeys, "claude")
}

// TestIntegration_FallbackToConfigPersistence は keychain が常時失敗する状況で
// fallback 経由で API キーが config.json に保存され、別 Manager から取得できることを確認。
func TestIntegration_FallbackToConfigPersistence(t *testing.T) {
	mem := persistencefs.NewMem()
	failingKC := &failingKeychain{setErr: errors.New("backend offline")}

	{
		m, err := New(WithBaseDir("/chat-grove"), WithFS(mem), WithKeychain(failingKC))
		require.NoError(t, err)
		out, err := m.SetAPIKey("openai", "sk-fallback-abcdef")
		require.NoError(t, err)
		assert.True(t, out.FallbackUsed)
		assert.Contains(t, out.Reason, "backend offline")
	}

	// 別 Manager (キーチェーンは依然失敗するが config.json から取れる)
	m2, err := New(WithBaseDir("/chat-grove"), WithFS(mem), WithKeychain(failingKC))
	require.NoError(t, err)

	got, err := m2.GetAPIKey("openai")
	require.NoError(t, err)
	assert.Equal(t, "sk-fallback-abcdef", got)
}

// TestIntegration_DisplayConsistency は SetProviderConfig + SetAPIKey 後の
// Display 出力が全体的に整合していることを確認する。
func TestIntegration_DisplayConsistency(t *testing.T) {
	mem := persistencefs.NewMem()
	mk := keychain.NewMem()

	m, err := New(WithBaseDir("/chat-grove"), WithFS(mem), WithKeychain(mk))
	require.NoError(t, err)

	require.NoError(t, m.SetProvider("openai"))
	require.NoError(t, m.SetProviderConfig("groq",
		ProviderConfig{Type: "openai-compat", Endpoint: "https://api.groq.com/openai/v1"}))

	// claude → keychain, openai → config (フォールバック想定で直接書く)
	require.NoError(t, mk.Set("claude", "sk-ant-keychain-1234567890"))
	m.cfg.APIKeys = map[string]string{"openai": "sk-config-1234567890"}
	require.NoError(t, saveConfig(mem, "/chat-grove", m.cfg))

	di := m.Display()
	assert.Equal(t, "openai", di.Provider)
	assert.Equal(t, "openai-compat", di.Providers["groq"].Type)
	assert.Empty(t, di.Providers["groq"].APIKey)

	// claude (keychain)
	if st := di.APIKeyStatus["claude"]; assert.True(t, st.Set) {
		assert.Equal(t, "keychain", st.StorageType)
		assert.Equal(t, maskAPIKey("sk-ant-keychain-1234567890"), st.Masked)
	}
	// openai (config)
	if st := di.APIKeyStatus["openai"]; assert.True(t, st.Set) {
		assert.Equal(t, "config", st.StorageType)
		assert.Equal(t, maskAPIKey("sk-config-1234567890"), st.Masked)
	}
	// gemini (未設定)
	if st, ok := di.APIKeyStatus["gemini"]; assert.True(t, ok) {
		assert.False(t, st.Set)
	}
	// groq (cfg.Providers から派生)
	_, ok := di.APIKeyStatus["groq"]
	assert.True(t, ok)
}

// TestIntegration_SetProviderConfigRoundTripViaDisplay は ProviderConfig の
// 設定が Display 経由でも正しく見えることを確認する。
func TestIntegration_SetProviderConfigRoundTripViaDisplay(t *testing.T) {
	m, _, _ := newTestManager(t)
	pc := ProviderConfig{
		Type:     "openai-compat",
		Endpoint: "http://localhost:11434/v1",
		Model:    "llama3.2",
	}
	require.NoError(t, m.SetProviderConfig("ollama", pc))

	di := m.Display()
	got := di.Providers["ollama"]
	assert.Equal(t, pc.Type, got.Type)
	assert.Equal(t, pc.Endpoint, got.Endpoint)
	assert.Equal(t, pc.Model, got.Model)
	assert.Empty(t, got.APIKey, "Display は APIKey を必ず除外")
}
