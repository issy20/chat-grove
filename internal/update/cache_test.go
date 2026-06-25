package update

import (
	"testing"
	"time"

	persistencefs "github.com/issy20/chat-grove/internal/persistence/fs"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func setupCacheDir(t *testing.T) (persistencefs.FS, string) {
	t.Helper()
	fs := persistencefs.NewMem()
	dir := "/cache"
	require.NoError(t, fs.MkdirAll(dir, 0o700))
	return fs, dir + "/update-check.json"
}

func TestWriteCache_ReadCache_RoundTrip(t *testing.T) {
	fs, path := setupCacheDir(t)
	want := cachedResult{
		Latest:    "1.2.3",
		CheckedAt: time.Date(2026, 5, 13, 10, 0, 0, 0, time.UTC),
	}
	require.NoError(t, writeCache(fs, path, want))
	got, err := readCache(fs, path)
	require.NoError(t, err)
	assert.Equal(t, want.Latest, got.Latest)
	assert.True(t, want.CheckedAt.Equal(got.CheckedAt))
}

func TestReadCache_MissingFile_Error(t *testing.T) {
	fs, path := setupCacheDir(t)
	_, err := readCache(fs, path)
	assert.Error(t, err)
}

func TestReadCache_CorruptJSON_Error(t *testing.T) {
	fs, path := setupCacheDir(t)
	require.NoError(t, fs.WriteFile(path, []byte("not json"), 0o600))
	_, err := readCache(fs, path)
	assert.Error(t, err)
}

func TestWriteCache_Overwrite(t *testing.T) {
	fs, path := setupCacheDir(t)
	require.NoError(t, writeCache(fs, path, cachedResult{Latest: "1.0.0", CheckedAt: time.Now().UTC()}))
	require.NoError(t, writeCache(fs, path, cachedResult{Latest: "2.0.0", CheckedAt: time.Now().UTC()}))

	got, err := readCache(fs, path)
	require.NoError(t, err)
	assert.Equal(t, "2.0.0", got.Latest)
}
