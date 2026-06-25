package config

import (
	"errors"
	"testing"

	"github.com/issy20/chat-grove/internal/config/keychain"
	persistencefs "github.com/issy20/chat-grove/internal/persistence/fs"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// --- SetAPIKey ---

func TestSetAPIKey_KeychainSuccess(t *testing.T) {
	m, _, mk := newTestManager(t)
	out, err := m.SetAPIKey("openai", "sk-test-1234567890")
	require.NoError(t, err)
	assert.True(t, out.UsedKeychain)
	assert.False(t, out.FallbackUsed)
	assert.Empty(t, out.Reason)

	got, err := mk.Get("openai")
	require.NoError(t, err)
	assert.Equal(t, "sk-test-1234567890", got)

	// config.json には保存されていない
	assert.NotContains(t, m.Snapshot().APIKeys, "openai")
}

func TestSetAPIKey_KeychainFailureFallsBackToConfig(t *testing.T) {
	mem := persistencefs.NewMem()
	require.NoError(t, mem.MkdirAll("/chat-grove", 0o700))
	failingKC := &failingKeychain{setErr: errors.New("keychain backend down")}

	m, err := New(
		WithBaseDir("/chat-grove"),
		WithFS(mem),
		WithKeychain(failingKC),
	)
	require.NoError(t, err)

	out, err := m.SetAPIKey("openai", "sk-fallback-1234")
	require.NoError(t, err)
	assert.False(t, out.UsedKeychain)
	assert.True(t, out.FallbackUsed)
	assert.Contains(t, out.Reason, "keychain backend down")

	assert.Equal(t, "sk-fallback-1234", m.Snapshot().APIKeys["openai"])
}

func TestSetAPIKey_EmptyProvider(t *testing.T) {
	m, _, _ := newTestManager(t)
	_, err := m.SetAPIKey("", "k")
	require.Error(t, err)
	assert.True(t, errors.Is(err, ErrInvalidArgument))
}

func TestSetAPIKey_EmptyKey(t *testing.T) {
	m, _, _ := newTestManager(t)
	_, err := m.SetAPIKey("openai", "")
	require.Error(t, err)
	assert.True(t, errors.Is(err, ErrInvalidArgument))
}

func TestSetAPIKey_OverwriteSecondTime(t *testing.T) {
	m, _, mk := newTestManager(t)
	_, err := m.SetAPIKey("openai", "first")
	require.NoError(t, err)
	_, err = m.SetAPIKey("openai", "second")
	require.NoError(t, err)

	got, err := mk.Get("openai")
	require.NoError(t, err)
	assert.Equal(t, "second", got)
}

func TestSetAPIKey_FallbackSaveFailureReturnsError(t *testing.T) {
	mem := persistencefs.NewMem()
	require.NoError(t, mem.MkdirAll("/chat-grove", 0o700))
	failingKC := &failingKeychain{setErr: errors.New("keychain down")}

	m, err := New(
		WithBaseDir("/chat-grove"),
		WithFS(mem),
		WithKeychain(failingKC),
	)
	require.NoError(t, err)

	// fs を Rename 失敗版に切り替え
	m.fs = &failingRenameFS{FS: mem}
	_, err = m.SetAPIKey("openai", "fallback-key")
	require.Error(t, err)
	assert.True(t, errors.Is(err, ErrIO))
	// ロールバック確認
	assert.NotContains(t, m.Snapshot().APIKeys, "openai")
}

// --- GetAPIKey ---

func TestGetAPIKey_FromKeychain(t *testing.T) {
	m, _, mk := newTestManager(t)
	require.NoError(t, mk.Set("openai", "sk-from-keychain"))

	got, err := m.GetAPIKey("openai")
	require.NoError(t, err)
	assert.Equal(t, "sk-from-keychain", got)
}

func TestGetAPIKey_FromConfigFallback(t *testing.T) {
	mem := persistencefs.NewMem()
	require.NoError(t, mem.MkdirAll("/chat-grove", 0o700))
	require.NoError(t, mem.WriteFile("/chat-grove/config.json",
		[]byte(`{"version":1,"apiKeys":{"openai":"sk-fallback"}}`), 0o600))

	m, err := New(
		WithBaseDir("/chat-grove"),
		WithFS(mem),
		WithKeychain(keychain.NewMem()), // empty keychain
	)
	require.NoError(t, err)

	got, err := m.GetAPIKey("openai")
	require.NoError(t, err)
	assert.Equal(t, "sk-fallback", got)
}

func TestGetAPIKey_NeitherStoreReturnsKeyNotSet(t *testing.T) {
	m, _, _ := newTestManager(t)
	_, err := m.GetAPIKey("openai")
	require.Error(t, err)
	assert.True(t, errors.Is(err, ErrKeyNotSet))

	var knse *KeyNotSetError
	require.True(t, errors.As(err, &knse))
	assert.Equal(t, "openai", knse.Provider)
}

func TestGetAPIKey_EmptyProvider(t *testing.T) {
	m, _, _ := newTestManager(t)
	_, err := m.GetAPIKey("")
	require.Error(t, err)
	assert.True(t, errors.Is(err, ErrInvalidArgument))
}

func TestGetAPIKey_KeychainNonNotFoundErrorPropagates(t *testing.T) {
	mem := persistencefs.NewMem()
	require.NoError(t, mem.MkdirAll("/chat-grove", 0o700))
	failingKC := &failingKeychain{getErr: errors.New("keychain unavailable")}

	m, err := New(WithBaseDir("/chat-grove"), WithFS(mem), WithKeychain(failingKC))
	require.NoError(t, err)

	_, err = m.GetAPIKey("openai")
	require.Error(t, err)
	assert.Contains(t, err.Error(), "keychain unavailable")
}

// --- UnsetAPIKey ---

func TestUnsetAPIKey_RemovesFromBothStores(t *testing.T) {
	m, mem, mk := newTestManager(t)
	require.NoError(t, mk.Set("openai", "sk-key"))

	// config.json にも入れる (Set fallback でなく直接)
	m.cfg.APIKeys = map[string]string{"openai": "sk-fallback"}
	require.NoError(t, saveConfig(mem, "/chat-grove", m.cfg))

	require.NoError(t, m.UnsetAPIKey("openai"))

	_, err := mk.Get("openai")
	assert.True(t, errors.Is(err, keychain.ErrNotInKeychain))
	assert.NotContains(t, m.Snapshot().APIKeys, "openai")
}

func TestUnsetAPIKey_KeychainOnly(t *testing.T) {
	m, _, mk := newTestManager(t)
	require.NoError(t, mk.Set("openai", "sk-key"))

	require.NoError(t, m.UnsetAPIKey("openai"))

	_, err := mk.Get("openai")
	assert.True(t, errors.Is(err, keychain.ErrNotInKeychain))
}

func TestUnsetAPIKey_ConfigOnly(t *testing.T) {
	mem := persistencefs.NewMem()
	require.NoError(t, mem.MkdirAll("/chat-grove", 0o700))
	require.NoError(t, mem.WriteFile("/chat-grove/config.json",
		[]byte(`{"version":1,"apiKeys":{"openai":"sk-fallback"}}`), 0o600))

	m, err := New(WithBaseDir("/chat-grove"), WithFS(mem), WithKeychain(keychain.NewMem()))
	require.NoError(t, err)
	require.NoError(t, m.UnsetAPIKey("openai"))

	assert.NotContains(t, m.Snapshot().APIKeys, "openai")
}

func TestUnsetAPIKey_NeitherStoreIsIdempotent(t *testing.T) {
	m, _, _ := newTestManager(t)
	require.NoError(t, m.UnsetAPIKey("openai"))
}

func TestUnsetAPIKey_EmptyProvider(t *testing.T) {
	m, _, _ := newTestManager(t)
	err := m.UnsetAPIKey("")
	require.Error(t, err)
	assert.True(t, errors.Is(err, ErrInvalidArgument))
}

func TestUnsetAPIKey_SaveFailureRestoresEntry(t *testing.T) {
	mem := persistencefs.NewMem()
	require.NoError(t, mem.MkdirAll("/chat-grove", 0o700))
	require.NoError(t, mem.WriteFile("/chat-grove/config.json",
		[]byte(`{"version":1,"apiKeys":{"openai":"sk-fallback"}}`), 0o600))

	m, err := New(WithBaseDir("/chat-grove"), WithFS(mem), WithKeychain(keychain.NewMem()))
	require.NoError(t, err)

	m.fs = &failingRenameFS{FS: mem}
	err = m.UnsetAPIKey("openai")
	require.Error(t, err)
	assert.Equal(t, "sk-fallback", m.Snapshot().APIKeys["openai"], "entry should be restored on save failure")
}

func TestUnsetAPIKey_KeychainDeleteErrorPropagates(t *testing.T) {
	mem := persistencefs.NewMem()
	require.NoError(t, mem.MkdirAll("/chat-grove", 0o700))
	failingKC := &failingKeychain{deleteErr: errors.New("delete failure")}

	m, err := New(WithBaseDir("/chat-grove"), WithFS(mem), WithKeychain(failingKC))
	require.NoError(t, err)

	err = m.UnsetAPIKey("openai")
	require.Error(t, err)
	assert.Contains(t, err.Error(), "delete failure")
}

// --- helpers ---

// failingKeychain は keychain.Keychain interface のスタブ。
// 各操作で指定したエラーを返す。getErr が nil なら ErrNotInKeychain を返す。
type failingKeychain struct {
	getErr    error
	setErr    error
	deleteErr error
}

func (f *failingKeychain) Get(_ string) (string, error) {
	if f.getErr != nil {
		return "", f.getErr
	}
	return "", keychain.ErrNotInKeychain
}

func (f *failingKeychain) Set(_, _ string) error    { return f.setErr }
func (f *failingKeychain) Delete(_ string) error    { return f.deleteErr }

// compile-time check
var _ keychain.Keychain = (*failingKeychain)(nil)
