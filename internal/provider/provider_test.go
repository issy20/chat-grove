package provider

import (
	"context"
	"reflect"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestProviderInterface_HasOnlyChatAndName(t *testing.T) {
	pt := reflect.TypeOf((*Provider)(nil)).Elem()
	require.Equal(t, 2, pt.NumMethod(), "Provider should expose exactly 2 methods")

	// Chat
	chat, ok := pt.MethodByName("Chat")
	require.True(t, ok, "Provider must have Chat method")
	require.Equal(t, 2, chat.Type.NumIn(), "Chat takes ctx + req")
	require.Equal(t, 2, chat.Type.NumOut(), "Chat returns (ChatResponse, error)")
	ctxT := reflect.TypeOf((*context.Context)(nil)).Elem()
	assert.True(t, chat.Type.In(0).Implements(ctxT))
	assert.Equal(t, reflect.TypeOf(ChatRequest{}), chat.Type.In(1))
	assert.Equal(t, reflect.TypeOf(ChatResponse{}), chat.Type.Out(0))
	errT := reflect.TypeOf((*error)(nil)).Elem()
	assert.Equal(t, errT, chat.Type.Out(1))

	// Name
	name, ok := pt.MethodByName("Name")
	require.True(t, ok)
	assert.Equal(t, 0, name.Type.NumIn())
	assert.Equal(t, 1, name.Type.NumOut())
	assert.Equal(t, reflect.TypeOf(""), name.Type.Out(0))
}

func TestRoleConstants(t *testing.T) {
	assert.Equal(t, "user", RoleUser)
	assert.Equal(t, "assistant", RoleAssistant)
}

func TestRoleConstants_TableDriven(t *testing.T) {
	cases := []struct {
		role    string
		valid   bool
	}{
		{RoleUser, true},
		{RoleAssistant, true},
		{"system", false},
		{"", false},
		{"USER", false},
	}
	for _, tc := range cases {
		t.Run(tc.role, func(t *testing.T) {
			got := tc.role == RoleUser || tc.role == RoleAssistant
			assert.Equal(t, tc.valid, got)
		})
	}
}

func TestZeroValues_Usable(t *testing.T) {
	var req ChatRequest
	assert.Empty(t, req.System)
	assert.Empty(t, req.Messages)
	assert.Empty(t, req.Model)
	assert.Zero(t, req.MaxTokens)
	assert.False(t, req.GenerateTitle)

	var resp ChatResponse
	assert.Empty(t, resp.Reply)
	assert.Empty(t, resp.SessionTitle)

	var msg Message
	assert.Empty(t, msg.Role)
	assert.Empty(t, msg.Content)
}

func TestMessage_Construction(t *testing.T) {
	m := Message{Role: RoleUser, Content: "hello"}
	assert.Equal(t, "user", m.Role)
	assert.Equal(t, "hello", m.Content)
}
