package tui

import (
	"context"
	"testing"
	"time"

	tea "github.com/charmbracelet/bubbletea"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// makeTestModel は Update テスト用のシンプルな Model を返す。
func makeTestModel(t *testing.T) Model {
	t.Helper()
	mgr := newTestConfigManager(t)
	repo := newTestRepo(t)
	s := newDeterministicSession(t, "Root")
	return newModel(context.Background(), nil, repo, mgr, time.Now, nil, s, "sess", "")
}

// updateModel は (tea.Model, tea.Cmd) を Model + cmd に変換するヘルパ。
func updateModel(t *testing.T, m Model, msg tea.Msg) (Model, tea.Cmd) {
	t.Helper()
	tm, cmd := m.Update(msg)
	got, ok := tm.(Model)
	require.True(t, ok, "Update must return Model, got %T", tm)
	return got, cmd
}

func TestUpdate_WindowSizeMsg_UpdatesDimensions(t *testing.T) {
	m := makeTestModel(t)
	m, _ = updateModel(t, m, tea.WindowSizeMsg{Width: 120, Height: 40})
	assert.Equal(t, 120, m.width)
	assert.Equal(t, 40, m.height)
}

func TestUpdate_CtrlC_ReturnsQuitCmd(t *testing.T) {
	m := makeTestModel(t)
	_, cmd := updateModel(t, m, tea.KeyMsg{Type: tea.KeyCtrlC})
	require.NotNil(t, cmd)
	got := cmd()
	_, isQuit := got.(tea.QuitMsg)
	assert.True(t, isQuit, "expected tea.QuitMsg, got %T", got)
}

func TestUpdate_QuestionMark_TogglesHelp(t *testing.T) {
	m := makeTestModel(t)
	// normal → help
	m, _ = updateModel(t, m, tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune{'?'}})
	assert.Equal(t, modeHelp, m.mode)
	// help → normal (?)
	m, _ = updateModel(t, m, tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune{'?'}})
	assert.Equal(t, modeNormal, m.mode)
}

func TestUpdate_HelpMode_QClosesHelp(t *testing.T) {
	m := makeTestModel(t)
	m.mode = modeHelp
	m, _ = updateModel(t, m, tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune{'q'}})
	assert.Equal(t, modeNormal, m.mode)
}

func TestUpdate_HelpMode_EscClosesHelp(t *testing.T) {
	m := makeTestModel(t)
	m.mode = modeHelp
	m, _ = updateModel(t, m, tea.KeyMsg{Type: tea.KeyEsc})
	assert.Equal(t, modeNormal, m.mode)
}

func TestUpdate_TabCyclesFocus(t *testing.T) {
	m := makeTestModel(t)
	assert.Equal(t, focusInput, m.focus)
	cycle := []focusPane{focusTree, focusChat, focusMemo, focusInput}
	for _, want := range cycle {
		m, _ = updateModel(t, m, tea.KeyMsg{Type: tea.KeyTab})
		assert.Equal(t, want, m.focus)
	}
}

func TestUpdate_TabIgnoredInHelpMode(t *testing.T) {
	m := makeTestModel(t)
	m.mode = modeHelp
	before := m.focus
	m, _ = updateModel(t, m, tea.KeyMsg{Type: tea.KeyTab})
	assert.Equal(t, before, m.focus)
}

func TestUpdate_CtrlCWorksInHelpMode(t *testing.T) {
	m := makeTestModel(t)
	m.mode = modeHelp
	_, cmd := updateModel(t, m, tea.KeyMsg{Type: tea.KeyCtrlC})
	require.NotNil(t, cmd)
	got := cmd()
	_, isQuit := got.(tea.QuitMsg)
	assert.True(t, isQuit)
}

func TestUpdate_UnknownMessage_ModelUnchanged(t *testing.T) {
	m := makeTestModel(t)
	type customMsg struct{}
	got, cmd := updateModel(t, m, customMsg{})
	_ = cmd // 入力欄等が cmd を返すことはあり得るので nil 強制はしない
	assert.Equal(t, m.focus, got.focus)
	assert.Equal(t, m.mode, got.mode)
}
