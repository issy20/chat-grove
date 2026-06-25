package domain_test

import (
	"errors"
	"testing"
	"time"

	"github.com/issy20/chat-grove/internal/domain"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

var snapTime = time.Date(2026, 5, 5, 0, 0, 0, 0, time.UTC)

// rootOnlySnap はルート1ノードのみの正常な snapshot を返す。
func rootOnlySnap() domain.SessionSnapshot {
	return domain.SessionSnapshot{
		Title:     "root",
		RootID:    1,
		CurrentID: 1,
		Nodes: []domain.NodeSnapshot{
			{ID: 1, Title: "root", ParentID: 0, CreatedAt: snapTime},
		},
	}
}

// threeNodeSnap はルート + 子2件の整合した snapshot を返す。
//
//	1 (root)
//	├─ 2 (a)
//	└─ 3 (b)
func threeNodeSnap() domain.SessionSnapshot {
	return domain.SessionSnapshot{
		Title:     "demo",
		RootID:    1,
		CurrentID: 2,
		Nodes: []domain.NodeSnapshot{
			{ID: 1, Title: "root", ParentID: 0, ChildrenIDs: []domain.NodeID{2, 3}, CreatedAt: snapTime},
			{ID: 2, Title: "a", ParentID: 1, CreatedAt: snapTime},
			{ID: 3, Title: "b", ParentID: 1, CreatedAt: snapTime},
		},
	}
}

func TestRestore_RootOnly(t *testing.T) {
	s, err := domain.Restore(rootOnlySnap())
	require.NoError(t, err)

	assert.Equal(t, "root", s.Title())
	assert.Equal(t, domain.NodeID(1), s.Root().ID())
	assert.Equal(t, "root", s.Root().Title())
	assert.True(t, s.Root().IsRoot())
	assert.Same(t, s.Root(), s.CurrentNode())
	assert.Equal(t, snapTime, s.Root().CreatedAt())
}

func TestRestore_ThreeNodes(t *testing.T) {
	s, err := domain.Restore(threeNodeSnap())
	require.NoError(t, err)

	a, err := s.FindByID(2)
	require.NoError(t, err)
	b, err := s.FindByID(3)
	require.NoError(t, err)

	assert.Equal(t, "a", a.Title())
	assert.Equal(t, "b", b.Title())
	assert.Same(t, a, s.CurrentNode())
	assert.Equal(t, []domain.NodeID{2, 3}, s.Root().ChildrenIDs())
}

func TestRestore_PreservesNodeAttributes(t *testing.T) {
	snap := domain.SessionSnapshot{
		Title:     "rich",
		RootID:    1,
		CurrentID: 1,
		Nodes: []domain.NodeSnapshot{
			{
				ID:        1,
				Title:     "root",
				Summary:   "要約",
				Memo:      "メモ",
				Messages:  []domain.Message{{Role: domain.RoleUser, Content: "hi"}, {Role: domain.RoleAssistant, Content: "hello"}},
				ParentID:  0,
				CreatedAt: snapTime,
			},
		},
	}
	s, err := domain.Restore(snap)
	require.NoError(t, err)

	assert.Equal(t, "要約", s.Root().Summary())
	assert.Equal(t, "メモ", s.Root().Memo())
	got := s.Root().Messages()
	require.Len(t, got, 2)
	assert.Equal(t, "hi", got[0].Content)
	assert.Equal(t, "hello", got[1].Content)
}

func TestRestore_TitleEmpty(t *testing.T) {
	snap := rootOnlySnap()
	snap.Title = ""

	_, err := domain.Restore(snap)
	require.Error(t, err)
	assert.True(t, errors.Is(err, domain.ErrInvalidTitle))
}

func TestRestore_RootIDNotInNodes(t *testing.T) {
	snap := rootOnlySnap()
	snap.RootID = 99

	_, err := domain.Restore(snap)
	require.Error(t, err)
	assert.True(t, errors.Is(err, domain.ErrInconsistentSnapshot))
}

func TestRestore_RootNodeParentNotZero(t *testing.T) {
	snap := rootOnlySnap()
	snap.Nodes[0].ParentID = 7 // root must have parentID=0

	_, err := domain.Restore(snap)
	require.Error(t, err)
	assert.True(t, errors.Is(err, domain.ErrInconsistentSnapshot))
}

func TestRestore_CurrentIDNotInNodes(t *testing.T) {
	snap := rootOnlySnap()
	snap.CurrentID = 99

	_, err := domain.Restore(snap)
	require.Error(t, err)
	assert.True(t, errors.Is(err, domain.ErrInconsistentSnapshot))
}

func TestRestore_ChildIDNotFound(t *testing.T) {
	snap := threeNodeSnap()
	snap.Nodes[0].ChildrenIDs = []domain.NodeID{2, 99} // 99 doesn't exist

	_, err := domain.Restore(snap)
	require.Error(t, err)
	assert.True(t, errors.Is(err, domain.ErrInconsistentSnapshot))
}

func TestRestore_ParentIDNotFound(t *testing.T) {
	snap := threeNodeSnap()
	snap.Nodes[1].ParentID = 99 // node 2's parent doesn't exist

	_, err := domain.Restore(snap)
	require.Error(t, err)
	assert.True(t, errors.Is(err, domain.ErrInconsistentSnapshot))
}

func TestRestore_ParentChildrenMismatch(t *testing.T) {
	// node 2 says parent=1, but node 1's childrenIDs doesn't list 2
	snap := domain.SessionSnapshot{
		Title:     "x",
		RootID:    1,
		CurrentID: 1,
		Nodes: []domain.NodeSnapshot{
			{ID: 1, Title: "root", ParentID: 0, ChildrenIDs: []domain.NodeID{3}, CreatedAt: snapTime},
			{ID: 2, Title: "orphan", ParentID: 1, CreatedAt: snapTime},
			{ID: 3, Title: "ok", ParentID: 1, CreatedAt: snapTime},
		},
	}

	_, err := domain.Restore(snap)
	require.Error(t, err)
	assert.True(t, errors.Is(err, domain.ErrInconsistentSnapshot))
}

func TestRestore_GrandchildIDNotFound(t *testing.T) {
	// 第2ループ (parent→child) で子が存在しないケースを検証
	snap := domain.SessionSnapshot{
		Title:     "x",
		RootID:    1,
		CurrentID: 1,
		Nodes: []domain.NodeSnapshot{
			{ID: 1, Title: "root", ParentID: 0, ChildrenIDs: []domain.NodeID{2}, CreatedAt: snapTime},
			{ID: 2, Title: "a", ParentID: 1, ChildrenIDs: []domain.NodeID{99}, CreatedAt: snapTime},
		},
	}
	_, err := domain.Restore(snap)
	require.Error(t, err)
	assert.True(t, errors.Is(err, domain.ErrInconsistentSnapshot))
}

func TestRestore_ChildClaimedByMultipleParents(t *testing.T) {
	// 2 と 4 が両方 3 を子として claim、3 自身は 4 が親と主張するケース
	// → 第1ループは通過、第2ループの「child.parentID != n.id」分岐がエラー
	snap := domain.SessionSnapshot{
		Title:     "x",
		RootID:    1,
		CurrentID: 1,
		Nodes: []domain.NodeSnapshot{
			{ID: 1, Title: "root", ParentID: 0, ChildrenIDs: []domain.NodeID{2, 4}, CreatedAt: snapTime},
			{ID: 2, Title: "a", ParentID: 1, ChildrenIDs: []domain.NodeID{3}, CreatedAt: snapTime},
			{ID: 3, Title: "b", ParentID: 4, CreatedAt: snapTime},
			{ID: 4, Title: "c", ParentID: 1, ChildrenIDs: []domain.NodeID{3}, CreatedAt: snapTime},
		},
	}
	_, err := domain.Restore(snap)
	require.Error(t, err)
	assert.True(t, errors.Is(err, domain.ErrInconsistentSnapshot))
}

func TestRestore_DuplicateNodeID(t *testing.T) {
	snap := domain.SessionSnapshot{
		Title:     "x",
		RootID:    1,
		CurrentID: 1,
		Nodes: []domain.NodeSnapshot{
			{ID: 1, Title: "root", ParentID: 0, CreatedAt: snapTime},
			{ID: 1, Title: "dup", ParentID: 0, CreatedAt: snapTime},
		},
	}

	_, err := domain.Restore(snap)
	require.Error(t, err)
	assert.True(t, errors.Is(err, domain.ErrInconsistentSnapshot))
}

func TestRestore_IDGenStartsFromMaxPlusOne(t *testing.T) {
	s, err := domain.Restore(threeNodeSnap()) // max ID = 3
	require.NoError(t, err)

	s.GoToRoot()
	n, err := s.Dive("new")
	require.NoError(t, err)
	assert.Equal(t, domain.NodeID(4), n.ID(), "new node ID should be max+1=4")

	n2, err := s.Dive("newer")
	require.NoError(t, err)
	assert.Equal(t, domain.NodeID(5), n2.ID())
}

func TestRestore_WithIDGeneratorOptionOverridesDefault(t *testing.T) {
	custom := domain.WithIDGenerator(func() domain.NodeID { return 42 })
	s, err := domain.Restore(rootOnlySnap(), custom)
	require.NoError(t, err)

	n, err := s.Dive("custom")
	require.NoError(t, err)
	assert.Equal(t, domain.NodeID(42), n.ID())
}

func TestRestore_NilEmptySlicesNormalized(t *testing.T) {
	// Messages / ChildrenIDs が nil でも getter は空スライスを返すべき
	snap := domain.SessionSnapshot{
		Title:     "x",
		RootID:    1,
		CurrentID: 1,
		Nodes: []domain.NodeSnapshot{
			{ID: 1, Title: "root", ParentID: 0, CreatedAt: snapTime, Messages: nil, ChildrenIDs: nil},
		},
	}
	s, err := domain.Restore(snap)
	require.NoError(t, err)

	assert.NotNil(t, s.Root().Messages())
	assert.Empty(t, s.Root().Messages())
	assert.NotNil(t, s.Root().ChildrenIDs())
	assert.Empty(t, s.Root().ChildrenIDs())
}
