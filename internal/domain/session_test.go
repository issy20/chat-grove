package domain

import (
	"errors"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// newTestSession は決定的 Clock/IDGen を持つテスト用 Session を生成する。
// fixedTime / 1 始まりの単調増加 ID。
func newTestSession(t *testing.T, title string) *Session {
	t.Helper()
	var counter NodeID
	idGen := func() NodeID {
		counter++
		return counter
	}
	clock := func() time.Time { return fixedTime }
	s, err := NewSession(title, WithClock(clock), WithIDGenerator(idGen))
	require.NoError(t, err)
	return s
}

func TestNewSession_Success(t *testing.T) {
	s := newTestSession(t, "test")

	assert.Equal(t, "test", s.Title())
	require.NotNil(t, s.Root())
	assert.Equal(t, NodeID(1), s.Root().ID())
	assert.Equal(t, NodeID(0), s.Root().ParentID())
	assert.True(t, s.Root().IsRoot())
	assert.Equal(t, fixedTime, s.Root().CreatedAt())

	// CurrentNode はルートと同一参照
	assert.Same(t, s.Root(), s.CurrentNode())
}

func TestNewSession_InvalidTitle(t *testing.T) {
	cases := []struct {
		name  string
		title string
	}{
		{"empty", ""},
		{"single space", " "},
		{"whitespace only", " \t\n "},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			s, err := NewSession(tc.title)
			require.Error(t, err)
			assert.Nil(t, s)
			assert.True(t, errors.Is(err, ErrInvalidTitle),
				"error should wrap ErrInvalidTitle, got: %v", err)
		})
	}
}

func TestNewSession_DefaultsApplyWhenNoOptions(t *testing.T) {
	s, err := NewSession("default test")
	require.NoError(t, err)

	assert.Equal(t, NodeID(1), s.Root().ID(), "default IDGenerator must start at 1")
	assert.Equal(t, time.UTC, s.Root().CreatedAt().Location(), "default Clock must use UTC")
}

func TestSession_SetTitle_SyncsRootTitle(t *testing.T) {
	s := newTestSession(t, "old")

	require.NoError(t, s.SetTitle("new"))

	assert.Equal(t, "new", s.Title())
	assert.Equal(t, "new", s.Root().Title(), "Root title must be synced with Session title")
}

func TestSession_SetTitle_InvalidLeavesBothUnchanged(t *testing.T) {
	s := newTestSession(t, "stable")

	err := s.SetTitle("")
	require.Error(t, err)
	assert.True(t, errors.Is(err, ErrInvalidTitle))

	assert.Equal(t, "stable", s.Title(), "Session title must remain unchanged on error")
	assert.Equal(t, "stable", s.Root().Title(), "Root title must remain unchanged on error")
}

func TestSession_FindByID_Found(t *testing.T) {
	s := newTestSession(t, "root")

	got, err := s.FindByID(1)
	require.NoError(t, err)
	assert.Same(t, s.Root(), got)
}

func TestSession_FindByID_NotFound(t *testing.T) {
	s := newTestSession(t, "root")

	cases := []NodeID{0, 99, -1}
	for _, id := range cases {
		_, err := s.FindByID(id)
		require.Error(t, err)
		assert.True(t, errors.Is(err, ErrNotFound),
			"FindByID(%d) should return ErrNotFound, got: %v", id, err)
	}
}

func TestSession_FindByTitle_SingleMatch(t *testing.T) {
	s := newTestSession(t, "unique")

	got := s.FindByTitle("unique")
	require.Len(t, got, 1)
	assert.Same(t, s.Root(), got[0])
}

func TestSession_FindByTitle_NoMatch(t *testing.T) {
	s := newTestSession(t, "alpha")

	got := s.FindByTitle("nonexistent")
	assert.Empty(t, got, "FindByTitle should return empty slice (not nil) for no matches")
	assert.NotNil(t, got)
}

