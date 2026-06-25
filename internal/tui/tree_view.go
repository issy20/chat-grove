package tui

import (
	"github.com/issy20/chat-grove/internal/domain"
	"github.com/issy20/chat-grove/internal/provider"
)

// flatRow は tree ペイン描画用の 1 行データ。
type flatRow struct {
	ID        domain.NodeID
	Depth     int
	Title     string
	IsCurrent bool // session の current node か
	IsCursor  bool // ツリーペインのカーソル位置か
}

// flattenTree は Session を深さ優先順で flat list に変換する pure 関数。
//
// ルートを Depth=0 で先頭に置き、子は ChildrenIDs の順 (= 挿入順) で展開。
// IsCurrent / IsCursor フラグは引数で指定された ID と一致する行に立てる。
func flattenTree(s *domain.Session, current, cursor domain.NodeID) []flatRow {
	out := make([]flatRow, 0, 16)
	var walk func(id domain.NodeID, depth int)
	walk = func(id domain.NodeID, depth int) {
		n, err := s.FindByID(id)
		if err != nil {
			return
		}
		out = append(out, flatRow{
			ID:        n.ID(),
			Depth:     depth,
			Title:     n.Title(),
			IsCurrent: n.ID() == current,
			IsCursor:  n.ID() == cursor,
		})
		for _, c := range n.ChildrenIDs() {
			walk(c, depth+1)
		}
	}
	walk(s.Root().ID(), 0)
	return out
}

// toProviderTree は Session を provider.TreeView に変換する pure 関数。
//
// provider.BuildSystemPrompt に渡せる構造で、各ノードの Title / Summary を
// そのまま転写する。子の順序は ChildrenIDs に従う。
func toProviderTree(s *domain.Session) provider.TreeView {
	return provider.TreeView{Root: convertNode(s, s.Root().ID())}
}

func convertNode(s *domain.Session, id domain.NodeID) provider.TreeNode {
	n, err := s.FindByID(id)
	if err != nil {
		return provider.TreeNode{}
	}
	children := n.ChildrenIDs()
	out := provider.TreeNode{
		ID:       int(n.ID()),
		Title:    n.Title(),
		Summary:  n.Summary(),
		Children: make([]provider.TreeNode, 0, len(children)),
	}
	for _, cid := range children {
		out.Children = append(out.Children, convertNode(s, cid))
	}
	return out
}
