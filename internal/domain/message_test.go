package domain

import (
	"errors"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestRole_Valid(t *testing.T) {
	cases := []struct {
		name string
		role Role
		want bool
	}{
		{"RoleUser is valid", RoleUser, true},
		{"RoleAssistant is valid", RoleAssistant, true},
		{"empty string is invalid", Role(""), false},
		{"system is invalid", Role("system"), false},
		{"capitalized User is invalid", Role("User"), false},
		{"random string is invalid", Role("foo"), false},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			assert.Equal(t, tc.want, tc.role.Valid())
		})
	}
}

func TestNewMessage_Success(t *testing.T) {
	cases := []struct {
		name    string
		role    Role
		content string
	}{
		{"user message", RoleUser, "hello"},
		{"assistant message", RoleAssistant, "world"},
		{"empty content is allowed", RoleUser, ""},
		{"multiline content", RoleAssistant, "line1\nline2"},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			msg, err := NewMessage(tc.role, tc.content)
			require.NoError(t, err)
			assert.Equal(t, tc.role, msg.Role)
			assert.Equal(t, tc.content, msg.Content)
		})
	}
}

func TestNewMessage_InvalidRole(t *testing.T) {
	cases := []struct {
		name string
		role Role
	}{
		{"empty role", Role("")},
		{"system role", Role("system")},
		{"unknown role", Role("foo")},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			_, err := NewMessage(tc.role, "content")
			require.Error(t, err)
			assert.True(t, errors.Is(err, ErrInvalidRole),
				"error should wrap ErrInvalidRole, got: %v", err)
		})
	}
}
