package persistence_test

import (
	"errors"
	"strings"
	"testing"

	"github.com/issy20/chat-grove/internal/persistence"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestSentinelErrors_NotNilAndPrefixed(t *testing.T) {
	cases := []struct {
		name string
		err  error
	}{
		{"ErrNotFound", persistence.ErrNotFound},
		{"ErrCorrupted", persistence.ErrCorrupted},
		{"ErrInvalidID", persistence.ErrInvalidID},
		{"ErrIO", persistence.ErrIO},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			require.NotNil(t, tc.err)
			assert.True(t, strings.HasPrefix(tc.err.Error(), "persistence: "),
				"error message should start with 'persistence: ', got: %q", tc.err.Error())
		})
	}
}

func TestNotFoundError_WrapsSentinelAndContainsID(t *testing.T) {
	e := &persistence.NotFoundError{SessionID: "2026-05-05_abcd1234"}

	assert.True(t, errors.Is(e, persistence.ErrNotFound),
		"NotFoundError should wrap ErrNotFound")
	assert.Contains(t, e.Error(), "2026-05-05_abcd1234")
}

func TestCorruptedError_WrapsSentinelAndContainsIDAndReason(t *testing.T) {
	e := &persistence.CorruptedError{
		SessionID: "2026-05-05_xxxxxxxx",
		Reason:    "session.json: invalid character",
	}

	assert.True(t, errors.Is(e, persistence.ErrCorrupted))
	msg := e.Error()
	assert.Contains(t, msg, "2026-05-05_xxxxxxxx")
	assert.Contains(t, msg, "invalid character")
}

func TestInvalidIDError_WrapsSentinelAndContainsID(t *testing.T) {
	e := &persistence.InvalidIDError{ID: "../../../etc/passwd"}

	assert.True(t, errors.Is(e, persistence.ErrInvalidID))
	assert.Contains(t, e.Error(), "../../../etc/passwd")
}
