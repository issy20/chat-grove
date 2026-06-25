package persistence_test

import (
	"testing"
	"time"

	"github.com/issy20/chat-grove/internal/domain"
	"github.com/issy20/chat-grove/internal/persistence"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// TestIntegration_FullCRUDRoundTrip は本パッケージの主要シナリオを通しで検証する。
//   1. NewFileRepository で初期化
//   2. NewSessionID で ID 払い出し
//   3. Session を構築・SaveSession
//   4. LoadSession で復元、内容を比較
//   5. ノード追加・要約付与・再 SaveSession
//   6. ListSessions に1件分が含まれる
//   7. DeleteSession 後に ListSessions が空になる
func TestIntegration_FullCRUDRoundTrip(t *testing.T) {
	r, _ := newTestRepo(t)

	id, err := r.NewSessionID()
	require.NoError(t, err)

	original := newSessionWithSeqIDs(t, "学習")
	require.NoError(t, original.Root().AppendMessage(domain.RoleUser, "教えて"))
	require.NoError(t, original.Root().AppendMessage(domain.RoleAssistant, "了解"))
	c1, err := original.Dive("子A")
	require.NoError(t, err)
	require.NotNil(t, c1)

	require.NoError(t, r.SaveSession(id, original))

	// LoadSession で復元
	loaded, err := r.LoadSession(id)
	require.NoError(t, err)
	assert.Equal(t, "学習", loaded.Title())
	assert.Len(t, loaded.Root().Messages(), 2)

	// 続きの操作 → 再保存
	loaded.GoToRoot()
	c2, err := loaded.Dive("子B")
	require.NoError(t, err)
	assert.Equal(t, domain.NodeID(3), c2.ID(), "ID should be max+1=3")
	c2.SetSummary("子Bの要約")
	require.NoError(t, r.SaveSession(id, loaded))

	// ListSessions
	list, err := r.ListSessions()
	require.NoError(t, err)
	require.Len(t, list, 1)
	assert.Equal(t, id, list[0].ID)
	assert.Equal(t, 3, list[0].NodeCount, "1 root + 2 children = 3")

	// 再 Load して子Bの要約が永続化されたことを確認
	reloaded, err := r.LoadSession(id)
	require.NoError(t, err)
	cb, err := reloaded.FindByID(c2.ID())
	require.NoError(t, err)
	assert.Equal(t, "子Bの要約", cb.Summary())

	// 削除 → 一覧が空
	require.NoError(t, r.DeleteSession(id))
	list, err = r.ListSessions()
	require.NoError(t, err)
	assert.Empty(t, list)
}

// TestIntegration_LargeTreePerformance は 100 ノード規模の Save/Load が 1 秒以内に
// 終わることを軽く確認する。-short モードでは skip。
func TestIntegration_LargeTreePerformance(t *testing.T) {
	if testing.Short() {
		t.Skip("skip large-tree performance check in -short mode")
	}
	r, _ := newTestRepo(t)
	s := newSessionWithSeqIDs(t, "big")
	for i := 0; i < 100; i++ {
		_, err := s.Dive("n")
		require.NoError(t, err)
		s.GoToRoot()
	}

	start := time.Now()
	require.NoError(t, r.SaveSession("big", s))
	saveElapsed := time.Since(start)

	start = time.Now()
	loaded, err := r.LoadSession("big")
	loadElapsed := time.Since(start)
	require.NoError(t, err)

	assert.Less(t, saveElapsed, time.Second, "100-node save should be sub-second")
	assert.Less(t, loadElapsed, time.Second, "100-node load should be sub-second")
	assert.Len(t, loaded.Root().ChildrenIDs(), 100)
}

// TestIntegration_CleanupRealisticScenario は 5 セッション中、古いものと
// MaxSessions 超過分が同時に削除される現実的シナリオを検証。
func TestIntegration_CleanupRealisticScenario(t *testing.T) {
	r, _, _ := newCleanupRepo(t)

	for _, id := range []string{"old1", "old2", "mid1", "mid2", "new1"} {
		require.NoError(t, r.SaveSession(id, newSessionWithSeqIDs(t, id)))
	}

	deleted, err := r.Cleanup(persistence.CleanupPolicy{MaxSessions: 2})
	require.NoError(t, err)
	require.Len(t, deleted, 3)

	list, err := r.ListSessions()
	require.NoError(t, err)
	require.Len(t, list, 2)
	// updatedAt 降順なので新しい 2 件が残る
	remaining := []string{list[0].ID, list[1].ID}
	assert.Contains(t, remaining, "new1")
	assert.Contains(t, remaining, "mid2")
}
