package persistence_test

import (
	"errors"
	"testing"
	"time"

	"github.com/issy20/chat-grove/internal/persistence"
	"github.com/issy20/chat-grove/internal/persistence/fs"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// newCleanupRepo は固定 baseDir + memfs + 進行する clock を持つ Repository を返す。
// 各 clock 呼び出しは 1 時間ずつ進む。SaveSession は 2 回 clock を呼ぶため、
// N 回目セーブの updatedAt は saveTime + (2N-1)h になる。
func newCleanupRepo(t *testing.T) (persistence.Repository, *fs.MemFS, *time.Time) {
	t.Helper()
	memfs := fs.NewMem()
	current := saveTime
	clock := func() time.Time {
		out := current
		current = current.Add(time.Hour)
		return out
	}
	r, err := persistence.NewFileRepository(
		persistence.WithBaseDir("/test"),
		persistence.WithFS(memfs),
		persistence.WithClock(clock),
	)
	require.NoError(t, err)
	return r, memfs, &current
}

func TestCleanup_NoPolicyIsNoOp(t *testing.T) {
	r, memfs, _ := newCleanupRepo(t)
	for _, id := range []string{"a", "b", "c"} {
		require.NoError(t, r.SaveSession(id, newSessionWithSeqIDs(t, id)))
	}

	deleted, err := r.Cleanup(persistence.CleanupPolicy{})
	require.NoError(t, err)
	assert.Empty(t, deleted)

	// 全部残っている
	for _, id := range []string{"a", "b", "c"} {
		_, err := memfs.Stat("/test/sessions/" + id)
		require.NoError(t, err)
	}
}

func TestCleanup_MaxSessionsKeepsNewest(t *testing.T) {
	r, memfs, _ := newCleanupRepo(t)
	for _, id := range []string{"s1", "s2", "s3", "s4", "s5"} {
		require.NoError(t, r.SaveSession(id, newSessionWithSeqIDs(t, id)))
	}

	deleted, err := r.Cleanup(persistence.CleanupPolicy{MaxSessions: 2})
	require.NoError(t, err)
	require.Len(t, deleted, 3, "should delete 3 oldest sessions")
	assert.ElementsMatch(t, []string{"s1", "s2", "s3"}, deleted)

	// 新しい 2 件が残っている
	for _, id := range []string{"s4", "s5"} {
		_, err := memfs.Stat("/test/sessions/" + id)
		require.NoError(t, err, "%s should remain", id)
	}
	for _, id := range []string{"s1", "s2", "s3"} {
		_, err := memfs.Stat("/test/sessions/" + id)
		require.Error(t, err, "%s should be deleted", id)
	}
}

func TestCleanup_MaxAgeDeletesOld(t *testing.T) {
	memfs := fs.NewMem()
	now := saveTime.Add(100 * time.Hour) // 「現在」を後にずらす
	clockCalls := 0
	clock := func() time.Time {
		clockCalls++
		// 最初の 6 回は SaveSession 用 (3 sessions × 2)、その後は now を返す
		if clockCalls <= 6 {
			return saveTime.Add(time.Duration(clockCalls-1) * time.Hour)
		}
		return now
	}
	r, err := persistence.NewFileRepository(
		persistence.WithBaseDir("/test"),
		persistence.WithFS(memfs),
		persistence.WithClock(clock),
	)
	require.NoError(t, err)

	// s1: updatedAt=saveTime+1h, s2: +3h, s3: +5h
	for _, id := range []string{"s1", "s2", "s3"} {
		require.NoError(t, r.SaveSession(id, newSessionWithSeqIDs(t, id)))
	}

	// 「現在」は saveTime+100h。MaxAge=98h で s1 (updatedAt=saveTime+1h) のみ削除対象
	deleted, err := r.Cleanup(persistence.CleanupPolicy{MaxAge: 98 * time.Hour})
	require.NoError(t, err)
	assert.Equal(t, []string{"s1"}, deleted)

	_, err = memfs.Stat("/test/sessions/s1")
	require.Error(t, err)
	for _, id := range []string{"s2", "s3"} {
		_, err := memfs.Stat("/test/sessions/" + id)
		require.NoError(t, err)
	}
}

func TestCleanup_MaxAgeAndMaxSessionsCombined(t *testing.T) {
	memfs := fs.NewMem()
	now := saveTime.Add(100 * time.Hour)
	clockCalls := 0
	clock := func() time.Time {
		clockCalls++
		if clockCalls <= 8 {
			return saveTime.Add(time.Duration(clockCalls-1) * time.Hour)
		}
		return now
	}
	r, err := persistence.NewFileRepository(
		persistence.WithBaseDir("/test"),
		persistence.WithFS(memfs),
		persistence.WithClock(clock),
	)
	require.NoError(t, err)

	// 4 sessions saved at +1h, +3h, +5h, +7h
	for _, id := range []string{"a", "b", "c", "d"} {
		require.NoError(t, r.SaveSession(id, newSessionWithSeqIDs(t, id)))
	}

	// MaxAge=96h → 残るのは updatedAt > saveTime+4h、つまり c (5h), d (7h)
	// その後 MaxSessions=1 → 最新の d のみ
	deleted, err := r.Cleanup(persistence.CleanupPolicy{
		MaxAge:      96 * time.Hour,
		MaxSessions: 1,
	})
	require.NoError(t, err)
	assert.ElementsMatch(t, []string{"a", "b", "c"}, deleted)

	_, err = memfs.Stat("/test/sessions/d")
	require.NoError(t, err)
	for _, id := range []string{"a", "b", "c"} {
		_, err := memfs.Stat("/test/sessions/" + id)
		require.Error(t, err)
	}
}

func TestCleanup_NoCandidates(t *testing.T) {
	r, _, _ := newCleanupRepo(t)
	require.NoError(t, r.SaveSession("only", newSessionWithSeqIDs(t, "x")))

	deleted, err := r.Cleanup(persistence.CleanupPolicy{MaxSessions: 10})
	require.NoError(t, err)
	assert.Empty(t, deleted, "no sessions exceed MaxSessions=10")
}

// failingDeleteFS は特定パスの RemoveAll で失敗するスタブ。
type partialFailFS struct {
	*fs.MemFS
	failID string
}

func (f *partialFailFS) RemoveAll(path string) error {
	if path == "/test/sessions/"+f.failID {
		return errors.New("simulated failure")
	}
	return f.MemFS.RemoveAll(path)
}

func TestCleanup_PartialFailureContinuesAndReportsError(t *testing.T) {
	memfs := fs.NewMem()
	failing := &partialFailFS{MemFS: memfs, failID: "s2"}
	current := saveTime
	clock := func() time.Time {
		out := current
		current = current.Add(time.Hour)
		return out
	}
	r, err := persistence.NewFileRepository(
		persistence.WithBaseDir("/test"),
		persistence.WithFS(failing),
		persistence.WithClock(clock),
	)
	require.NoError(t, err)

	for _, id := range []string{"s1", "s2", "s3"} {
		require.NoError(t, r.SaveSession(id, newSessionWithSeqIDs(t, id)))
	}

	deleted, err := r.Cleanup(persistence.CleanupPolicy{MaxSessions: 0, MaxAge: time.Nanosecond})
	require.Error(t, err, "partial failure should be reported")
	// s2 は失敗し残るが、s1 と s3 は成功
	assert.ElementsMatch(t, []string{"s1", "s3"}, deleted)

	// s2 はディスク上に残っている
	_, statErr := memfs.Stat("/test/sessions/s2")
	require.NoError(t, statErr)
}

func TestCleanup_EmptyRepo(t *testing.T) {
	r, _, _ := newCleanupRepo(t)

	deleted, err := r.Cleanup(persistence.CleanupPolicy{MaxSessions: 1, MaxAge: time.Hour})
	require.NoError(t, err)
	assert.Empty(t, deleted)
}
