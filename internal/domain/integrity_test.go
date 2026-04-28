package domain

import (
	"errors"
	"math/rand"
	"strconv"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// assertIntegrity は Session 内部の整合性プロパティを検証する。
//   1. Walk で訪問するノード数が len(s.nodes) と一致する
//   2. ルートでない全ノードについて、parentID で参照される親が存在し、
//      その親の childrenIDs に自身の ID が含まれる
//   3. 全ノードについて、childrenIDs に列挙された ID は実在し、対応する
//      子ノードの parentID は自身を指す
//   4. currentID が実在するノードを指す
//
// 違反があった場合は t.Fatalf で停止する。
func assertIntegrity(t *testing.T, s *Session) {
	t.Helper()

	// (1) Walk と nodes の整合
	visited := 0
	require.NoError(t, s.Walk(func(n *Node) error {
		visited++
		return nil
	}))
	require.Equal(t, len(s.nodes), visited,
		"Walk visited %d nodes but s.nodes has %d", visited, len(s.nodes))

	// (2) 子→親方向の整合
	for id, n := range s.nodes {
		if n.IsRoot() {
			continue
		}
		parent, ok := s.nodes[n.ParentID()]
		require.Truef(t, ok, "parent %d of node %d not found", n.ParentID(), id)
		assert.Containsf(t, parent.ChildrenIDs(), n.ID(),
			"node %d's parent %d does not reference it in ChildrenIDs",
			id, parent.ID())
	}

	// (3) 親→子方向の整合
	for _, n := range s.nodes {
		for _, childID := range n.ChildrenIDs() {
			child, ok := s.nodes[childID]
			require.Truef(t, ok, "child id %d in node %d's ChildrenIDs not found",
				childID, n.ID())
			assert.Equalf(t, n.ID(), child.ParentID(),
				"child %d should point back to parent %d", childID, n.ID())
		}
	}

	// (4) currentID の整合
	_, ok := s.nodes[s.currentID]
	assert.True(t, ok, "currentID %d does not refer to an existing node", s.currentID)
}

func TestIntegrity_RandomDiveBranchOperations(t *testing.T) {
	const seed = 20260428
	const operations = 100

	s := newTestSession(t, "root")
	rng := rand.New(rand.NewSource(seed))

	for i := 0; i < operations; i++ {
		// 50%: Dive、25%: Branch（ルート以外）、25%: ランダムノードに移動
		switch n := rng.Intn(4); n {
		case 0, 1:
			_, err := s.Dive("d" + strconv.Itoa(i))
			require.NoError(t, err)
		case 2:
			if !s.CurrentNode().IsRoot() {
				_, err := s.Branch("b" + strconv.Itoa(i))
				require.NoError(t, err)
			}
		case 3:
			ids := make([]NodeID, 0, len(s.nodes))
			for id := range s.nodes {
				ids = append(ids, id)
			}
			s.currentID = ids[rng.Intn(len(ids))]
		}
		assertIntegrity(t, s)
	}
}

func TestIntegrity_RandomDeleteOperations(t *testing.T) {
	const seed = 20260428
	const operations = 50

	s := newTestSession(t, "root")
	rng := rand.New(rand.NewSource(seed))

	// まずある程度ノードを生成
	for i := 0; i < 30; i++ {
		_, err := s.Dive("n" + strconv.Itoa(i))
		require.NoError(t, err)
		if rng.Intn(2) == 0 && !s.CurrentNode().IsRoot() {
			s.currentID = s.CurrentNode().ParentID()
		}
	}
	assertIntegrity(t, s)

	for i := 0; i < operations; i++ {
		ids := make([]NodeID, 0, len(s.nodes))
		for id := range s.nodes {
			if id != s.rootID {
				ids = append(ids, id)
			}
		}
		if len(ids) == 0 {
			break
		}
		victim := ids[rng.Intn(len(ids))]

		// 50% で Delete、50% で DeleteRecursive
		var err error
		if rng.Intn(2) == 0 {
			err = s.Delete(victim)
		} else {
			err = s.DeleteRecursive(victim)
		}
		// ルート以外は ErrNotFound にもならない（victim は s.nodes 内から選んだ）
		require.NoError(t, err)
		assertIntegrity(t, s)
	}
}

func TestIntegrity_MixedOperationsErrorsLeaveStateIntact(t *testing.T) {
	// 失敗操作を挟んでも整合性が崩れないことを確認
	s := newTestSession(t, "root")

	// ルート上で Branch / Up / Delete はすべてエラーを返す
	_, branchErr := s.Branch("x")
	upErr := s.Up()
	delErr := s.Delete(s.Root().ID())
	delRecErr := s.DeleteRecursive(s.Root().ID())

	require.True(t, errors.Is(branchErr, ErrRootForbidden))
	require.True(t, errors.Is(upErr, ErrAlreadyAtRoot))
	require.True(t, errors.Is(delErr, ErrRootForbidden))
	require.True(t, errors.Is(delRecErr, ErrRootForbidden))

	assertIntegrity(t, s)
	assert.Len(t, s.nodes, 1)
}
