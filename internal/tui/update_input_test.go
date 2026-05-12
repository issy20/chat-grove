package tui

import (
	"strings"
	"testing"

	tea "github.com/charmbracelet/bubbletea"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// submitInput はモデルの input.Value() に s をセットし、Enter を送る。
func submitInput(t *testing.T, m Model, s string) (Model, tea.Cmd) {
	t.Helper()
	m.input.SetValue(s)
	return updateModel(t, m, tea.KeyMsg{Type: tea.KeyEnter})
}

func TestUpdate_Input_DiveSucceeds(t *testing.T) {
	m := makeTestModel(t)
	m, _ = submitInput(t, m, "/dive 線形回帰")
	assert.Equal(t, "線形回帰", m.session.CurrentNode().Title())
	assert.Equal(t, "", m.input.Value())
}

func TestUpdate_Input_BranchOnRoot_Flash(t *testing.T) {
	m := makeTestModel(t)
	m, _ = submitInput(t, m, "/branch foo")
	assert.Equal(t, flashError, m.flash.Level)
	assert.Contains(t, m.flash.Text, "ルート")
}

func TestUpdate_Input_UpOnRoot_Flash(t *testing.T) {
	m := makeTestModel(t)
	m, _ = submitInput(t, m, "/up")
	assert.Equal(t, flashError, m.flash.Level)
	assert.Contains(t, strings.ToLower(m.flash.Text), "ルート")
}

func TestUpdate_Input_RootGoesBackToRoot(t *testing.T) {
	m := makeTestModel(t)
	_, err := m.session.Dive("Child")
	require.NoError(t, err)
	require.Equal(t, "Child", m.session.CurrentNode().Title())

	m, _ = submitInput(t, m, "/root")
	assert.Equal(t, m.session.Root().ID(), m.session.CurrentNode().ID())
}

func TestUpdate_Input_GotoNotFound_FlashWithSuggestions(t *testing.T) {
	m := makeTestModel(t)
	_, _ = m.session.Dive("Child")
	_ = m.session.Up()

	m, _ = submitInput(t, m, "/goto 存在しない")
	assert.Equal(t, flashError, m.flash.Level)
	assert.Contains(t, m.flash.Text, "候補")
}

func TestUpdate_Input_RenameUpdatesCurrentTitle(t *testing.T) {
	m := makeTestModel(t)
	m, _ = submitInput(t, m, "/rename 新タイトル")
	assert.Equal(t, "新タイトル", m.session.CurrentNode().Title())
}

func TestUpdate_Input_DiveWithoutArg_Flash(t *testing.T) {
	m := makeTestModel(t)
	m, _ = submitInput(t, m, "/dive")
	assert.Equal(t, flashError, m.flash.Level)
	assert.Contains(t, m.flash.Text, "argument")
}

func TestUpdate_Input_UnknownCommand_Flash(t *testing.T) {
	m := makeTestModel(t)
	m, _ = submitInput(t, m, "/foo")
	assert.Equal(t, flashError, m.flash.Level)
	assert.Contains(t, m.flash.Text, "/foo")
}

func TestUpdate_Input_GotoByID(t *testing.T) {
	m := makeTestModel(t)
	_, _ = m.session.Dive("Child")
	childID := m.session.CurrentNode().ID()
	_ = m.session.Up()
	require.Equal(t, m.session.Root().ID(), m.session.CurrentNode().ID())

	m, _ = submitInput(t, m, "/goto 1")
	// id=1 は root のはず
	assert.Equal(t, m.session.Root().ID(), m.session.CurrentNode().ID())

	// title で goto
	m, _ = submitInput(t, m, "/goto Child")
	assert.Equal(t, childID, m.session.CurrentNode().ID())
}

func TestUpdate_Input_PlainText_WithoutProvider_FlashErr(t *testing.T) {
	m := makeTestModel(t)
	// provider が nil なので chat 送信は flash error で拒否される設計
	m, _ = submitInput(t, m, "こんにちは")
	msgs := m.session.CurrentNode().Messages()
	assert.Len(t, msgs, 0, "user message は応答受信まで append されない (provider nil なら append 自体せず)")
	assert.Equal(t, "", m.input.Value())
	assert.Equal(t, flashError, m.flash.Level)
}