func TestSession_Dive_FromRoot(t *testing.T) {
	s := newTestSession(t, "root")

	child, err := s.Dive("子1")
	require.NoError(t, err)
	require.NotNil(t, child)

	assert.Equal(t, "子1", child.Title())
	assert.Equal(t, NodeID(2), child.ID(), "second node should have ID=2")
	assert.Equal(t, s.Root().ID(), child.ParentID())
	assert.Same(t, child, s.CurrentNode(), "Dive must move current to new child")
	assert.Equal(t, []NodeID{2}, s.Root().ChildrenIDs(), "child id should appear in parent's ChildrenIDs")
}

func TestSession_Dive_Nested(t *testing.T) {
	s := newTestSession(t, "root")

	child, err := s.Dive("子")
	require.NoError(t, err)

	grandchild, err := s.Dive("孫")
	require.NoError(t, err)

	assert.Equal(t, child.ID(), grandchild.ParentID())
	assert.Same(t, grandchild, s.CurrentNode())
	assert.Equal(t, []NodeID{grandchild.ID()}, child.ChildrenIDs())
}

func TestSession_Dive_InvalidTitleLeavesStateUnchanged(t *testing.T) {
	s := newTestSession(t, "root")
	beforeCurrent := s.CurrentNode()
	beforeChildren := s.Root().ChildrenIDs()

	cases := []string{"", " ", "\t\n"}
	for _, title := range cases {
		_, err := s.Dive(title)
		require.Error(t, err)
		assert.True(t, errors.Is(err, ErrInvalidTitle))
		assert.Same(t, beforeCurrent, s.CurrentNode(), "current node must not change on error")
		assert.Equal(t, beforeChildren, s.Root().ChildrenIDs(), "children must not change on error")
	}
}

func TestSession_Dive_PreservesOrderUnderSameParent(t *testing.T) {
	s := newTestSession(t, "root")

	root := s.Root()
	for _, title := range []string{"a", "b", "c"} {
		// 各 Dive 後にルートへ戻り、同じ親に対して兄弟を増やす
		_, err := s.Dive(title)
		require.NoError(t, err)
		s.currentID = root.ID()
	}

	got := root.ChildrenIDs()
	require.Len(t, got, 3)
	// IDは追加順 2,3,4
	assert.Equal(t, []NodeID{2, 3, 4}, got)
}

func TestSession_Dive_AssignsUniqueIDs(t *testing.T) {
	s := newTestSession(t, "root")

	seen := map[NodeID]bool{s.Root().ID(): true}
	for i := 0; i < 10; i++ {
		n, err := s.Dive("d")
		require.NoError(t, err)
		assert.False(t, seen[n.ID()], "duplicate ID assigned: %d", n.ID())
		seen[n.ID()] = true
	}
}

func TestSession_Dive_BidirectionalIntegrity(t *testing.T) {
	s := newTestSession(t, "root")

	c1, err := s.Dive("a")
	require.NoError(t, err)
	c2, err := s.Dive("b")
	require.NoError(t, err)

	// c1 の親はルート、c2 の親は c1
	assert.Equal(t, s.Root().ID(), c1.ParentID())
	assert.Equal(t, c1.ID(), c2.ParentID())
	// 親→子: ルートのchildrenにc1、c1のchildrenにc2
	assert.Contains(t, s.Root().ChildrenIDs(), c1.ID())
	assert.Contains(t, c1.ChildrenIDs(), c2.ID())
}

func TestSession_Branch_FromRootForbidden(t *testing.T) {
	s := newTestSession(t, "root")
	beforeChildren := s.Root().ChildrenIDs()

	_, err := s.Branch("sibling")

	require.Error(t, err)
	assert.True(t, errors.Is(err, ErrRootForbidden),
		"Branch on root should return ErrRootForbidden, got: %v", err)
	assert.Equal(t, beforeChildren, s.Root().ChildrenIDs(), "tree must remain unchanged")
	assert.Same(t, s.Root(), s.CurrentNode())
}

