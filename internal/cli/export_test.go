package cli

import (
	"bytes"
	"testing"

	"github.com/issy20/chat-grove/internal/domain"
	"github.com/issy20/chat-grove/internal/persistence"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func runExport(t *testing.T, repo persistence.Repository, args ...string) (stdout, stderr string, err error) {
	t.Helper()
	var so, se bytes.Buffer
	cmd := NewRootCmd(WithStdout(&so), WithStderr(&se), WithRepository(repo))
	cmd.SetArgs(append([]string{"export"}, args...))
	err = cmd.Execute()
	return so.String(), se.String(), err
}

func TestExport_OutputsMarkdown(t *testing.T) {
	repo, _ := newTestRepo(t)
	id, err := repo.NewSessionID()
	require.NoError(t, err)
	s, err := domain.NewSession("機械学習")
	require.NoError(t, err)
	require.NoError(t, s.Root().AppendMessage(domain.RoleUser, "ML とは？"))
	require.NoError(t, s.Root().AppendMessage(domain.RoleAssistant, "機械学習は..."))
	require.NoError(t, repo.SaveSession(id, s))

	stdout, _, err := runExport(t, repo, id)
	require.NoError(t, err)
	assert.Contains(t, stdout, "# 機械学習")
	assert.Contains(t, stdout, "**you**: ML とは？")
	assert.Contains(t, stdout, "**ai**: 機械学習は...")
}

func TestExport_NoLogFlag_OmitsMessages(t *testing.T) {
	repo, _ := newTestRepo(t)
	id, err := repo.NewSessionID()
	require.NoError(t, err)
	s, err := domain.NewSession("ML")
	require.NoError(t, err)
	require.NoError(t, s.Root().AppendMessage(domain.RoleUser, "u"))
	require.NoError(t, s.Root().AppendMessage(domain.RoleAssistant, "a"))
	s.Root().SetSummary("要約テキスト")
	require.NoError(t, repo.SaveSession(id, s))

	stdout, _, err := runExport(t, repo, id, "--no-log")
	require.NoError(t, err)
	assert.Contains(t, stdout, "# ML")
	assert.Contains(t, stdout, "> 要約テキスト")
	assert.NotContains(t, stdout, "**you**")
	assert.NotContains(t, stdout, "**ai**")
}

func TestExport_NotFound(t *testing.T) {
	repo, _ := newTestRepo(t)
	_, stderr, err := runExport(t, repo, "2026-01-01_99999999")
	require.Error(t, err)
	assert.Contains(t, stderr, "✗")
}

func TestExport_MissingArg(t *testing.T) {
	repo, _ := newTestRepo(t)
	_, _, err := runExport(t, repo)
	require.Error(t, err)
}

func TestExport_NoRepository(t *testing.T) {
	var so, se bytes.Buffer
	cmd := NewRootCmd(WithStdout(&so), WithStderr(&se))
	cmd.SetArgs([]string{"export", "any-id"})
	require.Error(t, cmd.Execute())
}
