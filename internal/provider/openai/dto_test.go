package openai

import (
	"testing"

	"github.com/issy20/chat-grove/internal/provider"

	"github.com/stretchr/testify/assert"
)

func TestToRequest_SystemBecomesFirstSystemMessage(t *testing.T) {
	got := toRequest(provider.ChatRequest{
		System:   "be helpful",
		Messages: []provider.Message{{Role: provider.RoleUser, Content: "hi"}},
	}, "default-model")
	require := assert.New(t)
	require.Equal("default-model", got.Model)
	require.Len(got.Messages, 2)
	require.Equal("system", got.Messages[0].Role)
	require.Equal("be helpful", got.Messages[0].Content)
	require.Equal("user", got.Messages[1].Role)
}

func TestToRequest_NoSystemNoSystemMessage(t *testing.T) {
	got := toRequest(provider.ChatRequest{
		Messages: []provider.Message{{Role: provider.RoleUser, Content: "x"}},
	}, "m")
	assert.Len(t, got.Messages, 1)
	assert.Equal(t, "user", got.Messages[0].Role)
}

func TestToRequest_DefaultModelWhenZero(t *testing.T) {
	got := toRequest(provider.ChatRequest{Messages: []provider.Message{{Role: "user", Content: "x"}}}, "default-model")
	assert.Equal(t, "default-model", got.Model)
}

func TestToRequest_ExplicitModelPreserved(t *testing.T) {
	got := toRequest(provider.ChatRequest{Model: "gpt-5", Messages: []provider.Message{{Role: "user", Content: "x"}}}, "default")
	assert.Equal(t, "gpt-5", got.Model)
}

func TestFromResponse_TakesFirstChoiceContent(t *testing.T) {
	r := chatCompletionResponse{
		Choices: []choice{
			{Message: oaiMessage{Role: "assistant", Content: "first"}},
			{Message: oaiMessage{Role: "assistant", Content: "second-ignored"}},
		},
	}
	assert.Equal(t, "first", fromResponse(r))
}

func TestFromResponse_EmptyChoices(t *testing.T) {
	assert.Empty(t, fromResponse(chatCompletionResponse{}))
}

func TestExtractErrorMessage_OpenAIErrorBody(t *testing.T) {
	b := []byte(`{"error":{"message":"invalid api key","type":"auth"}}`)
	assert.Equal(t, "invalid api key", extractErrorMessage(b))
}

func TestExtractErrorMessage_FallbackToRaw(t *testing.T) {
	b := []byte("plain text error")
	assert.Equal(t, "plain text error", extractErrorMessage(b))
}