func TestSession_Branch_CreatesSibling(t *testing.T) {
	s := newTestSession(t, "root")

	c1, err := s.Dive("子1")
	require.NoError(t, err)

	c2, err := s.Branch("子2")
	require.NoError(t, err)

	assert.Equal(t, "子2", c2.Title())
	assert.Equal(t, c1.ParentID(), c2.ParentID(), "siblings share the same parent")
	assert.Equal(t, s.Root().ID(), c2.ParentID())
	assert.Same(t, c2, s.CurrentNode(), "Branch must move current to new sibling")
	assert.Equal(t, []NodeID{c1.ID(), c2.ID()}, s.Root().ChildrenIDs(),
		"siblings should be appended in call order")
}

func TestSession_Branch_PreservesOrder(t *testing.T) {
	s := newTestSession(t, "root")

	_, err := s.Dive("first")
	require.NoError(t, err)

	for _, title := range []string{"second", "third", "fourth"} {
		_, err := s.Branch(title)
		require.NoError(t, err)
	}

	assert.Equal(t, []NodeID{2, 3, 4, 5}, s.Root().ChildrenIDs())
}

func TestSession_Branch_InvalidTitleLeavesStateUnchanged(t *testing.T) {
	s := newTestSession(t, "root")
	_, err := s.Dive("子")
	require.NoError(t, err)

	beforeCurrent := s.CurrentNode()
	beforeChildren := s.Root().ChildrenIDs()

	_, err = s.Branch("")

	require.Error(t, err)
	assert.True(t, errors.Is(err, ErrInvalidTitle))
	assert.Same(t, beforeCurrent, s.CurrentNode())
	assert.Equal(t, beforeChildren, s.Root().ChildrenIDs())
}

func TestSession_Branch_BidirectionalIntegrity(t *testing.T) {
	s := newTestSession(t, "root")

	_, err := s.Dive("a")
	require.NoError(t, err)
	sib, err := s.Branch("b")
	require.NoError(t, err)

	parent := s.nodes[sib.ParentID()]
	assert.Contains(t, parent.ChildrenIDs(), sib.ID())
	assert.Equal(t, parent.ID(), sib.ParentID())
}

func TestSession_Up_FromRootReturnsError(t *testing.T) {
	s := newTestSession(t, "root")

	err := s.Up()
	require.Error(t, err)
	assert.True(t, errors.Is(err, ErrAlreadyAtRoot),
		"Up on root should return ErrAlreadyAtRoot, got: %v", err)
	assert.Same(t, s.Root(), s.CurrentNode(), "current must remain at root on error")
}

func TestSession_Up_OneLevel(t *testing.T) {
	s := newTestSession(t, "root")
	_, err := s.Dive("child")
	require.NoError(t, err)

	require.NoError(t, s.Up())
	assert.Same(t, s.Root(), s.CurrentNode())
}

func TestSession_Up_MultipleLevels(t *testing.T) {
	s := newTestSession(t, "root")
	c, err := s.Dive("c")
	require.NoError(t, err)
	_, err = s.Dive("g")
	require.NoError(t, err)

	require.NoError(t, s.Up())
	assert.Same(t, c, s.CurrentNode())

	require.NoError(t, s.Up())
	assert.Same(t, s.Root(), s.CurrentNode())
}

func TestSession_GoToRoot_FromAnywhere(t *testing.T) {
	s := newTestSession(t, "root")
	_, err := s.Dive("c")
	require.NoError(t, err)
	_, err = s.Dive("g")
	require.NoError(t, err)

	s.GoToRoot()
	assert.Same(t, s.Root(), s.CurrentNode())
}

func TestSession_GoToRoot_Idempotent(t *testing.T) {
	s := newTestSession(t, "root")

	s.GoToRoot()
	s.GoToRoot()
	assert.Same(t, s.Root(), s.CurrentNode())
}

func TestSession_GoToID_ToRoot(t *testing.T) {
	s := newTestSession(t, "root")
	_, err := s.Dive("c")
	require.NoError(t, err)

	require.NoError(t, s.GoToID(1))
	assert.Same(t, s.Root(), s.CurrentNode())
}

