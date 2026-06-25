package tui

import (
	"strings"
	"testing"

	"github.com/issy20/chat-grove/internal/domain"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestView_BelowMinimum_ShowsTooSmallMessage(t *testing.T) {
	m := makeTestModel(t)
	m.width = 40
	m.height = 10
	out := m.View()
	assert.Contains(t, out, "ウィンドウが小さすぎます")
}

func TestView_TypicalSize_ContainsKeyElements(t *testing.T) {
	m := makeTestModel(t)
	m.width = 120
	m.height = 40
	// 何かメッセージを追加して chat ペインに描画させる
	_ = m.session.CurrentNode().AppendMessage(domain.RoleUser, "教師あり学習とは？")
	_ = m.session.CurrentNode().AppendMessage(domain.RoleAssistant, "データにラベルを付与し...")

	out := m.View()
	assert.Contains(t, out, "chat-grove")
	assert.Contains(t, out, "Root", "セッションタイトルが表示される")
	assert.Contains(t, out, "tab:")
	assert.Contains(t, out, "教師あり学習とは？")
	assert.Contains(t, out, "データにラベルを付与し")
	assert.Contains(t, out, "node:")
}

func TestView_DeleteConfirmShowsPrompt(t *testing.T) {
	m := makeTestModel(t)
	m.width = 120
	m.height = 40
	_, err := m.session.Dive("Child")
	require.NoError(t, err)
	m.mode = modeDeleteConfirm
	m.pendingDeleteTarget = m.session.CurrentNode().ID()

	out := m.View()
	assert.Contains(t, out, "[y/N]")
	assert.Contains(t, out, "Child")
}

func TestView_FlashErrorAppearsInOutput(t *testing.T) {
	m := makeTestModel(t)
	m.width = 120
	m.height = 40
	m = m.flashErr("error message")
	out := m.View()
	assert.Contains(t, out, "✗")
	assert.Contains(t, out, "error message")
}

func TestView_FlashWarnAppearsInOutput(t *testing.T) {
	m := makeTestModel(t)
	m.width = 120
	m.height = 40
	m = m.flashWarn("warn message")
	out := m.View()
	assert.Contains(t, out, "⚠")
}

func TestView_PendingChatShowsThinkingIndicator(t *testing.T) {
	m := makeTestModel(t)
	m.width = 120
	m.height = 40
	m.pending.ChatToken = 5
	out := m.View()
	assert.Contains(t, out, "考え中")
}

func TestView_TreeContainsCurrentNodeTitle(t *testing.T) {
	m := makeTestModel(t)
	m.width = 120
	m.height = 40
	_, err := m.session.Dive("教師あり学習")
	require.NoError(t, err)
	m.treeCursor = m.session.CurrentNode().ID()
	out := m.View()
	assert.Contains(t, out, "教師あり学習")
}

func TestView_HelpModeShowsHelpStub(t *testing.T) {
	m := makeTestModel(t)
	m.width = 120
	m.height = 40
	m.mode = modeHelp
	out := m.View()
	// help.go の stub が "help (stub)" を返している
	assert.True(t, strings.Contains(out, "help"))
}

func TestView_ZeroSize_ReturnsEmpty(t *testing.T) {
	m := makeTestModel(t)
	// width/height = 0 (初期化前)
	assert.Equal(t, "", m.View())
}
