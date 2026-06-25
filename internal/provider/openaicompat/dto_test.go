package openaicompat

import (
	"testing"

	"github.com/issy20/chat-grove/internal/provider"

	"github.com/stretchr/testify/assert"
)

func TestToRequest_SystemBecomesFirstSystemRole(t *testing.T) {
	got := toRequest(provider.ChatRequest{
		System:   "be brief",
		Messages: []provider.Message{{Role: provider.RoleUser, Content: "hi"}},
	}, "default-model")
	require := assert.New(t)
	require.Equal("default-model", got.Model)
	require.Len(got.Messages, 2)
	require.Equal("system", got.Messages[0].Role)
	require.Equal("user", got.Messages[1].Role)
}

func TestToRequest_ExplicitModelOverridesDefault(t *testing.T) {
	got := toRequest(provider.ChatRequest{
		Model:    "explicit",
		Messages: []provider.Message{{Role: "user", Content: "x"}},
	}, "default-model")
	assert.Equal(t, "explicit", got.Model)
}

func TestFromResponse_TakesFirstChoice(t *testing.T) {
	r := chatCompletionResponse{
		Choices: []choice{{Message: oaiMessage{Role: "assistant", Content: "abc"}}},
	}
	assert.Equal(t, "abc", fromResponse(r))
}

func TestFromResponse_EmptyChoices(t *testing.T) {
	assert.Empty(t, fromResponse(chatCompletionResponse{}))
}

func TestExtractErrorMessage_ParsedAndFallback(t *testing.T) {
	assert.Equal(t, "boom", extractErrorMessage([]byte(`{"error":{"message":"boom"}}`)))
	assert.Equal(t, "raw", extractErrorMessage([]byte("raw")))
}
