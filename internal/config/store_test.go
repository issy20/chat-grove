package config

import (
	"errors"
	"os"
	"path/filepath"
	"testing"

	persistencefs "github.com/issy20/chat-grove/internal/persistence/fs"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// --- configJSONPath ---

func TestConfigJSONPath(t *testing.T) {
	got := configJSONPath("/chat-grove/data")
	assert.Equal(t, filepath.Join("/chat-grove/data", "config.json"), got)
}

// --- loadConfig ---

func TestLoadConfig_FileMissing_ReturnsDefault(t *testing.T) {
	mem := persistencefs.NewMem()
	require.NoError(t, mem.MkdirAll("/chat-grove", 0o700))

	got, err := loadConfig(mem, "/chat-grove")
	require.NoError(t, err)
	assert.Equal(t, defaultConfig(), got)
}

func TestLoadConfig_FullJSON_ParsesAsIs(t *testing.T) {
	mem := persistencefs.NewMem()
	require.NoError(t, mem.MkdirAll("/chat-grove", 0o700))

	const data = `{
  "version": 1,
  "provider": "claude",
  "providers": {"groq": {"type": "openai-compat", "endpoint": "https://api.groq.com/openai/v1", "model": "llama-3.3"}},
  "session": {"maxSessions": 50, "autoDeleteAfterDays": 14},
  "update": {"notify": false, "interval": "12h"},
  "summary": {"auto": false},
  "apiKeys": {"openai": "sk-fallback"}
}`
	require.NoError(t, mem.WriteFile("/chat-grove/config.json", []byte(data), 0o600))

	got, err := loadConfig(mem, "/chat-grove")
	require.NoError(t, err)

	assert.Equal(t, 1, got.Version)
	assert.Equal(t, "claude", got.Provider)
	assert.Equal(t, "openai-compat", got.Providers["groq"].Type)
	assert.Equal(t, "llama-3.3", got.Providers["groq"].Model)
	assert.Equal(t, 50, got.Session.MaxSessions)
	assert.Equal(t, 14, got.Session.AutoDeleteAfterDays)
	assert.False(t, got.Update.Notify)
	assert.Equal(t, "12h", got.Update.Interval)
	assert.False(t, got.Summary.Auto)
	assert.Equal(t, "sk-fallback", got.APIKeys["openai"])
}

func TestLoadConfig_PartialJSON_MergesDefaults(t *testing.T) {
	// version + provider のみ。Session/Update/Summary はデフォルトで埋まること。
	mem := persistencefs.NewMem()
	require.NoError(t, mem.MkdirAll("/chat-grove", 0o700))

	const data = `{"version": 1, "provider": "claude"}`
	require.NoError(t, mem.WriteFile("/chat-grove/config.json", []byte(data), 0o600))

	got, err := loadConfig(mem, "/chat-grove")
	require.NoError(t, err)

	def := defaultConfig()
	assert.Equal(t, "claude", got.Provider, "explicit field preserved")
	assert.Equal(t, def.Session, got.Session, "Session filled from defaults")
	assert.Equal(t, def.Update, got.Update, "Update filled from defaults")
	assert.Equal(t, def.Summary, got.Summary, "Summary filled from defaults")
	assert.Nil(t, got.APIKeys, "missing maps stay nil")
}

func TestLoadConfig_PartialJSON_PreservesExplicitFalse(t *testing.T) {
	// Update.Notify=false, Summary.Auto=false が明示指定されたら、デフォルトの true で
	// 上書きされてはならない。
	mem := persistencefs.NewMem()
	require.NoError(t, mem.MkdirAll("/chat-grove", 0o700))

	const data = `{"version": 1, "update": {"notify": false}, "summary": {"auto": false}}`
	require.NoError(t, mem.WriteFile("/chat-grove/config.json", []byte(data), 0o600))

	got, err := loadConfig(mem, "/chat-grove")
	require.NoError(t, err)

	assert.False(t, got.Update.Notify, "explicit notify=false preserved")
	assert.False(t, got.Summary.Auto, "explicit auto=false preserved")
	// interval は未指定なのでデフォルトで埋まる
	assert.Equal(t, "24h", got.Update.Interval)
}

func TestLoadConfig_CorruptedJSON_ReturnsErrCorrupted(t *testing.T) {
	mem := persistencefs.NewMem()
	require.NoError(t, mem.MkdirAll("/chat-grove", 0o700))
	require.NoError(t, mem.WriteFile("/chat-grove/config.json", []byte("{not valid json"), 0o600))

	_, err := loadConfig(mem, "/chat-grove")
	require.Error(t, err)
	assert.True(t, errors.Is(err, ErrCorrupted), "expected wrap of ErrCorrupted, got: %v", err)

	var ce *CorruptedError
	require.True(t, errors.As(err, &ce), "should be CorruptedError")
	assert.Equal(t, filepath.Join("/chat-grove", "config.json"), ce.Path)
	assert.NotEmpty(t, ce.Reason)
}

// --- saveConfig ---

func TestSaveConfig_NewFile_RoundTrip(t *testing.T) {
	mem := persistencefs.NewMem()
	require.NoError(t, mem.MkdirAll("/chat-grove", 0o700))

	original := defaultConfig()
	original.Provider = "claude"

	require.NoError(t, saveConfig(mem, "/chat-grove", original))

	// 読み戻しで一致すること
	got, err := loadConfig(mem, "/chat-grove")
	require.NoError(t, err)
	assert.Equal(t, original, got)
}

func TestSaveConfig_NoTmpRemainsOnSuccess(t *testing.T) {
	mem := persistencefs.NewMem()
	require.NoError(t, mem.MkdirAll("/chat-grove", 0o700))

	require.NoError(t, saveConfig(mem, "/chat-grove", defaultConfig()))

	entries, err := mem.ReadDir("/chat-grove")
	require.NoError(t, err)
	for _, e := range entries {
		assert.NotContains(t, e.Name(), ".tmp", "tmp file should be cleaned after rename")
	}
}

func TestSaveConfig_OverwritesExisting(t *testing.T) {
	mem := persistencefs.NewMem()
	require.NoError(t, mem.MkdirAll("/chat-grove", 0o700))

	first := defaultConfig()
	first.Provider = "claude"
	require.NoError(t, saveConfig(mem, "/chat-grove", first))

	second := defaultConfig()
	second.Provider = "openai"
	require.NoError(t, saveConfig(mem, "/chat-grove", second))

	got, err := loadConfig(mem, "/chat-grove")
	require.NoError(t, err)
	assert.Equal(t, "openai", got.Provider)
}

func TestSaveConfig_RenameFailure_WrapsErrIOAndCleansTmp(t *testing.T) {
	mem := persistencefs.NewMem()
	require.NoError(t, mem.MkdirAll("/chat-grove", 0o700))

	failing := &failingRenameFS{FS: mem}

	err := saveConfig(failing, "/chat-grove", defaultConfig())
	require.Error(t, err)
	assert.True(t, errors.Is(err, ErrIO), "expected wrap of ErrIO, got: %v", err)

	// tmp は best-effort で削除されているはず
	_, statErr := mem.Stat("/chat-grove/config.json.tmp")
	assert.Error(t, statErr, "tmp file should be removed after rename failure")
}

func TestSaveConfig_PermIs0600(t *testing.T) {
	// MemFS の Stat が perm を返さないため、書き込みパーミッションは
	// recordingFS で WriteFile に渡された perm を直接観測する。
	mem := persistencefs.NewMem()
	require.NoError(t, mem.MkdirAll("/chat-grove", 0o700))

	rec := &recordingPermFS{FS: mem}
	require.NoError(t, saveConfig(rec, "/chat-grove", defaultConfig()))

	require.NotZero(t, rec.lastPerm, "WriteFile should have been called")
	assert.Equal(t, os.FileMode(0o600), rec.lastPerm)
}

func TestLoadConfig_ReadError_WrapsErrIO(t *testing.T) {
	mem := persistencefs.NewMem()
	require.NoError(t, mem.MkdirAll("/chat-grove", 0o700))

	failing := &failingReadFS{FS: mem}
	_, err := loadConfig(failing, "/chat-grove")
	require.Error(t, err)
	assert.True(t, errors.Is(err, ErrIO), "expected wrap of ErrIO, got: %v", err)
}

func TestSaveConfig_WriteFailure_WrapsErrIO(t *testing.T) {
	mem := persistencefs.NewMem()
	require.NoError(t, mem.MkdirAll("/chat-grove", 0o700))

	failing := &failingWriteFS{FS: mem}
	err := saveConfig(failing, "/chat-grove", defaultConfig())
	require.Error(t, err)
	assert.True(t, errors.Is(err, ErrIO), "expected wrap of ErrIO, got: %v", err)
}

// --- test helpers ---

// failingRenameFS は Rename を常に失敗させる FS デコレータ。
type failingRenameFS struct {
	persistencefs.FS
}

func (f *failingRenameFS) Rename(_, _ string) error {
	return errors.New("simulated rename failure")
}

// recordingPermFS は WriteFile に渡された perm を記録する FS デコレータ。
type recordingPermFS struct {
	persistencefs.FS
	lastPerm os.FileMode
}

func (r *recordingPermFS) WriteFile(path string, data []byte, perm os.FileMode) error {
	r.lastPerm = perm
	return r.FS.WriteFile(path, data, perm)
}

// failingReadFS は ReadFile を NotExist 以外のエラーで失敗させる FS デコレータ。
type failingReadFS struct {
	persistencefs.FS
}

func (failingReadFS) ReadFile(_ string) ([]byte, error) {
	return nil, errors.New("simulated read failure")
}

// failingWriteFS は WriteFile を常に失敗させる FS デコレータ。
type failingWriteFS struct {
	persistencefs.FS
}

func (failingWriteFS) WriteFile(_ string, _ []byte, _ os.FileMode) error {
	return errors.New("simulated write failure")
}
