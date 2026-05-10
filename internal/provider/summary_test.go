package provider

import (
	"context"
	"errors"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// mockProvider は test 内で Summarize の挙動を検証するための Provider 実装。
type mockProvider struct {
	called      int
	lastRequest ChatRequest
	reply       string
	returnErr   error
}

func (m *mockProvider) Name() string { return "mock" }

func (m *mockProvider) Chat(_ context.Context, req ChatRequest) (ChatResponse, error) {
	m.called++
	m.lastRequest = req
	if m.returnErr != nil {
		return ChatResponse{}, m.returnErr
	}
	return ChatResponse{Reply: m.reply}, nil
}

var _ Provider = (*mockProvider)(nil)

func TestSummarize_EmptyMessages_NoCall(t *testing.T) {
	p := &mockProvider{reply: "should-not-be-used"}
	got, err := Summarize(context.Background(), p, nil)
	require.NoError(t, err)
	assert.Empty(t, got)
	assert.Zero(t, p.called, "Provider should NOT be called for empty messages")
}

func TestSummarize_ReturnsProviderReply(t *testing.T) {
	p := &mockProvider{reply: "ML はデータからパターンを学習する手法です。"}
	got, err := Summarize(context.Background(), p, []Message{
		{Role: RoleUser, Content: "ML とは？"},
		{Role: RoleAssistant, Content: "機械学習は..."},
	})
	require.NoError(t, err)
	assert.Equal(t, "ML はデータからパターンを学習する手法です。", got)
	assert.Equal(t, 1, p.called)
}

func TestSummarize_AppliesSummaryInstructionInSystem(t *testing.T) {
	p := &mockProvider{reply: "summary"}
	_, err := Summarize(context.Background(), p, []Message{
		{Role: RoleUser, Content: "x"},
	})
	require.NoError(t, err)
	require.NotEmpty(t, p.lastRequest.System)
	assert.Contains(t, p.lastRequest.System, "100")
	assert.Contains(t, p.lastRequest.System, "200")
	assert.Contains(t, p.lastRequest.System, "要約")
}

func TestSummarize_PassesMessagesThrough(t *testing.T) {
	p := &mockProvider{reply: "s"}
	msgs := []Message{
		{Role: RoleUser, Content: "u1"},
		{Role: RoleAssistant, Content: "a1"},
		{Role: RoleUser, Content: "u2"},
	}
	_, err := Summarize(context.Background(), p, msgs)
	require.NoError(t, err)
	assert.Equal(t, msgs, p.lastRequest.Messages)
}

func TestSummarize_GenerateTitleNotSet(t *testing.T) {
	p := &mockProvider{reply: "s"}
	_, err := Summarize(context.Background(), p, []Message{{Role: RoleUser, Content: "x"}})
	require.NoError(t, err)
	assert.False(t, p.lastRequest.GenerateTitle, "Summarize は title 抽出指示を入れない")
}

func TestSummarize_PropagatesError(t *testing.T) {
	want := errors.New("provider failure")
	p := &mockProvider{returnErr: want}
	_, err := Summarize(context.Background(), p, []Message{{Role: RoleUser, Content: "x"}})
	assert.ErrorIs(t, err, want)
}
