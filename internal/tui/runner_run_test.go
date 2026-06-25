package tui

import (
	"bytes"
	"context"
	"io"
	"testing"
	"time"

	"github.com/issy20/chat-grove/internal/cli"

	"github.com/stretchr/testify/require"
)

// TestRunner_Run_PreCanceledContext_ReturnsQuickly は ctx が既にキャンセル済みの
// 状態で Run を呼ぶと、Bubble Tea プログラムが即座に終了することを確認する。
func TestRunner_Run_PreCanceledContext_ReturnsQuickly(t *testing.T) {
	mgr := newTestConfigManager(t)
	require.NoError(t, mgr.SetProvider("claude"))
	{
		_, err := mgr.SetAPIKey("claude", "sk-ant-test-key")
		require.NoError(t, err)
	}
	repo := newTestRepo(t)

	var stdin io.Reader = bytes.NewReader(nil) // EOF を返す入力
	var stdout bytes.Buffer

	r, err := NewRunner(
		WithResolver(stubOKResolver{}),
		WithRepository(repo),
		WithConfigManager(mgr),
		WithInput(stdin),
		WithOutput(&stdout),
	)
	require.NoError(t, err)

	ctx, cancel := context.WithCancel(context.Background())
	cancel() // 起動前にキャンセル

	done := make(chan error, 1)
	go func() {
		done <- r.Run(ctx, cli.RunOpts{IsNew: true})
	}()
	select {
	case <-done:
		// 即終了。エラー有無は問わない (ctx.Canceled or nil どちらも許容)
	case <-time.After(3 * time.Second):
		t.Fatal("Run did not return within 3 seconds after ctx cancel")
	}
}

// TestRunner_Run_SessionPersisted は IsNew=true で起動した直後に
// repo にセッションが保存されていることを setupModel 経由で確認する。
// Bubble Tea 起動自体は ctx pre-cancel で即終了。
func TestRunner_Run_SessionPersisted(t *testing.T) {
	mgr := newTestConfigManager(t)
	require.NoError(t, mgr.SetProvider("claude"))
	{
		_, err := mgr.SetAPIKey("claude", "sk-ant-test-key")
		require.NoError(t, err)
	}
	repo := newTestRepo(t)

	r, err := NewRunner(
		WithResolver(stubOKResolver{}),
		WithRepository(repo),
		WithConfigManager(mgr),
		WithInput(bytes.NewReader(nil)),
		WithOutput(io.Discard),
	)
	require.NoError(t, err)

	// setupModel を直接呼ぶことで、Bubble Tea 起動なしにセッション保存を確認
	m, err := r.setupModel(context.Background(), cli.RunOpts{IsNew: true})
	require.NoError(t, err)
	loaded, err := repo.LoadSession(m.sessionID)
	require.NoError(t, err)
	require.NotNil(t, loaded)
}
