package tui

import (
	"testing"

	tea "github.com/charmbracelet/bubbletea"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// keyRune は単一 rune の KeyMsg を組み立てるヘルパ。
func keyRune(r rune) tea.KeyMsg {
	return tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune{r}}
}

// makeTreeFocusedModel は tree フォーカス + ノード 3 つ (Root, A, B) の Model を返す。
func makeTreeFocusedModel(t *testing.T) Model {
	t.Helper()
	m := makeTestModel(t)
	_, err := m.session.Dive("A")
	require.NoError(t, err)
	require.NoError(t, m.session.Up())
	_, err = m.session.Dive("B")
	require.NoError(t, err)
	require.NoError(t, m.session.Up())
	m.focus = focusTree
	m.treeCursor = m.session.Root().ID()
	return m
}

func TestUpdate_Tree_JMovesCursorDown(t *testing.T) {
	m := makeTreeFocusedModel(t)
	root := m.treeCursor
	m, _ = updateModel(t, m, keyRune('j'))
	assert.NotEqual(t, root, m.treeCursor)
}

func TestUpdate_Tree_JAtBottomDoesNotMove(t *testing.T) {
	m := makeTreeFocusedModel(t)
	// 一番下まで移動
	for i := 0; i < 10; i++ {
		m, _ = updateModel(t, m, keyRune('j'))
	}
	last := m.treeCursor
	m, _ = updateModel(t, m, keyRune('j'))
	assert.Equal(t, last, m.treeCursor)
}

func TestUpdate_Tree_KMovesCursorUpAndStopsAtTop(t *testing.T) {
	m := makeTreeFocusedModel(t)
	m, _ = updateModel(t, m, keyRune('j'))
	m, _ = updateModel(t, m, keyRune('k'))
	assert.Equal(t, m.session.Root().ID(), m.treeCursor)
	// 端を越えて押しても動かない
	m, _ = updateModel(t, m, keyRune('k'))
	assert.Equal(t, m.session.Root().ID(), m.treeCursor)
}

func TestUpdate_Tree_EnterJumpsToCursor(t *testing.T) {
	m := makeTreeFocusedModel(t)
	// 次のノード (A) にカーソル移動
	m, _ = updateModel(t, m, keyRune('j'))
	target := m.treeCursor
	m, _ = updateModel(t, m, tea.KeyMsg{Type: tea.KeyEnter})
	assert.Equal(t, target, m.session.CurrentNode().ID())
	assert.Equal(t, focusInput, m.focus)
}

func TestUpdate_Tree_UCallsSessionUp(t *testing.T) {
	m := makeTreeFocusedModel(t)
	_, err := m.session.Dive("Child")
	require.NoError(t, err)
	require.NotEqual(t, m.session.Root().ID(), m.session.CurrentNode().ID())

	m, _ = updateModel(t, m, keyRune('u'))
	assert.Equal(t, m.session.Root().ID(), m.session.CurrentNode().ID())
}

func TestUpdate_Tree_DEntersModeDive(t *testing.T) {
	m := makeTreeFocusedModel(t)
	m, _ = updateModel(t, m, keyRune('d'))
	assert.Equal(t, modeDive, m.mode)
	assert.Equal(t, focusInput, m.focus)
}

func TestUpdate_DiveMode_EnterCreatesChild(t *testing.T) {
	m := makeTreeFocusedModel(t)
	m, _ = updateModel(t, m, keyRune('d'))
	m.input.SetValue("線形回帰")
	m, _ = updateModel(t, m, tea.KeyMsg{Type: tea.KeyEnter})
	assert.Equal(t, "線形回帰", m.session.CurrentNode().Title())
	assert.Equal(t, modeNormal, m.mode)
}

func TestUpdate_DiveMode_EscCancels(t *testing.T) {
	m := makeTreeFocusedModel(t)
	rootID := m.session.Root().ID()
	m, _ = updateModel(t, m, keyRune('d'))
	m.input.SetValue("破棄するタイトル")
	m, _ = updateModel(t, m, tea.KeyMsg{Type: tea.KeyEsc})
	assert.Equal(t, modeNormal, m.mode)
	assert.Equal(t, rootID, m.session.CurrentNode().ID())
}

func TestUpdate_Tree_EEntersModeRename(t *testing.T) {
	m := makeTreeFocusedModel(t)
	m, _ = updateModel(t, m, keyRune('e'))
	assert.Equal(t, modeRename, m.mode)
	// initial value = current title
	assert.Equal(t, m.session.CurrentNode().Title(), m.input.Value())
}

func TestUpdate_RenameMode_EnterUpdatesTitle(t *testing.T) {
	m := makeTreeFocusedModel(t)
	m, _ = updateModel(t, m, keyRune('e'))
	m.input.SetValue("新名前")
	m, _ = updateModel(t, m, tea.KeyMsg{Type: tea.KeyEnter})
	assert.Equal(t, "新名前", m.session.CurrentNode().Title())
	assert.Equal(t, modeNormal, m.mode)
}

func TestUpdate_Tree_MEntersModeMemoEdit(t *testing.T) {
	m := makeTreeFocusedModel(t)
	m, _ = updateModel(t, m, keyRune('m'))
	assert.Equal(t, modeMemoEdit, m.mode)
	assert.Equal(t, focusMemo, m.focus)
}

func TestUpdate_MemoEdit_CtrlSSavesAndExits(t *testing.T) {
	m := makeTreeFocusedModel(t)
	m, _ = updateModel(t, m, keyRune('m'))
	m.memoArea.SetValue("メモ内容")
	m, _ = updateModel(t, m, tea.KeyMsg{Type: tea.KeyCtrlS})
	assert.Equal(t, "メモ内容", m.session.CurrentNode().Memo())
	assert.Equal(t, modeNormal, m.mode)
}

func TestUpdate_MemoEdit_EscDiscards(t *testing.T) {
	m := makeTreeFocusedModel(t)
	m, _ = updateModel(t, m, keyRune('m'))
	m.memoArea.SetValue("捨てる")
	m, _ = updateModel(t, m, tea.KeyMsg{Type: tea.KeyEsc})
	assert.Equal(t, "", m.session.CurrentNode().Memo())
	assert.Equal(t, modeNormal, m.mode)
}

func TestUpdate_Tree_XOnRoot_Flash(t *testing.T) {
	m := makeTreeFocusedModel(t)
	m, _ = updateModel(t, m, keyRune('x'))
	assert.Equal(t, modeNormal, m.mode)
	assert.Equal(t, flashError, m.flash.Level)
}

func TestUpdate_Tree_XOnChild_EntersDeleteConfirm(t *testing.T) {
	m := makeTreeFocusedModel(t)
	// カーソルを A (子) へ
	m, _ = updateModel(t, m, keyRune('j'))
	m, _ = updateModel(t, m, keyRune('x'))
	assert.Equal(t, modeDeleteConfirm, m.mode)
}

func TestUpdate_Tree_BigXOnChild_EntersRecursiveConfirm(t *testing.T) {
	m := makeTreeFocusedModel(t)
	m, _ = updateModel(t, m, keyRune('j'))
	m, _ = updateModel(t, m, tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune{'X'}})
	assert.Equal(t, modeDeleteRecursiveConfirm, m.mode)
}

func TestUpdate_MemoCmd_EntersModeMemoEdit(t *testing.T) {
	m := makeTestModel(t)
	m, _ = submitInput(t, m, "/memo")
	assert.Equal(t, modeMemoEdit, m.mode)
	assert.Equal(t, focusMemo, m.focus)
}
