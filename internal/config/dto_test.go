package config

import (
	"encoding/json"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestDefaultConfig_Values(t *testing.T) {
	c := defaultConfig()

	assert.Equal(t, 1, c.Version)
	assert.Equal(t, "", c.Provider, "Provider is empty by default; user must set")
	assert.Equal(t, 100, c.Session.MaxSessions)
	assert.Equal(t, 30, c.Session.AutoDeleteAfterDays)
	assert.True(t, c.Update.Notify)
	assert.Equal(t, "24h", c.Update.Interval)
	assert.True(t, c.Summary.Auto)
	assert.Empty(t, c.Providers)
	assert.Empty(t, c.APIKeys)
}

func TestConfig_JSONOmitEmpty_MinimalConfig(t *testing.T) {
	// 完全にデフォルト未設定の Config (zero value) → version のみが残る形
	var c Config
	c.Version = 1

	data, err := json.Marshal(c)
	require.NoError(t, err)

	str := string(data)
	assert.Contains(t, str, `"version":1`)
	// omitempty で省略されるべきフィールド
	assert.NotContains(t, str, `"provider"`)
	assert.NotContains(t, str, `"providers"`)
	assert.NotContains(t, str, `"apiKeys"`)
}

func TestConfig_JSONIncludesPopulatedFields(t *testing.T) {
	c := Config{
		Version:  1,
		Provider: "claude",
		Providers: map[string]ProviderConfig{
			"groq": {Type: "openai-compat", Endpoint: "https://api.groq.com/openai/v1", Model: "llama-3.3"},
		},
		Session: SessionConfig{MaxSessions: 100, AutoDeleteAfterDays: 30},
		Update:  UpdateConfig{Notify: true, Interval: "24h"},
		Summary: SummaryConfig{Auto: true},
		APIKeys: map[string]string{"openai": "sk-xxx"},
	}

	data, err := json.Marshal(c)
	require.NoError(t, err)

	str := string(data)
	for _, want := range []string{
		`"provider":"claude"`,
		`"providers"`,
		`"groq"`,
		`"openai-compat"`,
		`"endpoint":"https://api.groq.com/openai/v1"`,
		`"model":"llama-3.3"`,
		`"session"`,
		`"update"`,
		`"summary"`,
		`"apiKeys"`,
	} {
		assert.Contains(t, str, want)
	}
}

func TestConfig_RoundTrip_Default(t *testing.T) {
	original := defaultConfig()

	data, err := json.Marshal(original)
	require.NoError(t, err)

	var restored Config
	require.NoError(t, json.Unmarshal(data, &restored))

	// マップは nil と空マップが等価扱いされない場合があるため個別比較
	assert.Equal(t, original.Version, restored.Version)
	assert.Equal(t, original.Session, restored.Session)
	assert.Equal(t, original.Update, restored.Update)
	assert.Equal(t, original.Summary, restored.Summary)
}

func TestConfig_RoundTrip_FullyPopulated(t *testing.T) {
	original := Config{
		Version:  1,
		Provider: "claude",
		Providers: map[string]ProviderConfig{
			"ollama": {
				Type:     "openai-compat",
				Endpoint: "http://localhost:11434/v1",
				Model:    "llama3.2",
				APIKey:   "ollama",
			},
		},
		Session: SessionConfig{MaxSessions: 50, AutoDeleteAfterDays: 14},
		Update:  UpdateConfig{Notify: false, Interval: "12h"},
		Summary: SummaryConfig{Auto: false},
		APIKeys: map[string]string{"openai": "sk-fallback"},
	}

	data, err := json.Marshal(original)
	require.NoError(t, err)

	var restored Config
	require.NoError(t, json.Unmarshal(data, &restored))

	assert.Equal(t, original, restored, "round-trip should preserve all fields")
}

func TestProviderConfig_OmitsEmptyOptionalFields(t *testing.T) {
	pc := ProviderConfig{Type: "openai-compat"}

	data, err := json.Marshal(pc)
	require.NoError(t, err)

	str := string(data)
	assert.Contains(t, str, `"type":"openai-compat"`)
	assert.NotContains(t, str, `"endpoint"`)
	assert.NotContains(t, str, `"model"`)
	assert.NotContains(t, str, `"apiKey"`)
}

func TestConfig_NilAPIKeysOmitted(t *testing.T) {
	c := Config{Version: 1, APIKeys: nil}

	data, err := json.Marshal(c)
	require.NoError(t, err)
	assert.NotContains(t, string(data), `"apiKeys"`)
}
