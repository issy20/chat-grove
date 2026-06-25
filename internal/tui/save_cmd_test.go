package tui

import (
	"errors"
	"testing"

	"github.com/issy20/chat-grove/internal/domain"
	"github.com/issy20/chat-grove/internal/persistence"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// repoStub は persistence.Repository をテスト用にラップしたスタブ。
type repoStub struct {
	saveErr error
	saved   []string // 保存呼び出しの sessionID 履歴
}

func (r *repoStub) NewSessionID() (string, error)                      { return "stub", nil }
func (r *repoStub) LoadSession(string) (*domain.Session, error)        { return nil, nil }
func (r *repoStub) DeleteSession(string) error                         { return nil }
func (r *repoStub) ListSessions() ([]persistence.SessionSummary, error) { return nil, nil }
func (r *repoStub) Cleanup(persistence.CleanupPolicy) ([]string, error) { return nil, nil }
func (r *repoStub) SaveSession(id string, _ *domain.Session) error {
	r.saved = append(r.saved, id)
	return r.saveErr
}

// 静的型チェック
var _ persistence.Repository = (*repoStub)(nil)

func TestSaveCmd_Success(t *testing.T) {
	repo := &repoStub{}
	s := newDeterministicSession(t, "Root")
	cmd := saveCmd(repo, "sess-1", s, 7)
	msg := cmd()
	got, ok := msg.(saveDoneMsg)
	require.True(t, ok, "want saveDoneMsg, got %T", msg)
	assert.Equal(t, uint64(7), got.Token)
	assert.Equal(t, []string{"sess-1"}, repo.saved)
}

func TestSaveCmd_Error(t *testing.T) {
	wantErr := errors.New("disk full")
	repo := &repoStub{saveErr: wantErr}
	s := newDeterministicSession(t, "Root")
	cmd := saveCmd(repo, "sess-1", s, 3)
	msg := cmd()
	got, ok := msg.(saveErrorMsg)
	require.True(t, ok, "want saveErrorMsg, got %T", msg)
	assert.Equal(t, uint64(3), got.Token)
	assert.Same(t, wantErr, got.Err)
}
