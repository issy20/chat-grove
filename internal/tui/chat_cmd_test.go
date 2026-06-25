package tui

import (
	"context"
	"errors"
	"testing"

	"github.com/issy20/chat-grove/internal/provider"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// providerStub は provider.Provider を任意の挙動で差し替えるテスト用 stub。
type providerStub struct {
	reply provider.ChatResponse
	err   error
	calls int
}

func (p *providerStub) Chat(ctx context.Context, req provider.ChatRequest) (provider.ChatResponse, error) {
	p.calls++
	if p.err != nil {
		return provider.ChatResponse{}, p.err
	}
	return p.reply, nil
}

func (p *providerStub) Name() string { return "stub" }

func TestChatCmd_Success_ReturnsReplyMsg(t *testing.T) {
	p := &providerStub{reply: provider.ChatResponse{Reply: "hello", SessionTitle: "ML"}}
	cmd := chatCmd(context.Background(), p, provider.ChatRequest{}, 7)
	require.NotNil(t, cmd)
	msg := cmd()
	got, ok := msg.(chatReplyMsg)
	require.True(t, ok, "want chatReplyMsg, got %T", msg)
	assert.Equal(t, uint64(7), got.Token)
	assert.Equal(t, "hello", got.Resp.Reply)
	assert.Equal(t, "ML", got.Resp.SessionTitle)
	assert.Equal(t, 1, p.calls)
}

func TestChatCmd_Error_ReturnsErrorMsg(t *testing.T) {
	wantErr := errors.New("boom")
	p := &providerStub{err: wantErr}
	cmd := chatCmd(context.Background(), p, provider.ChatRequest{}, 3)
	msg := cmd()
	got, ok := msg.(chatErrorMsg)
	require.True(t, ok, "want chatErrorMsg, got %T", msg)
	assert.Equal(t, uint64(3), got.Token)
	assert.Same(t, wantErr, got.Err)
}

func TestChatCmd_TokenPropagates(t *testing.T) {
	p := &providerStub{reply: provider.ChatResponse{Reply: "x"}}
	for _, tok := range []uint64{1, 42, 100, 9999} {
		cmd := chatCmd(context.Background(), p, provider.ChatRequest{}, tok)
		got := cmd().(chatReplyMsg)
		assert.Equal(t, tok, got.Token)
	}
}
