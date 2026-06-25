package tui

import (
	"strings"

	"github.com/charmbracelet/lipgloss"
)

// helpCommands は表示するテキストコマンド一覧。
var helpCommands = []struct {
	Cmd  string
	Desc string
}{
	{"/dive <title>", "現在ノードを親として子ノードを作成・移動"},
	{"/branch <title>", "同階層に兄弟ノードを作成・移動"},
	{"/up", "親ノードに戻る"},
	{"/root", "ルートノードに戻る"},
	{"/goto <title|id>", "指定ノードにジャンプ"},
	{"/summarize", "現在ノードの要約を手動生成"},
	{"/memo", "メモ編集モード"},
	{"/rename <title>", "現在ノードのタイトル変更"},
	{"/delete", "現在ノードを削除 (子は親に繰り上げ)"},
	{"/delete --recursive", "現在ノードと子を再帰削除"},
	{"/reparent <title|id>", "親ノードを変更 (treeフォーカスのrキー相当)"},
}

// renderHelp はヘルプオーバーレイを中央配置で描画する。
func renderHelp(width, height int, km keymap) string {
	var b strings.Builder
	b.WriteString(lipgloss.NewStyle().Bold(true).Render("chat-grove — ヘルプ"))
	b.WriteString("\n\n")

	b.WriteString(lipgloss.NewStyle().Bold(true).Render("テキストコマンド"))
	b.WriteString("\n")
	for _, c := range helpCommands {
		b.WriteString("  ")
		b.WriteString(padRight(c.Cmd, 24))
		b.WriteString(c.Desc)
		b.WriteString("\n")
	}
	b.WriteString("\n")

	b.WriteString(lipgloss.NewStyle().Bold(true).Render("キーバインド"))
	b.WriteString("\n")
	bindings := []struct {
		Key, Desc string
	}{
		{"Tab", "フォーカス切替 (input→tree→chat→memo)"},
		{"?", "このヘルプを開閉"},
		{"q (help)", "ヘルプを閉じる"},
		{"Esc (help)", "ヘルプを閉じる"},
		{"Ctrl+C", "終了"},
		{"j / k (tree)", "カーソル上下"},
		{"Enter (tree)", "選択ノードへジャンプ"},
		{"d (tree)", "子ノードを作成"},
		{"b (tree)", "兄弟ノードを作成"},
		{"u (tree)", "親ノードに戻る"},
		{"e (tree)", "タイトル編集"},
		{"m (tree)", "メモ編集"},
		{"r (tree)", "親ノード変更"},
		{"x (tree)", "ノード削除 (繰り上げ)"},
		{"X (tree)", "ノード削除 (再帰)"},
		{"Ctrl+S (memo)", "メモを保存"},
		{"Esc (memo)", "メモ編集を破棄"},
		{"y / n (confirm)", "削除確認"},
	}
	for _, b1 := range bindings {
		b.WriteString("  ")
		b.WriteString(padRight(b1.Key, 18))
		b.WriteString(b1.Desc)
		b.WriteString("\n")
	}

	content := b.String()
	box := lipgloss.NewStyle().
		Border(lipgloss.RoundedBorder()).
		Padding(1, 2).
		Render(content)

	return lipgloss.Place(width, height, lipgloss.Center, lipgloss.Center, box)
}

// padRight は s を w 桁にスペースで右詰めする (visible width 計算は単純化)。
func padRight(s string, w int) string {
	if len(s) >= w {
		return s + " "
	}
	return s + strings.Repeat(" ", w-len(s))
}
