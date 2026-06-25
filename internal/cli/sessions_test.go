package cli

import (
	"bytes"
	"strings"
	"testing"
	"time"

	"github.com/issy20/chat-grove/internal/domain"
	"github.com/issy20/chat-grove/internal/persistence"
	persistencefs "github.com/issy20/chat-grove/internal/persistence/fs"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// newTestRepo は memfs ベースの persistence.Repository を返す共通ヘルパ。
func newTestRepo(t *testing.T) (persistence.Repository, persistencefs.FS) {
	t.Helper()
	mem := persistencefs.NewMem()
	clk := func() time.Time { return time.Date(2026, 5, 11, 10, 30, 0, 0, time.UTC) }
	repo, err := persistence.NewFileRepository(
		persistence.WithBaseDir("/v"),
		persistence.WithFS(mem),
		persistence.WithClock(clk),
	)
	require.NoError(t, err)
	return repo, mem
}

func saveTestSession(t *testing.T, repo persistence.Repository, title string) string {
	t.Helper()
	id, err := repo.NewSessionID()
	require.NoError(t, err)
	s, err := domain.NewSession(title)
	require.NoError(t, err)
	require.NoError(t, repo.SaveSession(id, s))
	return id
}

func runSessions(t *testing.T, repo persistence.Repository, args ...string) (stdout, stderr string, err error) {
	t.Helper()
	var so, se bytes.Buffer
	cmd := NewRootCmd(WithStdout(&so), WithStderr(&se), WithRepository(repo))
	cmd.SetArgs(append([]string{"sessions"}, args...))
	err = cmd.Execute()
	return so.String(), se.String(), err
}

// --- ls ---

func TestSessionsLs_Empty(t *testing.T) {
	repo, _ := newTestRepo(t)
	stdout, _, err := runSessions(t, repo)
	require.NoError(t, err)
	assert.Contains(t, stdout, "セッションがありません")
}

func TestSessionsLs_TwoEntries(t *testing.T) {
	repo, _ := newTestRepo(t)
	id1 := saveTestSession(t, repo, "機械学習")
	id2 := saveTestSession(t, repo, "ディープラーニング")

	stdout, _, err := runSessions(t, repo)
	require.NoError(t, err)
	assert.Contains(t, stdout, "ID")
	assert.Contains(t, stdout, "Title")
	assert.Contains(t, stdout, "Updated")
	assert.Contains(t, stdout, id1)
	assert.Contains(t, stdout, id2)
	assert.Contains(t, stdout, "機械学習")
	assert.Contains(t, stdout, "ディープラーニング")
}

func TestSessionsLs_NoRepository(t *testing.T) {
	var so, se bytes.Buffer
	cmd := NewRootCmd(WithStdout(&so), WithStderr(&se))
	cmd.SetArgs([]string{"sessions"})
	require.Error(t, cmd.Execute())
}

// --- rm ---

func TestSessionsRm_DeletesExistingSession(t *testing.T) {
	repo, _ := newTestRepo(t)
	id := saveTestSession(t, repo, "削除対象")

	stdout, _, err := runSessions(t, repo, "rm", id)
	require.NoError(t, err)
	assert.Contains(t, stdout, "✓")
	assert.Contains(t, stdout, id)

	// repo からも消える
	list, err := repo.ListSessions()
	require.NoError(t, err)
	assert.Empty(t, list)
}

func TestSessionsRm_NonExistentReturnsError(t *testing.T) {
	repo, _ := newTestRepo(t)
	_, stderr, err := runSessions(t, repo, "rm", "2026-01-01_99999999")
	require.Error(t, err)
	assert.Contains(t, stderr, "✗")
}

func TestSessionsRm_All_DeletesEverything(t *testing.T) {
	repo, _ := newTestRepo(t)
	saveTestSession(t, repo, "a")
	saveTestSession(t, repo, "b")
	saveTestSession(t, repo, "c")

	stdout, _, err := runSessions(t, repo, "rm", "--all")
	require.NoError(t, err)
	assert.Contains(t, stdout, "3")

	list, _ := repo.ListSessions()
	assert.Empty(t, list)
}

func TestSessionsRm_All_EmptyIsOK(t *testing.T) {
	repo, _ := newTestRepo(t)
	stdout, _, err := runSessions(t, repo, "rm", "--all")
	require.NoError(t, err)
	// 0 件削除メッセージは何でもよいが正常終了
	assert.NotEmpty(t, stdout)
}

func TestSessionsRm_NoArgsAndNoFlag(t *testing.T) {
	repo, _ := newTestRepo(t)
	_, stderr, err := runSessions(t, repo, "rm")
	require.Error(t, err)
	assert.True(t, strings.Contains(stderr, "✗") || strings.Contains(err.Error(), "argument") ||
		strings.Contains(err.Error(), "id"))
}

func TestSessionsRm_NoRepository(t *testing.T) {
	var so, se bytes.Buffer
	cmd := NewRootCmd(WithStdout(&so), WithStderr(&se))
	cmd.SetArgs([]string{"sessions", "rm", "any-id"})
	require.Error(t, cmd.Execute())
}
