package tui

import (
	"errors"
	"fmt"
	"strings"

	"github.com/charmbracelet/lipgloss"
)

// View は Bubble Tea 規約のレンダリング関数。
//
// 流れ:
//  1. width/height ゼロ (初回) は空文字列
//  2. ターミナルが最小サイズ未満なら警告メッセージ
//  3. mode=help ならヘルプオーバーレイ
//  4. 通常: タイトルバー + (左右ペイン) + ステータスバー
func (m Model) view() string {
	if m.width == 0 || m.height == 0 {
		return ""
	}
	panes, err := computeLayout(m.width, m.height)
	if err != nil {
		if errors.Is(err, errTooSmall) {
			return tooSmallMessage(m.width, m.height)
		}
		return fmt.Sprintf("layout error: %v", err)
	}
	if m.mode == modeHelp {
		return renderHelp(m.width, m.height, m.keymap)
	}
	title := m.renderTitleBar()
	status := m.renderStatusBar()
	tree := m.renderTreePane(panes.Tree)
	memo := m.renderMemoPane(panes.Memo)
	chat := m.renderChatPane(panes.Chat)
	input := m.renderInputPane(panes.Input)
	left := lipgloss.JoinVertical(lipgloss.Left, tree, memo)
	right := lipgloss.JoinVertical(lipgloss.Left, chat, input)
	body := lipgloss.JoinHorizontal(lipgloss.Top, left, right)
	return lipgloss.JoinVertical(lipgloss.Left, title, body, status)
}

// 既存の View (Phase 3 で stub) を本実装で上書き
func (m Model) View() string { return m.view() }

func tooSmallMessage(w, h int) string {
	return fmt.Sprintf("ウィンドウが小さすぎます (現在: %dx%d, 最低: %dx%d)", w, h, minTerminalWidth, minTerminalHeight)
}

// renderTitleBar はタイトルバー文字列を返す。
//
// 形式: `chat-grove — <セッションタイトル> · <provider>:<model>` (provider/model はあれば)
func (m Model) renderTitleBar() string {
	provName := ""
	if m.cfgMgr != nil {
		provName = m.cfgMgr.GetProvider()
	}
	parts := []string{"chat-grove", "—", m.session.Title()}
	if provName != "" {
		suffix := provName
		if m.modelName != "" {
			suffix = provName + ":" + m.modelName
		}
		parts = append(parts, "·", suffix)
	}
	return styles.TitleBar.Width(m.width).Render(strings.Join(parts, " "))
}

// renderStatusBar はステータスバー文字列を返す。
func (m Model) renderStatusBar() string {
	node := m.session.CurrentNode().Title()
	turns := len(m.session.CurrentNode().Messages()) / 2
	flash := ""
	if m.flash.Text != "" {
		switch m.flash.Level {
		case flashError:
			flash = "  " + styles.FlashError.Render("✗ "+m.flash.Text)
		case flashWarn:
			flash = "  " + styles.FlashWarn.Render("⚠ "+m.flash.Text)
		}
	}
	left := fmt.Sprintf("node: %s  turn: %d", node, turns)
	right := "tab: フォーカス · /dive /branch /up · ?: ヘルプ"
	line := left + flash + "  ·  " + right
	return styles.StatusBar.Width(m.width).Render(line)
}

// borderForFocus は focused 中ならアクティブスタイルを返す。
func (m Model) borderForFocus(pane focusPane, w, h int) lipgloss.Style {
	s := styles.BorderBlurred
	if m.focus == pane {
		s = styles.BorderFocused
	}
	// border は外側に追加されるので内側コンテンツ幅・高さを調整
	return s.Width(w - 2).Height(h - 2)
}

// renderTreePane は tree ペインを描画する。
func (m Model) renderTreePane(r rect) string {
	rows := flattenTree(m.session, m.session.CurrentNode().ID(), m.treeCursor)
	var b strings.Builder
	for _, row := range rows {
		indent := strings.Repeat("  ", row.Depth)
		prefix := "  "
		if row.IsCursor {
			prefix = "▶ "
		}
		line := indent + prefix + row.Title
		switch {
		case row.IsCursor:
			line = styles.CursorRow.Render(line)
		case row.IsCurrent:
			line = styles.CurrentRow.Render(line)
		}
		b.WriteString(line + "\n")
	}
	return m.borderForFocus(focusTree, r.Width, r.Height).Render(b.String())
}

// renderMemoPane はメモペインを描画する。
func (m Model) renderMemoPane(r rect) string {
	var content string
	if m.mode == modeMemoEdit {
		content = m.memoArea.View()
	} else {
		memo := m.session.CurrentNode().Memo()
		if memo == "" {
			memo = "(メモなし)"
		}
		content = "memo:\n" + memo
	}
	return m.borderForFocus(focusMemo, r.Width, r.Height).Render(content)
}

// renderChatPane はチャットペインを描画する。
func (m Model) renderChatPane(r rect) string {
	msgs := m.session.CurrentNode().Messages()
	var b strings.Builder
	for _, msg := range msgs {
		prefix := "you: "
		if msg.Role == "assistant" {
			prefix = "ai:  "
		}
		b.WriteString(prefix + msg.Content + "\n")
	}
	if m.pending.ChatToken != 0 {
		b.WriteString("\n... 考え中 ...\n")
	}
	return m.borderForFocus(focusChat, r.Width, r.Height).Render(b.String())
}

// renderInputPane は入力ペインを描画する。
// 削除確認モードでは [y/N] プロンプトを表示する。
func (m Model) renderInputPane(r rect) string {
	var content string
	switch m.mode {
	case modeDeleteConfirm:
		content = fmt.Sprintf("「%s」を削除しますか？子ノードは親に繰り上がります。[y/N]", m.targetTitle())
	case modeDeleteRecursiveConfirm:
		content = fmt.Sprintf("「%s」と子ノードを削除しますか？この操作は取り消せません。[y/N]", m.targetTitle())
	case modeDive:
		content = "dive: " + m.input.View()
	case modeBranch:
		content = "branch: " + m.input.View()
	case modeRename:
		content = "rename: " + m.input.View()
	case modeReparent:
		content = "reparent: " + m.input.View()
	default:
		content = m.input.View()
	}
	return m.borderForFocus(focusInput, r.Width, r.Height).Render(content)
}

// targetTitle は pendingDeleteTarget のノードタイトルを返す。
func (m Model) targetTitle() string {
	if n, err := m.session.FindByID(m.pendingDeleteTarget); err == nil {
		return n.Title()
	}
	return "?"
}
