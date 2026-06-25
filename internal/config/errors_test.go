package config_test

import (
	"errors"
	"strings"
	"testing"

	"github.com/issy20/chat-grove/internal/config"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestSentinelErrors_NotNilAndPrefixed(t *testing.T) {
	cases := []struct {
		name string
		err  error
	}{
		{"ErrKeyNotSet", config.ErrKeyNotSet},
		{"ErrInvalidArgument", config.ErrInvalidArgument},
		{"ErrCorrupted", config.ErrCorrupted},
		{"ErrVerifierNotConfigured", config.ErrVerifierNotConfigured},
		{"ErrInvalidProvider", config.ErrInvalidProvider},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			require.NotNil(t, tc.err)
			assert.True(t, strings.HasPrefix(tc.err.Error(), "config: "),
				"error message should start with 'config: ', got: %q", tc.err.Error())
		})
	}
}

func TestCorruptedError_WrapsSentinelAndContainsPathAndReason(t *testing.T) {
	e := &config.CorruptedError{
		Path:   "/test/config.json",
		Reason: "invalid character at offset 42",
	}

	assert.True(t, errors.Is(e, config.ErrCorrupted))
	msg := e.Error()
	assert.Contains(t, msg, "/test/config.json")
	assert.Contains(t, msg, "invalid character at offset 42")
}

func TestKeyNotSetError_WrapsSentinelAndContainsProvider(t *testing.T) {
	e := &config.KeyNotSetError{Provider: "claude"}

	assert.True(t, errors.Is(e, config.ErrKeyNotSet))
	assert.Contains(t, e.Error(), "claude")
}

func TestInvalidProviderError_WrapsSentinelAndContainsName(t *testing.T) {
	e := &config.InvalidProviderError{Name: "../etc/passwd"}

	assert.True(t, errors.Is(e, config.ErrInvalidProvider))
	assert.Contains(t, e.Error(), "../etc/passwd")
}