func TestSession_GoToID_ToChild(t *testing.T) {
	s := newTestSession(t, "root")
	c, err := s.Dive("c")
	require.NoError(t, err)
	s.GoToRoot()

	require.NoError(t, s.GoToID(c.ID()))
	assert.Same(t, c, s.CurrentNode())
}

func TestSession_GoToID_NotFound(t *testing.T) {
	s := newTestSession(t, "root")
	beforeCurrent := s.CurrentNode()

	cases := []NodeID{0, 99, -1}
	for _, id := range cases {
		err := s.GoToID(id)
		require.Error(t, err)
		assert.True(t, errors.Is(err, ErrNotFound),
			"GoToID(%d) should return ErrNotFound, got: %v", id, err)
		assert.Same(t, beforeCurrent, s.CurrentNode(), "current must remain unchanged")
	}
}

func TestSession_GoToTitle_SingleMatch(t *testing.T) {
	s := newTestSession(t, "root")
	c, err := s.Dive("target")
	require.NoError(t, err)
	s.GoToRoot()

	require.NoError(t, s.GoToTitle("target"))
	assert.Same(t, c, s.CurrentNode())
}

func TestSession_GoToTitle_NotFound(t *testing.T) {
	s := newTestSession(t, "root")
	_, err := s.Dive("alpha")
	require.NoError(t, err)
	_, err = s.Branch("beta")
	require.NoError(t, err)
	beforeCurrent := s.CurrentNode()

	err = s.GoToTitle("nonexistent")
	require.Error(t, err)
	assert.True(t, errors.Is(err, ErrNotFound))

	var nf *NotFoundError
	require.True(t, errors.As(err, &nf))
	assert.Equal(t, "nonexistent", nf.Query)
	assert.NotEmpty(t, nf.Suggestions, "suggestions should be populated when nodes exist")
	assert.LessOrEqual(t, len(nf.Suggestions), 3, "suggestions should be at most 3")

	assert.Same(t, beforeCurrent, s.CurrentNode(), "current must remain unchanged")
}

func TestSession_GoToTitle_Ambiguous(t *testing.T) {
	s := newTestSession(t, "root")
	c1, err := s.Dive("dup")
	require.NoError(t, err)
	s.GoToRoot()
	c2, err := s.Dive("dup")
	require.NoError(t, err)
	s.GoToRoot()
	beforeCurrent := s.CurrentNode()

	err = s.GoToTitle("dup")
	require.Error(t, err)
	assert.True(t, errors.Is(err, ErrAmbiguous))

	var ambig *AmbiguousError
	require.True(t, errors.As(err, &ambig))
	assert.Equal(t, "dup", ambig.Title)
	assert.ElementsMatch(t, []NodeID{c1.ID(), c2.ID()}, ambig.CandidateIDs)

	assert.Same(t, beforeCurrent, s.CurrentNode(), "current must remain unchanged")
}

func TestSession_GoToTitle_NotFound_SuggestionsCappedAt3(t *testing.T) {
	s := newTestSession(t, "root")
	for _, title := range []string{"a", "b", "c", "d", "e"} {
		_, err := s.Dive(title)
		require.NoError(t, err)
		s.GoToRoot()
	}

	err := s.GoToTitle("missing")
	require.Error(t, err)

	var nf *NotFoundError
	require.True(t, errors.As(err, &nf))
	assert.Len(t, nf.Suggestions, 3, "suggestions should be capped at 3 even with more nodes")
}

func TestSession_GoToTitle_ExactMatchOnly(t *testing.T) {
	s := newTestSession(t, "学習")
	_, err := s.Dive("Machine Learning")
	require.NoError(t, err)
	beforeCurrent := s.CurrentNode()

	// 部分一致は採用しない
	err = s.GoToTitle("Machine")
	require.Error(t, err)
	assert.True(t, errors.Is(err, ErrNotFound))

	// 大文字小文字も区別する
	err = s.GoToTitle("machine learning")
	require.Error(t, err)
	assert.True(t, errors.Is(err, ErrNotFound))

	assert.Same(t, beforeCurrent, s.CurrentNode())
}

