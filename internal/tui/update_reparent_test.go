package tui

import (
	"strconv"
	"testing"

	tea "github.com/charmbracelet/bubbletea"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestUpdate_Reparent_SuccessByID(t *testing.T) {
	m := makeTestModel(t)
	_, err := m.session.Dive("A")
	require.NoError(t, err)
	aID := m.session.CurrentNode().ID()
	require.NoError(t, m.session.Up())
	_, err = m.session.Dive("B")
	require.NoError(t, err)
	bID := m.session.CurrentNode().ID()

	// treeCursor を B に合わせて、新親 = A を指定
	m.focus = focusTree
	m.treeCursor = bID
	m, _ = updateModel(t, m, keyRune('r'))
	require.Equal(t, modeReparent, m.mode)

	m.input.SetValue(strconv.Itoa(int(aID)))
	m, _ = updateModel(t, m, tea.KeyMsg{Type: tea.KeyEnter})

	assert.Equal(t, modeNormal, m.mode)
	b, _ := m.session.FindByID(bID)
	assert.Equal(t, aID, b.ParentID())
}

func TestUpdate_Reparent_SuccessByTitle(t *testing.T) {
	m := makeTestModel(t)
	_, err := m.session.Dive("A")
	require.NoError(t, err)
	aID := m.session.CurrentNode().ID()
	require.NoError(t, m.session.Up())
	_, err = m.session.Dive("B")
	require.NoError(t, err)
	bID := m.session.CurrentNode().ID()

	m.focus = focusTree
	m.treeCursor = bID
	m, _ = updateModel(t, m, keyRune('r'))
	m.input.SetValue("A")
	m, _ = updateModel(t, m, tea.KeyMsg{Type: tea.KeyEnter})

	b, _ := m.session.FindByID(bID)
	assert.Equal(t, aID, b.ParentID())
}

func TestUpdate_Reparent_TitleNotFound_Flash(t *testing.T) {
	m := makeTestModel(t)
	_, err := m.session.Dive("Child")
	require.NoError(t, err)
	cID := m.session.CurrentNode().ID()

	m.focus = focusTree
	m.treeCursor = cID
	m, _ = updateModel(t, m, keyRune('r'))
	m.input.SetValue("存在しない")
	m, _ = updateModel(t, m, tea.KeyMsg{Type: tea.KeyEnter})

	assert.Equal(t, modeNormal, m.mode)
	assert.Equal(t, flashError, m.flash.Level)
}

func TestUpdate_Reparent_CycleRejected_Flash(t *testing.T) {
	m := makeTestModel(t)
	_, err := m.session.Dive("A")
	require.NoError(t, err)
	aID := m.session.CurrentNode().ID()
	_, err = m.session.Dive("B")
	require.NoError(t, err)
	bID := m.session.CurrentNode().ID()
	// A を B (A の子) の子にしようとする → サイクル
	m.focus = focusTree
	m.treeCursor = aID
	m, _ = updateModel(t, m, keyRune('r'))
	m.input.SetValue(strconv.Itoa(int(bID)))
	m, _ = updateModel(t, m, tea.KeyMsg{Type: tea.KeyEnter})

	assert.Equal(t, modeNormal, m.mode)
	assert.Equal(t, flashError, m.flash.Level)
	a, _ := m.session.FindByID(aID)
	assert.Equal(t, m.session.Root().ID(), a.ParentID(), "A の親は変更されない")
}

func TestUpdate_Reparent_EscCancels(t *testing.T) {
	m := makeTestModel(t)
	_, err := m.session.Dive("Child")
	require.NoError(t, err)
	cID := m.session.CurrentNode().ID()

	m.focus = focusTree
	m.treeCursor = cID
	m, _ = updateModel(t, m, keyRune('r'))
	m.input.SetValue("foo")
	m, _ = updateModel(t, m, tea.KeyMsg{Type: tea.KeyEsc})

	assert.Equal(t, modeNormal, m.mode)
	c, _ := m.session.FindByID(cID)
	assert.Equal(t, m.session.Root().ID(), c.ParentID())
}
