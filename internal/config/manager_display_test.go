package config

import (
	"errors"
	"testing"

	"github.com/issy20/chat-grove/internal/config/keychain"
	persistencefs "github.com/issy20/chat-grove/internal/persistence/fs"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// assertAnyError は failingKeychain に渡すエラー値を作る簡易ヘルパ。
func assertAnyError(msg string) error { return errors.New(msg) }

func TestDisplay_KeychainKeyForKnownProvider(t *testing.T) {
	m, _, mk := newTestManager(t)
	require.NoError(t, mk.Set("claude", "sk-ant-api01-abcdefghijklmnop"))

	di := m.Display()
	st, ok := di.APIKeyStatus["claude"]
	require.True(t, ok, "claude should be in APIKeyStatus")
	assert.True(t, st.Set)
	assert.Equal(t, "keychain", st.StorageType)
	assert.Equal(t, maskAPIKey("sk-ant-api01-abcdefghijklmnop"), st.Masked)
}

func TestDisplay_ConfigFallbackKey(t *testing.T) {
	mem := persistencefs.NewMem()
	require.NoError(t, mem.MkdirAll("/chat-grove", 0o700))
	require.NoError(t, mem.WriteFile("/chat-grove/config.json",
		[]byte(`{"version":1,"apiKeys":{"openai":"sk-fallback-1234567890"}}`), 0o600))

	m, err := New(WithBaseDir("/chat-grove"), WithFS(mem), WithKeychain(keychain.NewMem()))
	require.NoError(t, err)

	di := m.Display()
	st, ok := di.APIKeyStatus["openai"]
	require.True(t, ok)
	assert.True(t, st.Set)
	assert.Equal(t, "config", st.StorageType)
	assert.Equal(t, maskAPIKey("sk-fallback-1234567890"), st.Masked)
}

func TestDisplay_UnsetKnownProviderHasSetFalse(t *testing.T) {
	m, _, _ := newTestManager(t)
	di := m.Display()

	st, ok := di.APIKeyStatus["claude"]
	require.True(t, ok, "known provider should always appear in APIKeyStatus")
	assert.False(t, st.Set)
	assert.Empty(t, st.Masked)
	assert.Empty(t, st.StorageType)
}

func TestDisplay_KnownProvidersAlwaysIncluded(t *testing.T) {
	m, _, _ := newTestManager(t)
	di := m.Display()
	// design.md / spec で固定されている既知プロバイダー
	for _, p := range []string{"claude", "openai", "gemini"} {
		_, ok := di.APIKeyStatus[p]
		assert.True(t, ok, "%s should be in APIKeyStatus", p)
	}
}

func TestDisplay_CustomProviderInProvidersMapIsIncluded(t *testing.T) {
	m, _, _ := newTestManager(t)
	require.NoError(t, m.SetProviderConfig("groq",
		ProviderConfig{Type: "openai-compat", Endpoint: "https://api.groq.com/openai/v1"}))

	di := m.Display()
	_, ok := di.APIKeyStatus["groq"]
	assert.True(t, ok, "providers-map entry should appear in APIKeyStatus")
}

func TestDisplay_StripsAPIKeyFromProvidersCopy(t *testing.T) {
	mem := persistencefs.NewMem()
	require.NoError(t, mem.MkdirAll("/chat-grove", 0o700))
	// ProviderConfig.APIKey を直接設定 (フォールバック想定)
	require.NoError(t, mem.WriteFile("/chat-grove/config.json", []byte(`{
	  "version": 1,
	  "providers": {"groq": {"type": "openai-compat", "apiKey": "should-not-leak"}}
	}`), 0o600))

	m, err := New(WithBaseDir("/chat-grove"), WithFS(mem), WithKeychain(keychain.NewMem()))
	require.NoError(t, err)

	di := m.Display()
	pc, ok := di.Providers["groq"]
	require.True(t, ok)
	assert.Empty(t, pc.APIKey, "DisplayInfo.Providers must not leak APIKey field")
	assert.Equal(t, "openai-compat", pc.Type, "other fields preserved")
}

func TestDisplay_MutatingDoesNotAffectManager(t *testing.T) {
	m, _, _ := newTestManager(t)
	require.NoError(t, m.SetProvider("claude"))
	require.NoError(t, m.SetProviderConfig("groq", ProviderConfig{Type: "openai-compat"}))

	di := m.Display()
	di.Provider = "MUTATED"
	di.Providers["groq"] = ProviderConfig{Type: "MUTATED"}
	di.APIKeyStatus["claude"] = APIKeyStatus{Set: true, Masked: "MUTATED", StorageType: "MUTATED"}
	di.Summary.Auto = !di.Summary.Auto

	// 内部状態は無影響
	assert.Equal(t, "claude", m.GetProvider())
	assert.Equal(t, "openai-compat", m.Snapshot().Providers["groq"].Type)
	assert.True(t, m.Snapshot().Summary.Auto)
}

func TestDisplay_KeychainErrorTreatedAsUnset(t *testing.T) {
	mem := persistencefs.NewMem()
	require.NoError(t, mem.MkdirAll("/chat-grove", 0o700))
	failingKC := &failingKeychain{getErr: assertAnyError("keychain backend down")}

	m, err := New(WithBaseDir("/chat-grove"), WithFS(mem), WithKeychain(failingKC))
	require.NoError(t, err)

	di := m.Display()
	st := di.APIKeyStatus["claude"]
	assert.False(t, st.Set, "non-NotFound keychain errors should fall back to Set=false")
	assert.Empty(t, st.StorageType)
}

func TestDisplay_CopiesProviderSummary(t *testing.T) {
	m, _, _ := newTestManager(t)
	require.NoError(t, m.SetProvider("openai"))
	require.NoError(t, m.SetSummaryAuto(false))

	di := m.Display()
	assert.Equal(t, "openai", di.Provider)
	assert.False(t, di.Summary.Auto)
}
