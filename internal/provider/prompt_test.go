package provider

import (
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"
)

func TestBuildSystemPrompt_SingleNode(t *testing.T) {
	tree := TreeView{Root: TreeNode{ID: 1, Title: "機械学習"}}
	got := BuildSystemPrompt(tree, NodeContext{Title: "機械学習"})
	assert.Contains(t, got, "現在のテーマ")
	assert.Contains(t, got, "機械学習")
}

func TestBuildSystemPrompt_TreeWithChildrenAndGrandchildren(t *testing.T) {
	tree := TreeView{Root: TreeNode{
		ID: 1, Title: "機械学習", Summary: "ML 全般",
		Children: []TreeNode{
			{ID: 2, Title: "教師あり学習", Children: []TreeNode{{ID: 3, Title: "線形回帰"}}},
			{ID: 4, Title: "教師なし学習"},
		},
	}}
	got := BuildSystemPrompt(tree, NodeContext{Title: "教師あり学習"})

	for _, want := range []string{"機械学習", "教師あり学習", "線形回帰", "教師なし学習", "ML 全般"} {
		assert.Contains(t, got, want, "missing %q in prompt", want)
	}
	// 階層表現があること (インデントとして 2 spaces × depth)
	assert.Contains(t, got, "  教師あり学習") // depth 1 = 2 spaces
	assert.Contains(t, got, "    線形回帰")  // depth 2 = 4 spaces
}

func TestBuildSystemPrompt_SummaryAttached(t *testing.T) {
	tree := TreeView{Root: TreeNode{
		ID: 1, Title: "親",
		Children: []TreeNode{{ID: 2, Title: "子A", Summary: "子Aの要約"}, {ID: 3, Title: "子B"}},
	}}
	got := BuildSystemPrompt(tree, NodeContext{Title: "親"})
	assert.Contains(t, got, "子Aの要約")
	// 子B はタイトルのみ → "子B" は出るが "要約" 接頭辞は子Aのところだけ
	idxA := strings.Index(got, "子A")
	idxB := strings.Index(got, "子B")
	assert.Greater(t, idxA, 0)
	assert.Greater(t, idxB, idxA, "子A が 子B より先に出現する")
}

func TestBuildSystemPrompt_MemoIncluded(t *testing.T) {
	tree := TreeView{Root: TreeNode{ID: 1, Title: "親"}}
	got := BuildSystemPrompt(tree, NodeContext{Title: "親", Memo: "重要な観点"})
	assert.Contains(t, got, "ユーザのメモ")
	assert.Contains(t, got, "重要な観点")
}

func TestBuildSystemPrompt_MemoOmittedWhenEmpty(t *testing.T) {
	tree := TreeView{Root: TreeNode{ID: 1, Title: "親"}}
	got := BuildSystemPrompt(tree, NodeContext{Title: "親"})
	assert.NotContains(t, got, "ユーザのメモ")
}

func TestBuildSystemPrompt_EmptyTree(t *testing.T) {
	tree := TreeView{Root: TreeNode{ID: 1, Title: ""}}
	got := BuildSystemPrompt(tree, NodeContext{Title: ""})
	assert.Contains(t, got, "現在のテーマはまだ設定されていません")
}

func TestBuildSystemPrompt_Deterministic(t *testing.T) {
	tree := TreeView{Root: TreeNode{
		ID: 1, Title: "親", Summary: "概要",
		Children: []TreeNode{{ID: 2, Title: "子"}},
	}}
	ctx := NodeContext{Title: "親", Memo: "メモ"}
	a := BuildSystemPrompt(tree, ctx)
	b := BuildSystemPrompt(tree, ctx)
	assert.Equal(t, a, b)
}
