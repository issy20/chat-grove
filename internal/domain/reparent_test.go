package domain_test

import (
	"errors"
	"testing"
	"time"

	"github.com/issy20/chat-grove/internal/domain"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func newSessionForReparent(t *testing.T) *domain.Session {
	t.Helper()
	var counter domain.NodeID
	s, err := domain.NewSession(
		"Root",
		domain.WithClock(func() time.Time { return time.Date(2026, 1, 1, 0, 0, 0, 0, time.UTC) }),
		domain.WithIDGenerator(func() domain.NodeID { counter++; return counter }),
	)
	require.NoError(t, err)
	return s
}

func TestReparent_MovesNodeToNewParent(t *testing.T) {
	s := newSessionForReparent(t)
	_, _ = s.Dive("A")
	aID := s.CurrentNode().ID()
	_ = s.Up()
	_, _ = s.Dive("B")
	bID := s.CurrentNode().ID()

	require.NoError(t, s.Reparent(aID, bID))
	a, _ := s.FindByID(aID)
	assert.Equal(t, bID, a.ParentID())
	b, _ := s.FindByID(bID)
	assert.Contains(t, b.ChildrenIDs(), aID)
	root, _ := s.FindByID(s.Root().ID())
	assert.NotContains(t, root.ChildrenIDs(), aID)
}

func TestReparent_RootForbidden(t *testing.T) {
	s := newSessionForReparent(t)
	_, _ = s.Dive("A")
	aID := s.CurrentNode().ID()
	err := s.Reparent(s.Root().ID(), aID)
	assert.True(t, errors.Is(err, domain.ErrRootForbidden))
}

func TestReparent_SelfAsParent(t *testing.T) {
	s := newSessionForReparent(t)
	_, _ = s.Dive("A")
	aID := s.CurrentNode().ID()
	err := s.Reparent(aID, aID)
	assert.True(t, errors.Is(err, domain.ErrInvalidReparent))
}

func TestReparent_CycleIsRejected(t *testing.T) {
	s := newSessionForReparent(t)
	_, _ = s.Dive("A")
	aID := s.CurrentNode().ID()
	_, _ = s.Dive("B") // A の子
	bID := s.CurrentNode().ID()
	// A を B の子にしたらサイクル
	err := s.Reparent(aID, bID)
	assert.True(t, errors.Is(err, domain.ErrInvalidReparent))
}

func TestReparent_TargetNotFound(t *testing.T) {
	s := newSessionForReparent(t)
	_, _ = s.Dive("A")
	aID := s.CurrentNode().ID()
	err := s.Reparent(domain.NodeID(99), aID)
	var nfe *domain.NotFoundError
	assert.True(t, errors.As(err, &nfe))
}

func TestReparent_NewParentNotFound(t *testing.T) {
	s := newSessionForReparent(t)
	_, _ = s.Dive("A")
	aID := s.CurrentNode().ID()
	err := s.Reparent(aID, domain.NodeID(99))
	var nfe *domain.NotFoundError
	assert.True(t, errors.As(err, &nfe))
}

func TestReparent_AlreadyChildIsNoop(t *testing.T) {
	s := newSessionForReparent(t)
	_, _ = s.Dive("A")
	aID := s.CurrentNode().ID()
	_, _ = s.Dive("B")
	bID := s.CurrentNode().ID()
	// B は既に A の子
	err := s.Reparent(bID, aID)
	assert.NoError(t, err)
	a, _ := s.FindByID(aID)
	assert.Contains(t, a.ChildrenIDs(), bID)
}
