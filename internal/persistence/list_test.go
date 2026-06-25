package persistence_test

import (
	"sort"
	"testing"
	"time"

	"github.com/issy20/chat-grove/internal/domain"
	"github.com/issy20/chat-grove/internal/persistence"
	"github.com/issy20/chat-grove/internal/persistence/fs"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestListSessions_Empty(t *testing.T) {
	r, _ := newTestRepo(t)

	got, err := r.ListSessions()
	require.NoError(t, err)
	assert.NotNil(t, got)
	assert.Empty(t, got)
}

func TestListSessions_NoSessionsDir(t *testing.T) {
	memfs := fs.NewMem()
	r, err := persistence.NewFileRepository(
		persistence.WithBaseDir("/test"),
		persistence.WithFS(memfs),
		persistence.WithClock(func() time.Time { return saveTime }),
	)
	require.NoError(t, err)

	// sessions ディレクトリ削除（コンストラクタが作るが、テストで意図的に消す）
	require.NoError(t, memfs.RemoveAll("/test/sessions"))

	got, err := r.ListSessions()
	require.NoError(t, err)
	assert.Empty(t, got, "missing sessions dir should yield empty list, no error")
}

func TestListSessions_SortedByUpdatedAtDesc(t *testing.T) {
	memfs := fs.NewMem()
	// 各 clock() 呼び出しで 1 時間ずつ進める。SaveSession は内部で 2 回 clock を呼ぶ
	// (createdAt 用 + updatedAt 用) ため、N 回目のセーブの updatedAt は saveTime+(2N-1)h 付近。
	calls := 0
	clock := func() time.Time {
		t := saveTime.Add(time.Duration(calls) * time.Hour)
		calls++
		return t
	}
	r, err := persistence.NewFileRepository(
		persistence.WithBaseDir("/test"),
		persistence.WithFS(memfs),
		persistence.WithClock(clock),
	)
	require.NoError(t, err)

	for _, id := range []string{"s1", "s2", "s3"} {
		s := newSessionWithSeqIDs(t, id)
		require.NoError(t, r.SaveSession(id, s))
	}

	got, err := r.ListSessions()
	require.NoError(t, err)
	require.Len(t, got, 3)

	// 保存順 s1, s2, s3 → updatedAt 降順は s3, s2, s1
	assert.Equal(t, "s3", got[0].ID)
	assert.Equal(t, "s2", got[1].ID)
	assert.Equal(t, "s1", got[2].ID)

	assert.True(t, sort.SliceIsSorted(got, func(i, j int) bool {
		return got[i].UpdatedAt.After(got[j].UpdatedAt)
	}))
}

func TestListSessions_SkipsCorruptedSessionJSON(t *testing.T) {
	r, memfs := newTestRepo(t)

	s1 := newSessionWithSeqIDs(t, "ok1")
	require.NoError(t, r.SaveSession("ok1", s1))
	s2 := newSessionWithSeqIDs(t, "ok2")
	require.NoError(t, r.SaveSession("ok2", s2))

	// 3つ目を壊す
	require.NoError(t, memfs.MkdirAll("/test/sessions/broken", 0o700))
	require.NoError(t, memfs.WriteFile("/test/sessions/broken/session.json",
		[]byte("not json"), 0o600))

	got, err := r.ListSessions()
	require.NoError(t, err, "broken session should not abort listing")
	require.Len(t, got, 2)

	ids := []string{got[0].ID, got[1].ID}
	assert.Contains(t, ids, "ok1")
	assert.Contains(t, ids, "ok2")
	assert.NotContains(t, ids, "broken")
}

func TestListSessions_SkipsFilesInSessionsDir(t *testing.T) {
	r, memfs := newTestRepo(t)
	s := newSessionWithSeqIDs(t, "x")
	require.NoError(t, r.SaveSession("real", s))

	// sessions/ 直下にファイルを置く（ゴミファイル想定）
	require.NoError(t, memfs.WriteFile("/test/sessions/.DS_Store",
		[]byte("junk"), 0o600))

	got, err := r.ListSessions()
	require.NoError(t, err)
	require.Len(t, got, 1, "files in sessions/ dir should be ignored")
	assert.Equal(t, "real", got[0].ID)
}

func TestListSessions_NodeCount(t *testing.T) {
	r, _ := newTestRepo(t)

	s := newSessionWithSeqIDs(t, "x")
	for i := 0; i < 4; i++ {
		_, err := s.Dive("n")
		require.NoError(t, err)
		s.GoToRoot()
	}
	require.NoError(t, r.SaveSession("nc", s))

	got, err := r.ListSessions()
	require.NoError(t, err)
	require.Len(t, got, 1)
	assert.Equal(t, 5, got[0].NodeCount, "1 root + 4 children = 5 nodes")
}

func TestListSessions_SummaryFieldsPopulated(t *testing.T) {
	r, _ := newTestRepo(t)
	s := newSessionWithSeqIDs(t, "Title!")
	require.NoError(t, r.SaveSession("sum", s))

	got, err := r.ListSessions()
	require.NoError(t, err)
	require.Len(t, got, 1)

	summary := got[0]
	assert.Equal(t, "sum", summary.ID)
	assert.Equal(t, "Title!", summary.Title)
	assert.Equal(t, saveTime, summary.CreatedAt)
	assert.Equal(t, saveTime, summary.UpdatedAt)
	assert.Equal(t, 1, summary.NodeCount)
}

// suppress unused import warnings
var (
	_ domain.NodeID
	_ = persistence.SessionSummary{}
)
