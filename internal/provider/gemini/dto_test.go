package gemini

import (
	"testing"

	"github.com/issy20/chat-grove/internal/provider"

	"github.com/stretchr/testify/assert"
)

func TestRoleToGemini(t *testing.T) {
	assert.Equal(t, "user", roleToGemini(provider.RoleUser))
	assert.Equal(t, "model", roleToGemini(provider.RoleAssistant))
	assert.Equal(t, "passthrough", roleToGemini("passthrough"))
}

func TestToRequest_AssistantBecomesModel(t *testing.T) {
	got := toRequest(provider.ChatRequest{
		Messages: []provider.Message{
			{Role: provider.RoleUser, Content: "u"},
			{Role: provider.RoleAssistant, Content: "a"},
		},
	})
	require := assert.New(t)
	require.Len(got.Contents, 2)
	require.Equal("user", got.Contents[0].Role)
	require.Equal("u", got.Contents[0].Parts[0].Text)
	require.Equal("model", got.Contents[1].Role)
	require.Equal("a", got.Contents[1].Parts[0].Text)
	require.Nil(got.SystemInstruction)
}

func TestToRequest_SystemGoesToSystemInstruction(t *testing.T) {
	got := toRequest(provider.ChatRequest{
		System:   "be helpful",
		Messages: []provider.Message{{Role: "user", Content: "x"}},
	})
	if assert.NotNil(t, got.SystemInstruction) {
		assert.Equal(t, "be helpful", got.SystemInstruction.Parts[0].Text)
	}
}

func TestFromResponse_TakesFirstCandidatePartsConcatenated(t *testing.T) {
	r := generateContentResponse{
		Candidates: []candidate{
			{Content: geminiContent{Parts: []geminiPart{{Text: "hello, "}, {Text: "world"}}}},
			{Content: geminiContent{Parts: []geminiPart{{Text: "ignored"}}}},
		},
	}
	assert.Equal(t, "hello, world", fromResponse(r))
}

func TestFromResponse_EmptyCandidates(t *testing.T) {
	assert.Empty(t, fromResponse(generateContentResponse{}))
}

func TestFromResponse_EmptyParts(t *testing.T) {
	r := generateContentResponse{Candidates: []candidate{{Content: geminiContent{}}}}
	assert.Empty(t, fromResponse(r))
}

func TestExtractErrorMessage_GeminiErrorBody(t *testing.T) {
	b := []byte(`{"error":{"code":401,"message":"API key not valid","status":"UNAUTHENTICATED"}}`)
	assert.Equal(t, "API key not valid", extractErrorMessage(b))
}
