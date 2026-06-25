package tui

import (
	"context"
	"errors"
	"testing"

	"github.com/issy20/chat-grove/internal/provider"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestSummaryCmd_Success(t *testing.T) {
	p := &providerStub{reply: provider.ChatResponse{Reply: "要約テキスト"}}
	msgs := []provider.Message{{Role: provider.RoleUser, Content: "hi"}}
	cmd := summaryCmd(context.Background(), p, msgs, 5, 9)
	msg := cmd()
	got, ok := msg.(summaryDoneMsg)
	require.True(t, ok, "want summaryDoneMsg, got %T", msg)
	assert.Equal(t, uint64(9), got.Token)
	assert.Equal(t, int64(5), int64(got.Target))
	assert.Equal(t, "要約テキスト", got.Text)
}

func TestSummaryCmd_Error(t *testing.T) {
	wantErr := errors.New("api down")
	p := &providerStub{err: wantErr}
	msgs := []provider.Message{{Role: provider.RoleUser, Content: "hi"}}
	cmd := summaryCmd(context.Background(), p, msgs, 3, 11)
	msg := cmd()
	got, ok := msg.(summaryErrorMsg)
	require.True(t, ok, "want summaryErrorMsg, got %T", msg)
	assert.Equal(t, uint64(11), got.Token)
	assert.Same(t, wantErr, got.Err)
}

func TestSummaryCmd_EmptyMessages_NoProviderCall(t *testing.T) {
	// provider.Summarize は messages 空なら "" を返し、Provider を呼ばない仕様
	p := &providerStub{}
	cmd := summaryCmd(context.Background(), p, nil, 1, 2)
	msg := cmd()
	got, ok := msg.(summaryDoneMsg)
	require.True(t, ok)
	assert.Equal(t, "", got.Text)
	assert.Equal(t, 0, p.calls)
}