func TestSession_Delete_RootForbidden(t *testing.T) {
	s := newTestSession(t, "root")

	err := s.Delete(s.Root().ID())

	require.Error(t, err)
	assert.True(t, errors.Is(err, ErrRootForbidden))
	assert.Contains(t, s.nodes, s.Root().ID(), "root must remain in nodes map")
}

func TestSession_Delete_NotFound(t *testing.T) {
	s := newTestSession(t, "root")

	cases := []NodeID{0, 99, -1}
	for _, id := range cases {
		err := s.Delete(id)
		require.Error(t, err)
		assert.True(t, errors.Is(err, ErrNotFound),
			"Delete(%d) should return ErrNotFound, got: %v", id, err)
	}
}

func TestSession_Delete_LeafNode(t *testing.T) {
	s := newTestSession(t, "root")
	leaf, err := s.Dive("leaf")
	require.NoError(t, err)
	s.GoToRoot()

	require.NoError(t, s.Delete(leaf.ID()))

	assert.NotContains(t, s.nodes, leaf.ID(), "deleted node must be removed from map")
	assert.Empty(t, s.Root().ChildrenIDs(), "root should have no children after deleting only leaf")
}

func TestSession_Delete_PromotesChildrenToGrandparent(t *testing.T) {
	s := newTestSession(t, "root")
	target, err := s.Dive("target")
	require.NoError(t, err)
	x, err := s.Dive("x")
	require.NoError(t, err)
	s.currentID = target.ID()
	y, err := s.Dive("y")
	require.NoError(t, err)
	s.GoToRoot()

	require.NoError(t, s.Delete(target.ID()))

	// target は消滅
	assert.NotContains(t, s.nodes, target.ID())
	// x, y はルートの子に
	assert.Equal(t, s.Root().ID(), s.nodes[x.ID()].ParentID())
	assert.Equal(t, s.Root().ID(), s.nodes[y.ID()].ParentID())
	// ルートの childrenIDs に x, y が含まれる
	assert.Contains(t, s.Root().ChildrenIDs(), x.ID())
	assert.Contains(t, s.Root().ChildrenIDs(), y.ID())
	assert.NotContains(t, s.Root().ChildrenIDs(), target.ID())
}

func TestSession_Delete_OrderingRule(t *testing.T) {
	// 親の元 childrenIDs が [A, target, B]、target に子 [X, Y] の場合、
	// 削除後の親 childrenIDs は [A, B, X, Y]
	s := newTestSession(t, "root")
	a, err := s.Dive("A")
	require.NoError(t, err)
	s.GoToRoot()
	target, err := s.Dive("target")
	require.NoError(t, err)
	x, err := s.Dive("X")
	require.NoError(t, err)
	s.currentID = target.ID()
	y, err := s.Dive("Y")
	require.NoError(t, err)
	s.GoToRoot()
	b, err := s.Dive("B")
	require.NoError(t, err)
	s.GoToRoot()

	require.Equal(t, []NodeID{a.ID(), target.ID(), b.ID()}, s.Root().ChildrenIDs())

	require.NoError(t, s.Delete(target.ID()))

	assert.Equal(t, []NodeID{a.ID(), b.ID(), x.ID(), y.ID()}, s.Root().ChildrenIDs(),
		"target removed first, children appended at end")
}

func TestSession_Delete_MovesCurrentToParent(t *testing.T) {
	s := newTestSession(t, "root")
	target, err := s.Dive("target")
	require.NoError(t, err)
	// current は target

	require.NoError(t, s.Delete(target.ID()))
	assert.Same(t, s.Root(), s.CurrentNode(),
		"current must move to parent when current node is deleted")
}

