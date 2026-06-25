package config

import (
	"context"
	"errors"
	"os"
	"reflect"
	"testing"

	"github.com/issy20/chat-grove/internal/config/keychain"
	persistencefs "github.com/issy20/chat-grove/internal/persistence/fs"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// newTestManager は memfs + memkc を注入した Manager を生成する共通ヘルパ。
func newTestManager(t *testing.T) (*Manager, persistencefs.FS, keychain.Keychain) {
	t.Helper()
	mem := persistencefs.NewMem()
	mk := keychain.NewMem()
	m, err := New(
		WithBaseDir("/chat-grove"),
		WithFS(mem),
		WithKeychain(mk),
	)
	require.NoError(t, err)
	return m, mem, mk
}

// --- New() ---

func TestNew_CreatesBaseDir(t *testing.T) {
	mem := persistencefs.NewMem()
	m, err := New(
		WithBaseDir("/chat-grove"),
		WithFS(mem),
		WithKeychain(keychain.NewMem()),
	)
	require.NoError(t, err)
	require.NotNil(t, m)

	// baseDir が MkdirAll されているはず
	info, err := mem.Stat("/chat-grove")
	require.NoError(t, err)
	assert.True(t, info.IsDir())
}

func TestNew_WhenConfigMissing_LoadsDefaults(t *testing.T) {
	m, _, _ := newTestManager(t)
	snap := m.Snapshot()

	def := defaultConfig()
	assert.Equal(t, def.Version, snap.Version)
	assert.Equal(t, def.Session, snap.Session)
	assert.Equal(t, def.Update, snap.Update)
	assert.Equal(t, def.Summary, snap.Summary)
	assert.Empty(t, snap.Provider)
}

func TestNew_LoadsExistingConfig(t *testing.T) {
	mem := persistencefs.NewMem()
	require.NoError(t, mem.MkdirAll("/chat-grove", 0o700))
	require.NoError(t, mem.WriteFile("/chat-grove/config.json",
		[]byte(`{"version":1,"provider":"claude"}`), 0o600))

	m, err := New(
		WithBaseDir("/chat-grove"),
		WithFS(mem),
		WithKeychain(keychain.NewMem()),
	)
	require.NoError(t, err)
	assert.Equal(t, "claude", m.GetProvider())
}

func TestNew_CorruptedConfig_ReturnsErrCorrupted(t *testing.T) {
	mem := persistencefs.NewMem()
	require.NoError(t, mem.MkdirAll("/chat-grove", 0o700))
	require.NoError(t, mem.WriteFile("/chat-grove/config.json",
		[]byte("{not valid"), 0o600))

	_, err := New(
		WithBaseDir("/chat-grove"),
		WithFS(mem),
		WithKeychain(keychain.NewMem()),
	)
	require.Error(t, err)
	assert.True(t, errors.Is(err, ErrCorrupted))
}

func TestNew_BaseDirResolutionFailure_ReturnsError(t *testing.T) {
	// 全ての関連 env を空にして resolveDefaultBaseDir を失敗させる。
	t.Setenv("CHATGROVE_HOME", "")
	t.Setenv("XDG_CONFIG_HOME", "")
	t.Setenv("HOME", "")
	t.Setenv("APPDATA", "")

	_, err := New(
		WithFS(persistencefs.NewMem()),
		WithKeychain(keychain.NewMem()),
	)
	require.Error(t, err)
	assert.True(t, errors.Is(err, errNoBaseDir))
}

func TestNew_MkdirAllFailure_WrapsErrIO(t *testing.T) {
	failing := &failingMkdirFS{FS: persistencefs.NewMem()}

	_, err := New(
		WithBaseDir("/chat-grove"),
		WithFS(failing),
		WithKeychain(keychain.NewMem()),
	)
	require.Error(t, err)
	assert.True(t, errors.Is(err, ErrIO))
}

// --- Snapshot ---

func TestSnapshot_DeepCopiesMaps(t *testing.T) {
	mem := persistencefs.NewMem()
	require.NoError(t, mem.MkdirAll("/chat-grove", 0o700))
	require.NoError(t, mem.WriteFile("/chat-grove/config.json", []byte(`{
	  "version": 1,
	  "providers": {"groq": {"type": "openai-compat", "model": "llama-3.3"}},
	  "apiKeys": {"openai": "sk-fallback"}
	}`), 0o600))

	m, err := New(
		WithBaseDir("/chat-grove"),
		WithFS(mem),
		WithKeychain(keychain.NewMem()),
	)
	require.NoError(t, err)

	s1 := m.Snapshot()
	require.NotNil(t, s1.Providers)
	require.NotNil(t, s1.APIKeys)

	// snapshot を mutate
	s1.Providers["groq"] = ProviderConfig{Type: "MUTATED"}
	s1.APIKeys["openai"] = "MUTATED"
	s1.Provider = "MUTATED"

	// 内部状態が影響を受けないこと
	s2 := m.Snapshot()
	assert.Equal(t, "openai-compat", s2.Providers["groq"].Type)
	assert.Equal(t, "sk-fallback", s2.APIKeys["openai"])
	assert.Empty(t, s2.Provider)
}

func TestSnapshot_NilMapsRemainNil(t *testing.T) {
	m, _, _ := newTestManager(t)
	snap := m.Snapshot()
	assert.Nil(t, snap.Providers, "nil maps should not become non-nil empty maps")
	assert.Nil(t, snap.APIKeys)
}

// --- GetProvider ---

func TestGetProvider_EmptyByDefault(t *testing.T) {
	m, _, _ := newTestManager(t)
	assert.Equal(t, "", m.GetProvider())
}

// --- Verifier interface (compile-time check) ---

func TestVerifierInterface_HasOnlyVerifyMethod(t *testing.T) {
	// reflect でメソッドセットが Verify(ctx, provider, key) error のみであることを確認
	v := reflect.TypeOf((*Verifier)(nil)).Elem()
	require.Equal(t, 1, v.NumMethod(), "Verifier should expose exactly one method")

	m := v.Method(0)
	assert.Equal(t, "Verify", m.Name)
	assert.Equal(t, 3, m.Type.NumIn(), "Verify should take ctx, provider, apiKey")
	assert.Equal(t, 1, m.Type.NumOut())

	// シグネチャが context.Context, string, string -> error であることを確認
	ctxT := reflect.TypeOf((*context.Context)(nil)).Elem()
	strT := reflect.TypeOf("")
	errT := reflect.TypeOf((*error)(nil)).Elem()
	assert.True(t, m.Type.In(0).Implements(ctxT))
	assert.Equal(t, strT, m.Type.In(1))
	assert.Equal(t, strT, m.Type.In(2))
	assert.Equal(t, errT, m.Type.Out(0))
}

// --- helpers ---

// failingMkdirFS は MkdirAll を常に失敗させる FS デコレータ。
type failingMkdirFS struct {
	persistencefs.FS
}

func (failingMkdirFS) MkdirAll(_ string, _ os.FileMode) error { return errors.New("mkdir failed") }
