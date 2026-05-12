package tui

import (
	"testing"

	tea "github.com/charmbracelet/bubbletea"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestUpdate_Delete_OnRoot_Flash(t *testing.T) {
	m := makeTestModel(t)
	m, _ = submitInput(t, m, "/delete")
	assert.Equal(t, modeNormal, m.mode)
	assert.Equal(t, flashError, m.flash.Level)
	assert.Contains(t, m.flash.Text, "ルート")
}

func TestUpdate_Delete_OnChild_EntersDeleteConfirm(t *testing.T) {
	m := makeTestModel(t)
	_, err := m.session.Dive("Child")
	require.NoError(t, err)

	m, _ = submitInput(t, m, "/delete")
	assert.Equal(t, modeDeleteConfirm, m.mode)
	assert.Equal(t, m.session.CurrentNode().ID(), m.pendingDeleteTarget)
}

func TestUpdate_DeleteConfirm_YExecutesDelete(t *testing.T) {
	m := makeTestModel(t)
	_, err := m.session.Dive("Child")
	require.NoError(t, err)
	childID := m.session.CurrentNode().ID()
	rootID := m.session.Root().ID()

	m, _ = submitInput(t, m, "/delete")
	require.Equal(t, modeDeleteConfirm, m.mode)

	m, _ = updateModel(t, m, tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune{'y'}})
	assert.Equal(t, modeNormal, m.mode)
	// ノードが消えていることを確認
	_, err = m.session.FindByID(childID)
	assert.Error(t, err)
	// current は root に移動
	assert.Equal(t, rootID, m.session.CurrentNode().ID())
	assert.Equal(t, rootID, m.treeCursor)
}

func TestUpdate_DeleteConfirm_NCancels(t *testing.T) {
	m := makeTestModel(t)
	_, err := m.session.Dive("Child")
	require.NoError(t, err)
	childID := m.session.CurrentNode().ID()

	m, _ = submitInput(t, m, "/delete")
	m, _ = updateModel(t, m, tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune{'n'}})

	assert.Equal(t, modeNormal, m.mode)
	_, err = m.session.FindByID(childID)
	assert.NoError(t, err, "Child should still exist after n cancel")
}

func TestUpdate_DeleteConfirm_EscCancels(t *testing.T) {
	m := makeTestModel(t)
	_, err := m.session.Dive("Child")
	require.NoError(t, err)
	childID := m.session.CurrentNode().ID()

	m, _ = submitInput(t, m, "/delete")
	m, _ = updateModel(t, m, tea.KeyMsg{Type: tea.KeyEsc})

	assert.Equal(t, modeNormal, m.mode)
	_, err = m.session.FindByID(childID)
	assert.NoError(t, err)
}

func TestUpdate_DeleteRecursive_EntersConfirmMode(t *testing.T) {
	m := makeTestModel(t)
	_, err := m.session.Dive("Parent")
	require.NoError(t, err)

	m, _ = submitInput(t, m, "/delete --recursive")
	assert.Equal(t, modeDeleteRecursiveConfirm, m.mode)
}

func TestUpdate_DeleteRecursive_YDeletesEntireSubtree(t *testing.T) {
	m := makeTestModel(t)
	_, err := m.session.Dive("Parent")
	require.NoError(t, err)
	parentID := m.session.CurrentNode().ID()
	_, err = m.session.Dive("Grandchild")
	require.NoError(t, err)
	gcID := m.session.CurrentNode().ID()
	_ = m.session.Up() // back to Parent

	m, _ = submitInput(t, m, "/delete --recursive")
	m, _ = updateModel(t, m, tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune{'y'}})

	_, err = m.session.FindByID(parentID)
	assert.Error(t, err)
	_, err = m.session.FindByID(gcID)
	assert.Error(t, err, "grandchild should also be deleted")
}