func TestSession_Delete_PreservesCurrentWhenUnrelated(t *testing.T) {
	s := newTestSession(t, "root")
	target, err := s.Dive("target")
	require.NoError(t, err)
	s.GoToRoot()
	other, err := s.Dive("other")
	require.NoError(t, err)
	// current は other

	require.NoError(t, s.Delete(target.ID()))
	assert.Same(t, other, s.CurrentNode(), "current should not move when an unrelated node is deleted")
}

func TestSession_Delete_BidirectionalIntegrity(t *testing.T) {
	s := newTestSession(t, "root")
	mid, err := s.Dive("mid")
	require.NoError(t, err)
	leaf1, err := s.Dive("leaf1")
	require.NoError(t, err)
	s.currentID = mid.ID()
	leaf2, err := s.Dive("leaf2")
	require.NoError(t, err)
	s.GoToRoot()

	require.NoError(t, s.Delete(mid.ID()))

	// 双方向整合性チェック
	for id, n := range s.nodes {
		if n.IsRoot() {
			continue
		}
		parent, ok := s.nodes[n.ParentID()]
		require.Truef(t, ok, "parent of node %d not found in nodes", id)
		assert.Containsf(t, parent.ChildrenIDs(), n.ID(),
			"node %d's parent should reference it in ChildrenIDs", id)
	}
	for _, n := range s.nodes {
		for _, childID := range n.ChildrenIDs() {
			child, ok := s.nodes[childID]
			require.Truef(t, ok, "child id %d in node %d's ChildrenIDs not found", childID, n.ID())
			assert.Equalf(t, n.ID(), child.ParentID(),
				"child %d should point back to parent %d", childID, n.ID())
		}
	}
	// leaf1, leaf2 はルートの子になっている
	assert.Equal(t, s.Root().ID(), s.nodes[leaf1.ID()].ParentID())
	assert.Equal(t, s.Root().ID(), s.nodes[leaf2.ID()].ParentID())
}

func TestSession_DeleteRecursive_RootForbidden(t *testing.T) {
	s := newTestSession(t, "root")

	err := s.DeleteRecursive(s.Root().ID())

	require.Error(t, err)
	assert.True(t, errors.Is(err, ErrRootForbidden))
	assert.Contains(t, s.nodes, s.Root().ID())
}

func TestSession_DeleteRecursive_NotFound(t *testing.T) {
	s := newTestSession(t, "root")

	err := s.DeleteRecursive(99)
	require.Error(t, err)
	assert.True(t, errors.Is(err, ErrNotFound))
}

func TestSession_DeleteRecursive_LeafSameAsDelete(t *testing.T) {
	s := newTestSession(t, "root")
	leaf, err := s.Dive("leaf")
	require.NoError(t, err)
	s.GoToRoot()

	require.NoError(t, s.DeleteRecursive(leaf.ID()))

	assert.NotContains(t, s.nodes, leaf.ID())
	assert.Empty(t, s.Root().ChildrenIDs())
}

func TestSession_DeleteRecursive_DeepSubtree(t *testing.T) {
	// root - mid - deep1 - deep2
	s := newTestSession(t, "root")
	mid, err := s.Dive("mid")
	require.NoError(t, err)
	deep1, err := s.Dive("deep1")
	require.NoError(t, err)
	deep2, err := s.Dive("deep2")
	require.NoError(t, err)
	s.GoToRoot()

	require.NoError(t, s.DeleteRecursive(mid.ID()))

	for _, id := range []NodeID{mid.ID(), deep1.ID(), deep2.ID()} {
		assert.NotContains(t, s.nodes, id, "node %d should be removed", id)
	}
	assert.Empty(t, s.Root().ChildrenIDs())
	assert.Same(t, s.Root(), s.CurrentNode(), "current was at root, should remain at root")
}

func TestSession_DeleteRecursive_CurrentInsideSubtreeMovesToParent(t *testing.T) {
	// root - mid - deep
	// current = deep
	s := newTestSession(t, "root")
	mid, err := s.Dive("mid")
	require.NoError(t, err)
	_, err = s.Dive("deep")
	require.NoError(t, err)

	require.NoError(t, s.DeleteRecursive(mid.ID()))

	assert.Same(t, s.Root(), s.CurrentNode(),
		"current was inside the deleted subtree, should move to subtree's parent (root)")
}

