package domain

import (
	"fmt"
	"strings"
	"time"
)

// NodeSnapshot は永続化レイヤから [Node] を再構築するためのデータ。
// すべてのフィールドは公開で、JSON / DB 等任意の表現から組み立てて [Restore]
// に渡せる。
type NodeSnapshot struct {
	ID          NodeID
	Title       string
	Summary     string
	Memo        string
	Messages    []Message
	ParentID    NodeID
	ChildrenIDs []NodeID
	CreatedAt   time.Time
}

// SessionSnapshot は永続化レイヤから [Session] を再構築するためのデータ。
type SessionSnapshot struct {
	Title     string
	RootID    NodeID
	CurrentID NodeID
	Nodes     []NodeSnapshot
}

// Restore はスナップショットから [Session] を再構築する。
//
// 検証手順:
//  1. Title が空または空白のみ → [ErrInvalidTitle]
//  2. NodeID 重複 → [ErrInconsistentSnapshot]
//  3. RootID / CurrentID が nodes に存在しない → [ErrInconsistentSnapshot]
//  4. ルートノードの ParentID が 0 でない → [ErrInconsistentSnapshot]
//  5. 親→子・子→親の双方向整合性違反 → [ErrInconsistentSnapshot]
//
// IDGenerator はデフォルトで「保存済み最大 NodeID + 1」から始まる単調増加
// カウンタになる。[WithIDGenerator] で明示的に上書き可能（opts は内部の
// デフォルトより後に適用されるため優先される）。
func Restore(snap SessionSnapshot, opts ...Option) (*Session, error) {
	if strings.TrimSpace(snap.Title) == "" {
		return nil, ErrInvalidTitle
	}

	nodes := make(map[NodeID]*Node, len(snap.Nodes))
	var maxID NodeID
	for _, ns := range snap.Nodes {
		if _, dup := nodes[ns.ID]; dup {
			return nil, fmt.Errorf("%w: duplicate node id %d", ErrInconsistentSnapshot, ns.ID)
		}
		messages := make([]Message, len(ns.Messages))
		copy(messages, ns.Messages)
		childrenIDs := make([]NodeID, len(ns.ChildrenIDs))
		copy(childrenIDs, ns.ChildrenIDs)
		nodes[ns.ID] = &Node{
			id:          ns.ID,
			title:       ns.Title,
			summary:     ns.Summary,
			memo:        ns.Memo,
			messages:    messages,
			parentID:    ns.ParentID,
			childrenIDs: childrenIDs,
			createdAt:   ns.CreatedAt,
		}
		if ns.ID > maxID {
			maxID = ns.ID
		}
	}

	root, ok := nodes[snap.RootID]
	if !ok {
		return nil, fmt.Errorf("%w: root id %d not found", ErrInconsistentSnapshot, snap.RootID)
	}
	if root.parentID != nilParentID {
		return nil, fmt.Errorf("%w: root node parentID must be 0, got %d",
			ErrInconsistentSnapshot, root.parentID)
	}
	if _, ok := nodes[snap.CurrentID]; !ok {
		return nil, fmt.Errorf("%w: current id %d not found",
			ErrInconsistentSnapshot, snap.CurrentID)
	}

	// 子→親整合性: 全 non-root ノードについて、親が存在し、親の childrenIDs に
	// 自分の id が含まれることを確認
	for id, n := range nodes {
		if id == snap.RootID {
			continue
		}
		parent, ok := nodes[n.parentID]
		if !ok {
			return nil, fmt.Errorf("%w: node %d's parent %d not found",
				ErrInconsistentSnapshot, id, n.parentID)
		}
		found := false
		for _, c := range parent.childrenIDs {
			if c == id {
				found = true
				break
			}
		}
		if !found {
			return nil, fmt.Errorf("%w: node %d not in parent %d's childrenIDs",
				ErrInconsistentSnapshot, id, n.parentID)
		}
	}

	// 親→子整合性: 全 childrenIDs が実在し、参照元と parentID が一致することを確認
	for _, n := range nodes {
		for _, childID := range n.childrenIDs {
			child, ok := nodes[childID]
			if !ok {
				return nil, fmt.Errorf("%w: child id %d (referenced by %d) not found",
					ErrInconsistentSnapshot, childID, n.id)
			}
			if child.parentID != n.id {
				return nil, fmt.Errorf("%w: child %d's parentID %d doesn't match parent %d",
					ErrInconsistentSnapshot, childID, child.parentID, n.id)
			}
		}
	}

	// IDGenerator のデフォルトを max+1 始まりに差し替え、その後 user opts を適用
	cfg := defaultConfig()
	counter := maxID
	cfg.idGen = func() NodeID {
		counter++
		return counter
	}
	for _, opt := range opts {
		opt(&cfg)
	}

	return &Session{
		title:     snap.Title,
		rootID:    snap.RootID,
		currentID: snap.CurrentID,
		nodes:     nodes,
		cfg:       cfg,
	}, nil
}
