package tui

import (
	"testing"
	"time"

	"github.com/issy20/chat-grove/internal/domain"
	"github.com/issy20/chat-grove/internal/provider"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// newDeterministicSession は連番 ID + 固定 clock で Session を作るテストヘルパ。
func newDeterministicSession(t *testing.T, rootTitle string) *domain.Session {
	t.Helper()
	var counter domain.NodeID
	s, err := domain.NewSession(
		rootTitle,
		domain.WithClock(func() time.Time { return time.Date(2026, 1, 1, 0, 0, 0, 0, time.UTC) }),
		domain.WithIDGenerator(func() domain.NodeID {
			counter++
			return counter
		}),
	)
	require.NoError(t, err)
	return s
}

func TestFlattenTree_SingleRootOnly(t *testing.T) {
	s := newDeterministicSession(t, "ML")
	rows := flattenTree(s, s.Root().ID(), s.Root().ID())
	require.Len(t, rows, 1)
	assert.Equal(t, s.Root().ID(), rows[0].ID)
	assert.Equal(t, 0, rows[0].Depth)
	assert.Equal(t, "ML", rows[0].Title)
	assert.True(t, rows[0].IsCurrent)
	assert.True(t, rows[0].IsCursor)
}

func TestFlattenTree_RootPlusTwoChildren(t *testing.T) {
	s := newDeterministicSession(t, "Root")
	_, err := s.Dive("Child1")
	require.NoError(t, err)
	require.NoError(t, s.Up())
	_, err = s.Dive("Child2")
	require.NoError(t, err)
	require.NoError(t, s.Up())

	rows := flattenTree(s, s.Root().ID(), s.Root().ID())
	require.Len(t, rows, 3)
	assert.Equal(t, []int{0, 1, 1}, []int{rows[0].Depth, rows[1].Depth, rows[2].Depth})
	assert.Equal(t, []string{"Root", "Child1", "Child2"}, []string{rows[0].Title, rows[1].Title, rows[2].Title})
}

func TestFlattenTree_ThreeDepthDFS(t *testing.T) {
	s := newDeterministicSession(t, "Root")
	_, _ = s.Dive("A")
	_, _ = s.Dive("A-1") // depth 2
	_ = s.Up()
	_ = s.Up()
	_, _ = s.Dive("B")

	rows := flattenTree(s, s.CurrentNode().ID(), s.Root().ID())
	require.Len(t, rows, 4)
	assert.Equal(t, []int{0, 1, 2, 1}, []int{rows[0].Depth, rows[1].Depth, rows[2].Depth, rows[3].Depth})
	assert.Equal(t, []string{"Root", "A", "A-1", "B"}, []string{rows[0].Title, rows[1].Title, rows[2].Title, rows[3].Title})
}

func TestFlattenTree_SiblingsKeepInsertionOrder(t *testing.T) {
	s := newDeterministicSession(t, "Root")
	titles := []string{"c1", "c2", "c3", "c4"}
	for _, name := range titles {
		_, err := s.Dive(name)
		require.NoError(t, err)
		require.NoError(t, s.Up())
	}
	rows := flattenTree(s, s.Root().ID(), s.Root().ID())
	require.Len(t, rows, 5)
	for i, want := range titles {
		assert.Equal(t, want, rows[i+1].Title)
		assert.Equal(t, 1, rows[i+1].Depth)
	}
}

func TestFlattenTree_CursorOnIntermediateNode(t *testing.T) {
	s := newDeterministicSession(t, "Root")
	_, _ = s.Dive("A")
	aID := s.CurrentNode().ID()
	require.NoError(t, s.Up())
	_, _ = s.Dive("B")

	rows := flattenTree(s, s.CurrentNode().ID(), aID)
	for _, r := range rows {
		if r.ID == aID {
			assert.True(t, r.IsCursor, "A should be cursor")
		} else {
			assert.False(t, r.IsCursor)
		}
	}
}

func TestFlattenTree_CurrentEqualsCursor(t *testing.T) {
	s := newDeterministicSession(t, "Root")
	_, _ = s.Dive("A")
	aID := s.CurrentNode().ID()

	rows := flattenTree(s, aID, aID)
	for _, r := range rows {
		if r.ID == aID {
			assert.True(t, r.IsCurrent)
			assert.True(t, r.IsCursor)
		} else {
			assert.False(t, r.IsCurrent)
			assert.False(t, r.IsCursor)
		}
	}
}

func TestToProviderTree_StructureMatchesFlatten(t *testing.T) {
	s := newDeterministicSession(t, "Root")
	_, _ = s.Dive("A")
	s.CurrentNode().SetSummary("A summary")
	_, _ = s.Dive("A-1")
	_ = s.Up()
	_ = s.Up()
	_, _ = s.Dive("B")

	tv := toProviderTree(s)
	assert.Equal(t, "Root", tv.Root.Title)
	require.Len(t, tv.Root.Children, 2)
	assert.Equal(t, "A", tv.Root.Children[0].Title)
	assert.Equal(t, "A summary", tv.Root.Children[0].Summary)
	require.Len(t, tv.Root.Children[0].Children, 1)
	assert.Equal(t, "A-1", tv.Root.Children[0].Children[0].Title)
	assert.Equal(t, "B", tv.Root.Children[1].Title)

	// flatten で得た ID 集合と toProviderTree から走査した ID 集合が一致
	want := map[int]bool{}
	for _, r := range flattenTree(s, s.Root().ID(), s.Root().ID()) {
		want[int(r.ID)] = true
	}
	got := map[int]bool{}
	var collect func(n provider.TreeNode)
	collect = func(n provider.TreeNode) {
		got[n.ID] = true
		for _, c := range n.Children {
			collect(c)
		}
	}
	collect(tv.Root)
	assert.Equal(t, want, got)
}