func TestSession_DeleteRecursive_CurrentOutsideUnchanged(t *testing.T) {
	s := newTestSession(t, "root")
	target, err := s.Dive("target")
	require.NoError(t, err)
	_, err = s.Dive("under-target")
	require.NoError(t, err)
	s.GoToRoot()
	other, err := s.Dive("other")
	require.NoError(t, err)
	// current = other

	require.NoError(t, s.DeleteRecursive(target.ID()))
	assert.Same(t, other, s.CurrentNode(), "current outside subtree must remain")
}

func TestSession_DeleteRecursive_BidirectionalIntegrity(t *testing.T) {
	s := newTestSession(t, "root")
	a, err := s.Dive("a")
	require.NoError(t, err)
	_, err = s.Dive("a-child")
	require.NoError(t, err)
	s.GoToRoot()
	b, err := s.Dive("b")
	require.NoError(t, err)
	s.GoToRoot()

	require.NoError(t, s.DeleteRecursive(a.ID()))

	// 残ったノードの整合性
	for id, n := range s.nodes {
		if n.IsRoot() {
			continue
		}
		parent, ok := s.nodes[n.ParentID()]
		require.Truef(t, ok, "parent of node %d not in map", id)
		assert.Containsf(t, parent.ChildrenIDs(), n.ID(), "parent doesn't reference child %d", id)
	}
	assert.Equal(t, []NodeID{b.ID()}, s.Root().ChildrenIDs())
}

func TestSession_DeleteRecursive_DeepTreeNoStackOverflow(t *testing.T) {
	// 1万階層の細長いツリーを作って一括削除し、再帰スタック溢れがないことを確認
	const depth = 10000
	s := newTestSession(t, "root")
	for i := 0; i < depth; i++ {
		_, err := s.Dive("d")
		require.NoError(t, err)
	}
	// current は最深ノード
	require.Len(t, s.nodes, depth+1)

	// ルート直下を再帰削除すれば、深さ depth の subtree がすべて消える
	rootChildren := s.Root().ChildrenIDs()
	require.Len(t, rootChildren, 1)

	require.NoError(t, s.DeleteRecursive(rootChildren[0]))

	assert.Len(t, s.nodes, 1, "only root should remain")
	assert.Empty(t, s.Root().ChildrenIDs())
	assert.Same(t, s.Root(), s.CurrentNode(), "current must move to root (subtree's parent)")
}

func TestSession_Walk_SingleNode(t *testing.T) {
	s := newTestSession(t, "root")

	visited := []NodeID{}
	err := s.Walk(func(n *Node) error {
		visited = append(visited, n.ID())
		return nil
	})

	require.NoError(t, err)
	assert.Equal(t, []NodeID{s.Root().ID()}, visited)
}

func TestSession_Walk_PreOrderDFS(t *testing.T) {
	// 構築するツリー（深さ2、幅2）:
	//   root(1)
	//   ├ a(2) ─ a1(3)
	//   │      └ a2(4)
	//   └ b(5) ─ b1(6)
	//          └ b2(7)
	s := newTestSession(t, "root")
	a, err := s.Dive("a")
	require.NoError(t, err)
	_, err = s.Dive("a1")
	require.NoError(t, err)
	s.currentID = a.ID()
	_, err = s.Dive("a2")
	require.NoError(t, err)
	s.GoToRoot()
	b, err := s.Dive("b")
	require.NoError(t, err)
	_, err = s.Dive("b1")
	require.NoError(t, err)
	s.currentID = b.ID()
	_, err = s.Dive("b2")
	require.NoError(t, err)

	visited := []NodeID{}
	err = s.Walk(func(n *Node) error {
		visited = append(visited, n.ID())
		return nil
	})
	require.NoError(t, err)
	assert.Equal(t, []NodeID{1, 2, 3, 4, 5, 6, 7}, visited,
		"Walk should visit pre-order DFS")
}

