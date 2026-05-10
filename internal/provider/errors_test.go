package provider

import (
	"errors"
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestSentinels_NonNilAndPrefixed(t *testing.T) {
	for _, e := range []error{
		ErrAuth, ErrRateLimit, ErrServer, ErrNetwork, ErrMalformedResponse, ErrUnknownProvider,
	} {
		require.NotNil(t, e)
		assert.True(t, strings.HasPrefix(e.Error(), "provider: "),
			"sentinel error message should start with 'provider: ', got: %q", e.Error())
	}
}

func TestProviderError_UnwrapToCode(t *testing.T) {
	pe := &ProviderError{Provider: "claude", Code: ErrAuth, StatusCode: 401, Message: "invalid key"}
	assert.True(t, errors.Is(pe, ErrAuth))

	var got *ProviderError
	require.True(t, errors.As(pe, &got))
	assert.Equal(t, "claude", got.Provider)
	assert.Equal(t, 401, got.StatusCode)
}

func TestProviderError_ErrorString(t *testing.T) {
	pe := &ProviderError{Provider: "openai", Code: ErrRateLimit, StatusCode: 429, Message: "too many requests"}
	s := pe.Error()
	assert.Contains(t, s, "openai")
	assert.Contains(t, s, "429")
	assert.Contains(t, s, "too many requests")
}

func TestProviderError_ErrorString_NoStatusCode(t *testing.T) {
	pe := &ProviderError{Provider: "claude", Code: ErrNetwork, Message: "dns lookup failed"}
	s := pe.Error()
	assert.Contains(t, s, "claude")
	assert.Contains(t, s, "dns lookup failed")
	assert.NotContains(t, s, " 0 ", "status 0 should not appear in message")
}

func TestClassifyStatus_Table(t *testing.T) {
	cases := []struct {
		status int
		want   error
	}{
		{200, nil},
		{201, nil},
		{204, nil},
		{299, nil},
		{401, ErrAuth},
		{403, ErrAuth},
		{429, ErrRateLimit},
		{500, ErrServer},
		{502, ErrServer},
		{503, ErrServer},
		{504, ErrServer},
		{418, ErrServer}, // unknown 4xx fallback
		{451, ErrServer},
		{400, ErrServer}, // 400 fallback
	}
	for _, tc := range cases {
		t.Run("", func(t *testing.T) {
			got := ClassifyStatus(tc.status)
			if tc.want == nil {
				assert.NoError(t, got)
				return
			}
			assert.True(t, errors.Is(got, tc.want),
				"status %d: want %v, got %v", tc.status, tc.want, got)
		})
	}
}
