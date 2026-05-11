package cli

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestParseDottedKey_ValidCases(t *testing.T) {
	cases := []struct {
		input        string
		wantTarget   keyTarget
		wantProvider string
	}{
		{"provider", targetProvider, ""},
		{"summary.auto", targetSummaryAuto, ""},
		{"custom.endpoint", targetCustomEndpoint, ""},
		{"custom.model", targetCustomModel, ""},
		{"apikey.claude", targetAPIKey, "claude"},
		{"apikey.openai", targetAPIKey, "openai"},
		{"apikey.groq", targetAPIKey, "groq"},
		{"model.claude", targetModel, "claude"},
		{"model.groq", targetModel, "groq"},
	}
	for _, tc := range cases {
		t.Run(tc.input, func(t *testing.T) {
			got, err := parseDottedKey(tc.input)
			require.NoError(t, err)
			assert.Equal(t, tc.wantTarget, got.target, "target")
			assert.Equal(t, tc.wantProvider, got.provider, "provider")
		})
	}
}

func TestParseDottedKey_InvalidCases(t *testing.T) {
	cases := []string{
		"",            // 空
		"apikey",      // dot なし
		"model",       // dot なし
		"apikey.",     // provider 空
		"model.",      // provider 空
		"apikey.X.Y",  // 3 段
		"foo.bar",     // 未知 prefix
		"summary.notify", // summary 配下に notify はない
		"custom.foo",  // custom 配下に endpoint/model 以外
		"PROVIDER",    // 大文字 (現状仕様は小文字のみ)
	}
	for _, in := range cases {
		t.Run(in, func(t *testing.T) {
			_, err := parseDottedKey(in)
			require.Error(t, err, "input %q should be invalid", in)
		})
	}
}

func TestParseDottedKey_ErrorMessageContainsInput(t *testing.T) {
	_, err := parseDottedKey("foo.bar")
	require.Error(t, err)
	assert.Contains(t, err.Error(), "foo.bar")
}
