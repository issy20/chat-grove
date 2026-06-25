package tui

import (
	"context"
	"testing"

	"github.com/issy20/chat-grove/internal/cli"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// 静的型チェック: *Runner が cli.TUIRunner を満たすこと
var _ cli.TUIRunner = (*Runner)(nil)

func TestNewRunner_NoOptions_ReturnsError(t *testing.T) {
	r, err := NewRunner()
	assert.Nil(t, r)
	assert.Error(t, err)
}

func TestNewRunner_OnlyResolver_ReturnsError(t *testing.T) {
	r, err := NewRunner(WithResolver(fakeResolver{}))
	assert.Nil(t, r)
	assert.Error(t, err)
}

func TestNewRunner_MissingConfigManager_ReturnsError(t *testing.T) {
	repo := newTestRepo(t)
	r, err := NewRunner(
		WithResolver(fakeResolver{}),
		WithRepository(repo),
	)
	assert.Nil(t, r)
	assert.Error(t, err)
}

func TestNewRunner_MissingRepository_ReturnsError(t *testing.T) {
	mgr := newTestConfigManager(t)
	r, err := NewRunner(
		WithResolver(fakeResolver{}),
		WithConfigManager(mgr),
	)
	assert.Nil(t, r)
	assert.Error(t, err)
}

func TestNewRunner_AllRequiredOptions_Success(t *testing.T) {
	repo := newTestRepo(t)
	mgr := newTestConfigManager(t)
	r, err := NewRunner(
		WithResolver(fakeResolver{}),
		WithRepository(repo),
		WithConfigManager(mgr),
	)
	require.NoError(t, err)
	require.NotNil(t, r)
}

func TestSetupModel_ProviderNotSet_Error(t *testing.T) {
	r, err := NewRunner(
		WithResolver(fakeResolver{}),
		WithRepository(newTestRepo(t)),
		WithConfigManager(newTestConfigManager(t)),
	)
	require.NoError(t, err)

	_, err = r.setupModel(context.Background(), cli.RunOpts{IsNew: true})
	require.Error(t, err)
	assert.Contains(t, err.Error(), "provider が設定されていません")
}

func TestSetupModel_KeyNotSet_TranslatedError(t *testing.T) {
	mgr := newTestConfigManager(t)
	require.NoError(t, mgr.SetProvider("claude"))
	r, err := NewRunner(
		WithResolver(keyNotSetResolver{}),
		WithRepository(newTestRepo(t)),
		WithConfigManager(mgr),
	)
	require.NoError(t, err)

	_, err = r.setupModel(context.Background(), cli.RunOpts{IsNew: true})
	require.Error(t, err)
	assert.Contains(t, err.Error(), "apikey.claude")
}

func TestSetupModel_IsNewCreatesAndSavesSession(t *testing.T) {
	mgr := newTestConfigManager(t)
	require.NoError(t, mgr.SetProvider("claude"))
	{
		_, err := mgr.SetAPIKey("claude", "sk-ant-test-key")
		require.NoError(t, err)
	}
	repo := newTestRepo(t)
	r, err := NewRunner(
		WithResolver(stubOKResolver{}),
		WithRepository(repo),
		WithConfigManager(mgr),
	)
	require.NoError(t, err)

	m, err := r.setupModel(context.Background(), cli.RunOpts{IsNew: true})
	require.NoError(t, err)
	assert.Equal(t, "無題", m.session.Title())
	assert.NotEmpty(t, m.sessionID)

	// ディスクから読み戻せる
	loaded, err := repo.LoadSession(m.sessionID)
	require.NoError(t, err)
	assert.Equal(t, "無題", loaded.Title())
}

func TestSetupModel_OpenExistingSession(t *testing.T) {
	mgr := newTestConfigManager(t)
	require.NoError(t, mgr.SetProvider("claude"))
	{
		_, err := mgr.SetAPIKey("claude", "sk-ant-test-key")
		require.NoError(t, err)
	}
	repo := newTestRepo(t)

	// 既存セッションを保存しておく
	id, err := repo.NewSessionID()
	require.NoError(t, err)
	s := newDeterministicSession(t, "既存セッション")
	require.NoError(t, repo.SaveSession(id, s))

	r, err := NewRunner(
		WithResolver(stubOKResolver{}),
		WithRepository(repo),
		WithConfigManager(mgr),
	)
	require.NoError(t, err)

	m, err := r.setupModel(context.Background(), cli.RunOpts{IsNew: false, SessionID: id})
	require.NoError(t, err)
	assert.Equal(t, "既存セッション", m.session.Title())
	assert.Equal(t, id, m.sessionID)
}

func TestSetupModel_OpenNonExistent_Error(t *testing.T) {
	mgr := newTestConfigManager(t)
	require.NoError(t, mgr.SetProvider("claude"))
	{
		_, err := mgr.SetAPIKey("claude", "sk-ant-test-key")
		require.NoError(t, err)
	}
	r, err := NewRunner(
		WithResolver(stubOKResolver{}),
		WithRepository(newTestRepo(t)),
		WithConfigManager(mgr),
	)
	require.NoError(t, err)

	_, err = r.setupModel(context.Background(), cli.RunOpts{IsNew: false, SessionID: "non-existent"})
	assert.Error(t, err)
}
