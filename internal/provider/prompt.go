package provider

import (
	"fmt"
	"strings"
)

// TreeView は AI に提示するツリー全体の view-only スナップショット。
// chat-grove の `internal/domain.Session` から CLI / TUI 層が変換して渡す想定。
type TreeView struct {
	Root TreeNode
}

// TreeNode は単一ノードのメタデータと子ノード。Summary は空可。
type TreeNode struct {
	ID       int
	Title    string
	Summary  string
	Children []TreeNode
}

// NodeContext は現在ユーザがいるノードのメタデータ (タイトル + メモ)。
// Memo は空可。
type NodeContext struct {
	Title string
	Memo  string
}

// BuildSystemPrompt は AI への system prompt をツリー概観 + 現在ノードの
// コンテキストから組み立てる。出力は決定的 (同じ入力 → 同じ出力)。
//
// 構造:
//
//	# 知識ツリーの全体構造
//	  <root.title>: <summary>
//	    <child.title>
//	      <grandchild.title>: <summary>
//
//	# 現在のノード
//	タイトル: <title>
//	ユーザのメモ: <memo>          ← memo が空なら省略
func BuildSystemPrompt(tree TreeView, current NodeContext) string {
	var b strings.Builder

	b.WriteString("# 知識ツリーの全体構造\n")
	if tree.Root.Title == "" && len(tree.Root.Children) == 0 {
		b.WriteString("(現在のテーマはまだ設定されていません)\n")
	} else {
		writeTreeNode(&b, tree.Root, 0)
	}

	b.WriteString("\n# 現在のノード\n")
	if current.Title == "" {
		b.WriteString("現在のテーマはまだ設定されていません。\n")
	} else {
		fmt.Fprintf(&b, "現在のテーマ: %s\n", current.Title)
	}
	if current.Memo != "" {
		fmt.Fprintf(&b, "ユーザのメモ: %s\n", current.Memo)
	}
	return b.String()
}

// writeTreeNode は 1 ノードを再帰的に書き出す。インデントは 2 spaces × depth。
func writeTreeNode(b *strings.Builder, n TreeNode, depth int) {
	indent := strings.Repeat("  ", depth)
	if n.Summary != "" {
		fmt.Fprintf(b, "%s%s: %s\n", indent, n.Title, n.Summary)
	} else {
		fmt.Fprintf(b, "%s%s\n", indent, n.Title)
	}
	for _, c := range n.Children {
		writeTreeNode(b, c, depth+1)
	}
}