func TestSession_Walk_PropagatesError(t *testing.T) {
	s := newTestSession(t, "root")
	_, err := s.Dive("a")
	require.NoError(t, err)
	_, err = s.Dive("a1")
	require.NoError(t, err)
	s.GoToRoot()
	_, err = s.Dive("b")
	require.NoError(t, err)

	sentinel := errors.New("stop")
	visited := []NodeID{}
	err = s.Walk(func(n *Node) error {
		visited = append(visited, n.ID())
		if n.Title() == "a" {
			return sentinel
		}
		return nil
	})

	require.ErrorIs(t, err, sentinel)
	assert.Equal(t, []NodeID{1, 2}, visited, "visits stop immediately on error")
}

func TestSession_Children_Found(t *testing.T) {
	s := newTestSession(t, "root")
	c1, err := s.Dive("c1")
	require.NoError(t, err)
	s.GoToRoot()
	c2, err := s.Dive("c2")
	require.NoError(t, err)

	got, err := s.Children(s.Root().ID())
	require.NoError(t, err)
	require.Len(t, got, 2)
	assert.Equal(t, c1.ID(), got[0].ID())
	assert.Equal(t, c2.ID(), got[1].ID())
}

func TestSession_Children_LeafReturnsEmpty(t *testing.T) {
	s := newTestSession(t, "root")
	leaf, err := s.Dive("leaf")
	require.NoError(t, err)

	got, err := s.Children(leaf.ID())
	require.NoError(t, err)
	assert.Empty(t, got)
	assert.NotNil(t, got)
}

func TestSession_Children_NotFound(t *testing.T) {
	s := newTestSession(t, "root")

	_, err := s.Children(99)
	require.Error(t, err)
	assert.True(t, errors.Is(err, ErrNotFound))
}

func TestSession_Path_RootOnly(t *testing.T) {
	s := newTestSession(t, "root")

	got, err := s.Path(s.Root().ID())
	require.NoError(t, err)
	require.Len(t, got, 1)
	assert.Equal(t, s.Root().ID(), got[0].ID())
}

func TestSession_Path_DeepNode(t *testing.T) {
	s := newTestSession(t, "root")
	a, err := s.Dive("a")
	require.NoError(t, err)
	b, err := s.Dive("b")
	require.NoError(t, err)
	c, err := s.Dive("c")
	require.NoError(t, err)

	got, err := s.Path(c.ID())
	require.NoError(t, err)
	require.Len(t, got, 4)
	assert.Equal(t, []NodeID{s.Root().ID(), a.ID(), b.ID(), c.ID()},
		[]NodeID{got[0].ID(), got[1].ID(), got[2].ID(), got[3].ID()})
}

func TestSession_Path_NotFound(t *testing.T) {
	s := newTestSession(t, "root")

	_, err := s.Path(99)
	require.Error(t, err)
	assert.True(t, errors.Is(err, ErrNotFound))
}

func TestSession_Walk_DeepTreeNoStackOverflow(t *testing.T) {
	const depth = 10000
	s := newTestSession(t, "root")
	for i := 0; i < depth; i++ {
		_, err := s.Dive("d")
		require.NoError(t, err)
	}

	count := 0
	err := s.Walk(func(n *Node) error {
		count++
		return nil
	})
	require.NoError(t, err)
	assert.Equal(t, depth+1, count)
}

func TestSession_MultipleSessionsAreIndependent(t *testing.T) {
	s1 := newTestSession(t, "first")
	s2 := newTestSession(t, "second")

	require.NoError(t, s1.SetTitle("changed"))

	assert.Equal(t, "changed", s1.Title())
	assert.Equal(t, "second", s2.Title(), "modifying one Session must not affect another")
	assert.NotSame(t, s1.Root(), s2.Root(), "Roots of different Sessions must not share state")
}
