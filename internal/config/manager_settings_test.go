package config

import (
	"errors"
	"os"
	"testing"

	"github.com/issy20/chat-grove/internal/config/keychain"
	persistencefs "github.com/issy20/chat-grove/internal/persistence/fs"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// --- SetProvider ---

func TestSetProvider_PersistsAndReflectsInSnapshot(t *testing.T) {
	m, mem, _ := newTestManager(t)
	require.NoError(t, m.SetProvider("claude"))

	assert.Equal(t, "claude", m.GetProvider())

	// 別 Manager で読み戻して永続化されていることを確認
	m2, err := New(WithBaseDir("/chat-grove"), WithFS(mem), WithKeychain(keychain.NewMem()))
	require.NoError(t, err)
	assert.Equal(t, "claude", m2.GetProvider())
}

func TestSetProvider_EmptyReturnsErrInvalidArgument(t *testing.T) {
	m, _, _ := newTestManager(t)
	err := m.SetProvider("")
	require.Error(t, err)
	assert.True(t, errors.Is(err, ErrInvalidArgument),
		"expected ErrInvalidArgument for empty name, got: %v", err)
	assert.Empty(t, m.GetProvider(), "Provider should remain unchanged")
}

func TestSetProvider_InvalidCharsReturnsInvalidProviderError(t *testing.T) {
	m, _, _ := newTestManager(t)
	err := m.SetProvider("../../etc")
	require.Error(t, err)
	assert.True(t, errors.Is(err, ErrInvalidProvider))

	var ipe *InvalidProviderError
	assert.True(t, errors.As(err, &ipe))
	assert.Empty(t, m.GetProvider())
}

func TestSetProvider_SaveFailureRollsBack(t *testing.T) {
	mem := persistencefs.NewMem()
	require.NoError(t, mem.MkdirAll("/chat-grove", 0o700))

	m, err := New(
		WithBaseDir("/chat-grove"),
		WithFS(mem),
		WithKeychain(keychain.NewMem()),
	)
	require.NoError(t, err)
	require.NoError(t, m.SetProvider("openai")) // 初期値設定

	// 以後の save を失敗させる
	m.fs = &failingRenameFS{FS: mem}

	err = m.SetProvider("claude")
	require.Error(t, err)
	assert.True(t, errors.Is(err, ErrIO))
	assert.Equal(t, "openai", m.GetProvider(), "Provider should roll back on save failure")
}

// --- SetProviderConfig ---

func TestSetProviderConfig_AddsToProviders(t *testing.T) {
	m, _, _ := newTestManager(t)
	pc := ProviderConfig{Type: "openai-compat", Endpoint: "https://api.groq.com/openai/v1", Model: "llama-3.3"}

	require.NoError(t, m.SetProviderConfig("groq", pc))

	snap := m.Snapshot()
	require.NotNil(t, snap.Providers)
	assert.Equal(t, pc, snap.Providers["groq"])
}

func TestSetProviderConfig_OverwritesExisting(t *testing.T) {
	m, _, _ := newTestManager(t)
	first := ProviderConfig{Type: "openai-compat", Model: "llama-3.3"}
	second := ProviderConfig{Type: "openai-compat", Model: "llama-3.4"}
	require.NoError(t, m.SetProviderConfig("groq", first))
	require.NoError(t, m.SetProviderConfig("groq", second))

	assert.Equal(t, "llama-3.4", m.Snapshot().Providers["groq"].Model)
}

func TestSetProviderConfig_InvalidTypeReturnsErrInvalidArgument(t *testing.T) {
	m, _, _ := newTestManager(t)
	pc := ProviderConfig{Type: "anthropic-native"}
	err := m.SetProviderConfig("groq", pc)
	require.Error(t, err)
	assert.True(t, errors.Is(err, ErrInvalidArgument))
	assert.Empty(t, m.Snapshot().Providers)
}

func TestSetProviderConfig_EmptyNameReturnsErrInvalidArgument(t *testing.T) {
	m, _, _ := newTestManager(t)
	err := m.SetProviderConfig("", ProviderConfig{Type: "openai-compat"})
	require.Error(t, err)
	assert.True(t, errors.Is(err, ErrInvalidArgument))
}

func TestSetProviderConfig_InvalidNameReturnsInvalidProviderError(t *testing.T) {
	m, _, _ := newTestManager(t)
	err := m.SetProviderConfig("../bad", ProviderConfig{Type: "openai-compat"})
	require.Error(t, err)
	assert.True(t, errors.Is(err, ErrInvalidProvider))
}

func TestSetProviderConfig_SaveFailureRollsBack_NewKey(t *testing.T) {
	m, mem, _ := newTestManager(t)
	m.fs = &failingRenameFS{FS: mem}

	err := m.SetProviderConfig("groq", ProviderConfig{Type: "openai-compat"})
	require.Error(t, err)
	assert.True(t, errors.Is(err, ErrIO))
	_, exists := m.Snapshot().Providers["groq"]
	assert.False(t, exists, "new key should be removed on rollback")
}

func TestSetProviderConfig_SaveFailureRollsBack_ExistingKey(t *testing.T) {
	m, mem, _ := newTestManager(t)
	first := ProviderConfig{Type: "openai-compat", Model: "old"}
	require.NoError(t, m.SetProviderConfig("groq", first))

	m.fs = &failingRenameFS{FS: mem}
	err := m.SetProviderConfig("groq", ProviderConfig{Type: "openai-compat", Model: "new"})
	require.Error(t, err)
	assert.Equal(t, first, m.Snapshot().Providers["groq"], "existing entry should be restored")
}

// --- UnsetProviderConfig ---

func TestUnsetProviderConfig_RemovesEntry(t *testing.T) {
	m, _, _ := newTestManager(t)
	require.NoError(t, m.SetProviderConfig("groq", ProviderConfig{Type: "openai-compat"}))
	require.NoError(t, m.UnsetProviderConfig("groq"))

	_, exists := m.Snapshot().Providers["groq"]
	assert.False(t, exists)
}

func TestUnsetProviderConfig_MissingIsIdempotent(t *testing.T) {
	m, mem, _ := newTestManager(t)
	require.NoError(t, m.UnsetProviderConfig("never-set"))

	// 保存も走っているはず (config.json が作成されている)
	_, err := mem.Stat("/chat-grove/config.json")
	require.NoError(t, err)
}

func TestUnsetProviderConfig_EmptyNameReturnsErrInvalidArgument(t *testing.T) {
	m, _, _ := newTestManager(t)
	err := m.UnsetProviderConfig("")
	require.Error(t, err)
	assert.True(t, errors.Is(err, ErrInvalidArgument))
}

func TestUnsetProviderConfig_SaveFailureRestoresEntry(t *testing.T) {
	m, mem, _ := newTestManager(t)
	pc := ProviderConfig{Type: "openai-compat", Model: "x"}
	require.NoError(t, m.SetProviderConfig("groq", pc))

	m.fs = &failingRenameFS{FS: mem}
	err := m.UnsetProviderConfig("groq")
	require.Error(t, err)
	assert.Equal(t, pc, m.Snapshot().Providers["groq"], "entry should be restored on save failure")
}

// --- SetSummaryAuto ---

func TestSetSummaryAuto_TogglesAndPersists(t *testing.T) {
	m, mem, _ := newTestManager(t)
	require.True(t, m.Snapshot().Summary.Auto, "default is true")

	require.NoError(t, m.SetSummaryAuto(false))
	assert.False(t, m.Snapshot().Summary.Auto)

	// 永続化確認
	m2, err := New(WithBaseDir("/chat-grove"), WithFS(mem), WithKeychain(keychain.NewMem()))
	require.NoError(t, err)
	assert.False(t, m2.Snapshot().Summary.Auto)
}

func TestSetSummaryAuto_SaveFailureRollsBack(t *testing.T) {
	m, mem, _ := newTestManager(t)
	m.fs = &failingRenameFS{FS: mem}
	err := m.SetSummaryAuto(false)
	require.Error(t, err)
	assert.True(t, m.Snapshot().Summary.Auto, "should remain true after save failure")
}

// 確認: failingMkdirFS / failingRenameFS が persistence/fs.FS を満たすことの compile-time check
var (
	_ persistencefs.FS = (*failingRenameFS)(nil)
	_ persistencefs.FS = (*failingMkdirFS)(nil)
	_ os.FileMode      = 0
)
