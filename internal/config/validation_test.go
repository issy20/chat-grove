package config

import (
	"errors"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestValidateProviderName_Valid(t *testing.T) {
	cases := []string{
		"claude",
		"openai",
		"groq",
		"ABC_123",
		"a-b-c",
		"a",
		"x_y-z",
	}
	for _, name := range cases {
		t.Run(name, func(t *testing.T) {
			assert.NoError(t, validateProviderName(name))
		})
	}
}

func TestValidateProviderName_Invalid(t *testing.T) {
	cases := []struct {
		name  string
		input string
	}{
		{"empty", ""},
		{"single dot", "."},
		{"double dot", ".."},
		{"path traversal", "../etc/passwd"},
		{"forward slash", "foo/bar"},
		{"backslash", "foo\\bar"},
		{"space", "foo bar"},
		{"japanese", "テスト"},
		{"emoji", "test🎉"},
		{"colon", "name:colon"},
		{"null byte", "foo\x00null"},
		{"newline", "foo\nbar"},
		{"asterisk", "foo*bar"},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			err := validateProviderName(tc.input)
			require.Error(t, err)
			assert.True(t, errors.Is(err, ErrInvalidProvider),
				"error should wrap ErrInvalidProvider, got: %v", err)
		})
	}
}
