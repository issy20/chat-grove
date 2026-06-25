package claude

import (
	"testing"

	"github.com/issy20/chat-grove/internal/provider"

	"github.com/stretchr/testify/assert"
)

func TestToRequest_DefaultsAppliedWhenZero(t *testing.T) {
	got := toRequest(provider.ChatRequest{
		System:   "sys",
		Messages: []provider.Message{{Role: provider.RoleUser, Content: "hi"}},
	}, "default-model", 4096)
	assert.Equal(t, "default-model", got.Model)
	assert.Equal(t, 4096, got.MaxTokens)
	assert.Equal(t, "sys", got.System)
	assert.Len(t, got.Messages, 1)
	assert.Equal(t, "user", got.Messages[0].Role)
}

func TestToRequest_OverridesPreserved(t *testing.T) {
	got := toRequest(provider.ChatRequest{
		Model:     "explicit",
		MaxTokens: 100,
		Messages:  []provider.Message{{Role: provider.RoleAssistant, Content: "x"}},
	}, "default", 4096)
	assert.Equal(t, "explicit", got.Model)
	assert.Equal(t, 100, got.MaxTokens)
}

func TestToRequest_EmptySystemOmittedByJSONTag(t *testing.T) {
	got := toRequest(provider.ChatRequest{
		Messages: []provider.Message{{Role: provider.RoleUser, Content: "x"}},
	}, "m", 4096)
	assert.Empty(t, got.System)
}

func TestFromResponse_ConcatTextBlocks(t *testing.T) {
	r := messagesResponse{
		Content: []contentBlock{
			{Type: "text", Text: "Hello, "},
			{Type: "text", Text: "world!"},
			{Type: "tool_use", Text: "ignored"}, // text 以外は除外
		},
	}
	assert.Equal(t, "Hello, world!", fromResponse(r))
}

func TestFromResponse_EmptyContent(t *testing.T) {
	assert.Empty(t, fromResponse(messagesResponse{}))
}

func TestExtractErrorMessage_AnthropicErrorBody(t *testing.T) {
	b := []byte(`{"type":"error","error":{"type":"authentication_error","message":"invalid x-api-key"}}`)
	assert.Equal(t, "invalid x-api-key", extractErrorMessage(b))
}

func TestExtractErrorMessage_FallbackToTruncatedRaw(t *testing.T) {
	b := []byte("not json garbage")
	assert.Equal(t, "not json garbage", extractErrorMessage(b))
}

func TestTruncate(t *testing.T) {
	assert.Equal(t, "abc", truncate("abc", 5))
	assert.Equal(t, "abcde...", truncate("abcdefgh", 5))
}
