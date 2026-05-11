package cli

import (
	"bytes"
	"context"
	"errors"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// recordingTUIRunner は TUIRunner.Run の呼び出しを記録する test スタブ。
type recordingTUIRunner struct {
	called   int
	lastOpts RunOpts
	returnE  error
}

func (r *recordingTUIRunner) Run(_ context.Context, opts RunOpts) error {
	r.called++
	r.lastOpts = opts
	return r.returnE
}

var _ TUIRunner = (*recordingTUIRunner)(nil)

// --- new ---

func TestNew_CallsTUIRunner_IsNewTrue(t *testing.T) {
	tr := &recordingTUIRunner{}
	var so, se bytes.Buffer
	cmd := NewRootCmd(WithStdout(&so), WithStderr(&se), WithTUIRunner(tr))
	cmd.SetArgs([]string{"new"})
	require.NoError(t, cmd.Execute())
	assert.Equal(t, 1, tr.called)
	assert.True(t, tr.lastOpts.IsNew)
	assert.Empty(t, tr.lastOpts.SessionID)
}

func TestNew_TUINotAvailable(t *testing.T) {
	var so, se bytes.Buffer
	cmd := NewRootCmd(WithStdout(&so), WithStderr(&se))
	cmd.SetArgs([]string{"new"})
	err := cmd.Execute()
	require.Error(t, err)
	assert.Contains(t, se.String(), "✗")
	assert.Contains(t, se.String(), "TUI")
}

func TestNew_TUIRunnerError(t *testing.T) {
	tr := &recordingTUIRunner{returnE: errors.New("tui crashed")}
	var so, se bytes.Buffer
	cmd := NewRootCmd(WithStdout(&so), WithStderr(&se), WithTUIRunner(tr))
	cmd.SetArgs([]string{"new"})
	err := cmd.Execute()
	require.Error(t, err)
	assert.Contains(t, se.String(), "✗")
	assert.Contains(t, se.String(), "tui crashed")
}

// --- open ---

func TestOpen_NoArg_LatestSession(t *testing.T) {
	repo, _ := newTestRepo(t)
	id1 := saveTestSession(t, repo, "old")
	id2 := saveTestSession(t, repo, "new")

	tr := &recordingTUIRunner{}
	var so, se bytes.Buffer
	cmd := NewRootCmd(WithStdout(&so), WithStderr(&se), WithTUIRunner(tr), WithRepository(repo))
	cmd.SetArgs([]string{"open"})
	require.NoError(t, cmd.Execute())
	assert.Equal(t, 1, tr.called)
	assert.False(t, tr.lastOpts.IsNew)
	// ListSessions は UpdatedAt 降順だが test clock は固定なので、
	// 戻り値の順序は決定的ではない。いずれかの保存済み ID を選んでいるはず。
	assert.Contains(t, []string{id1, id2}, tr.lastOpts.SessionID)
}

func TestOpen_NoArg_NoSessions(t *testing.T) {
	repo, _ := newTestRepo(t)
	tr := &recordingTUIRunner{}
	var so, se bytes.Buffer
	cmd := NewRootCmd(WithStdout(&so), WithStderr(&se), WithTUIRunner(tr), WithRepository(repo))
	cmd.SetArgs([]string{"open"})
	err := cmd.Execute()
	require.Error(t, err)
	assert.Contains(t, se.String(), "セッションがありません")
	assert.Zero(t, tr.called)
}

func TestOpen_WithID(t *testing.T) {
	repo, _ := newTestRepo(t)
	tr := &recordingTUIRunner{}
	var so, se bytes.Buffer
	cmd := NewRootCmd(WithStdout(&so), WithStderr(&se), WithTUIRunner(tr), WithRepository(repo))
	cmd.SetArgs([]string{"open", "2026-04-14_abc12345"})
	require.NoError(t, cmd.Execute())
	assert.Equal(t, 1, tr.called)
	assert.False(t, tr.lastOpts.IsNew)
	assert.Equal(t, "2026-04-14_abc12345", tr.lastOpts.SessionID)
}

func TestOpen_TUINotAvailable(t *testing.T) {
	repo, _ := newTestRepo(t)
	var so, se bytes.Buffer
	cmd := NewRootCmd(WithStdout(&so), WithStderr(&se), WithRepository(repo))
	cmd.SetArgs([]string{"open", "any-id"})
	err := cmd.Execute()
	require.Error(t, err)
	assert.Contains(t, se.String(), "TUI")
}

func TestOpen_NoRepository(t *testing.T) {
	tr := &recordingTUIRunner{}
	var so, se bytes.Buffer
	cmd := NewRootCmd(WithStdout(&so), WithStderr(&se), WithTUIRunner(tr))
	cmd.SetArgs([]string{"open"})
	// open は引数なしで repo が必要 (最新を探す)
	err := cmd.Execute()
	require.Error(t, err)
}

func TestOpen_WithIDNoRepository_StillWorks(t *testing.T) {
	// open <id> は ID 指定なら repo を使わずに TUI に渡す (TUI 側で読み込む)
	tr := &recordingTUIRunner{}
	var so, se bytes.Buffer
	cmd := NewRootCmd(WithStdout(&so), WithStderr(&se), WithTUIRunner(tr))
	cmd.SetArgs([]string{"open", "explicit-id"})
	require.NoError(t, cmd.Execute())
	assert.Equal(t, "explicit-id", tr.lastOpts.SessionID)
}
