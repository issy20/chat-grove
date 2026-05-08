package domain

import (
	"errors"
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestSentinelErrors_NotNilAndPrefixed(t *testing.T) {
	cases := []struct {
		name string
		err  error
	}{
		{"ErrInvalidTitle", ErrInvalidTitle},
		{"ErrInvalidRole", ErrInvalidRole},
		{"ErrNotFound", ErrNotFound},
		{"ErrAmbiguous", ErrAmbiguous},
		{"ErrRootForbidden", ErrRootForbidden},
		{"ErrAlreadyAtRoot", ErrAlreadyAtRoot},
		{"ErrInconsistentSnapshot", ErrInconsistentSnapshot},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			require.NotNil(t, tc.err)
			assert.True(t, strings.HasPrefix(tc.err.Error(), "domain: "),
				"error message should start with 'domain: ', got: %q", tc.err.Error())
		})
	}
}

func TestNotFoundError_WrapsErrNotFound(t *testing.T) {
	e := &NotFoundError{Query: "id=5", Suggestions: []string{"foo", "bar"}}
	assert.True(t, errors.Is(e, ErrNotFound), "NotFoundError should wrap ErrNotFound")
}

func TestNotFoundError_MessageContainsQueryAndSuggestions(t *testing.T) {
	e := &NotFoundError{
		Query:       "title=missing",
		Suggestions: []string{"alpha", "beta", "gamma"},
	}
	msg := e.Error()
	assert.Contains(t, msg, "title=missing")
	assert.Contains(t, msg, "alpha")
	assert.Contains(t, msg, "beta")
	assert.Contains(t, msg, "gamma")
}

func TestNotFoundError_MessageWithoutSuggestions(t *testing.T) {
	e := &NotFoundError{Query: "id=99"}
	msg := e.Error()
	assert.Contains(t, msg, "id=99")
}

func TestAmbiguousError_WrapsErrAmbiguous(t *testing.T) {
	e := &AmbiguousError{Title: "dup", CandidateIDs: []NodeID{1, 2}}
	assert.True(t, errors.Is(e, ErrAmbiguous), "AmbiguousError should wrap ErrAmbiguous")
}

func TestAmbiguousError_MessageContainsTitleAndIDs(t *testing.T) {
	e := &AmbiguousError{
		Title:        "duplicate",
		CandidateIDs: []NodeID{3, 7, 12},
	}
	msg := e.Error()
	assert.Contains(t, msg, "duplicate")
	assert.Contains(t, msg, "3")
	assert.Contains(t, msg, "7")
	assert.Contains(t, msg, "12")
}

// Task 3 で message.go の仮実装を sentinel に差し替えるためのテスト
func TestNewMessage_InvalidRoleUsesSentinel(t *testing.T) {
	_, err := NewMessage(Role("invalid"), "x")
	require.Error(t, err)
	assert.True(t, errors.Is(err, ErrInvalidRole),
		"NewMessage with invalid role should return error wrapping ErrInvalidRole, got: %v", err)
}
