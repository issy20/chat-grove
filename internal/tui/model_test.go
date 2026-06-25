package tui

import (
	"context"
	"testing"
	"time"

	"github.com/issy20/chat-grove/internal/domain"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestNewModel_DefaultsAreSet(t *testing.T) {
	mgr := newTestConfigManager(t)
	repo := newTestRepo(t)
	s := newDeterministicSession(t, "ML")
	clk := func() time.Time { return time.Date(2026, 1, 2, 0, 0, 0, 0, time.UTC) }
	var counter domain.NodeID
	idg := domain.IDGenerator(func() domain.NodeID { counter++; return counter })

	m := newModel(context.Background(), nil, repo, mgr, clk, idg, s, "sess-1", "claude-sonnet-4-6")

	assert.Equal(t, focusInput, m.focus)
	assert.Equal(t, modeNormal, m.mode)
	assert.Equal(t, s.Root().ID(), m.treeCursor)
	assert.Same(t, s, m.session)
	assert.Equal(t, "sess-1", m.sessionID)
	assert.Equal(t, "claude-sonnet-4-6", m.modelName)
	assert.NotNil(t, m.pending.SummaryTokens)
	assert.Equal(t, flashNone, m.flash.Level)
	assert.Equal(t, "", m.flash.Text)
}

func TestNewModel_InitReturnsCmd(t *testing.T) {
	mgr := newTestConfigManager(t)
	repo := newTestRepo(t)
	s := newDeterministicSession(t, "ML")
	m := newModel(context.Background(), nil, repo, mgr, time.Now, nil, s, "sess-1", "")
	cmd := m.Init()
	require.NotNil(t, cmd)
}

func TestNewModel_ViewReturnsNonEmpty(t *testing.T) {
	mgr := newTestConfigManager(t)
	repo := newTestRepo(t)
	s := newDeterministicSession(t, "ML")
	m := newModel(context.Background(), nil, repo, mgr, time.Now, nil, s, "sess-1", "")
	// width/height がゼロでない状態で View を呼ぶ
	m.width = 120
	m.height = 40
	out := m.View()
	assert.NotEmpty(t, out)
}
