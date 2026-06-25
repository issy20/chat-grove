package fs_test

import (
	"path/filepath"
	"testing"

	"github.com/issy20/chat-grove/internal/persistence/fs"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestOSFS_ImplementsFS(t *testing.T) {
	var _ fs.FS = fs.NewOS() // compile-time check
	assert.NotNil(t, fs.NewOS())
}

func TestOSFS_RoundTrip(t *testing.T) {
	o := fs.NewOS()
	dir := t.TempDir()

	target := filepath.Join(dir, "a", "b", "c")
	require.NoError(t, o.MkdirAll(target, 0o700))

	st, err := o.Stat(target)
	require.NoError(t, err)
	assert.True(t, st.IsDir())

	file := filepath.Join(target, "x.txt")
	want := []byte("hello")
	require.NoError(t, o.WriteFile(file, want, 0o600))

	got, err := o.ReadFile(file)
	require.NoError(t, err)
	assert.Equal(t, want, got)
}

func TestOSFS_RenameAndRemove(t *testing.T) {
	o := fs.NewOS()
	dir := t.TempDir()

	src := filepath.Join(dir, "src.txt")
	dst := filepath.Join(dir, "dst.txt")
	require.NoError(t, o.WriteFile(src, []byte("data"), 0o600))

	require.NoError(t, o.Rename(src, dst))
	got, err := o.ReadFile(dst)
	require.NoError(t, err)
	assert.Equal(t, []byte("data"), got)

	require.NoError(t, o.Remove(dst))
	_, err = o.Stat(dst)
	assert.Error(t, err)
}

func TestOSFS_RemoveAll(t *testing.T) {
	o := fs.NewOS()
	dir := t.TempDir()

	sub := filepath.Join(dir, "sub")
	require.NoError(t, o.MkdirAll(sub, 0o700))
	require.NoError(t, o.WriteFile(filepath.Join(sub, "a"), []byte("1"), 0o600))
	require.NoError(t, o.WriteFile(filepath.Join(sub, "b"), []byte("2"), 0o600))

	require.NoError(t, o.RemoveAll(sub))

	_, err := o.Stat(sub)
	assert.Error(t, err)
}

func TestOSFS_ReadDir(t *testing.T) {
	o := fs.NewOS()
	dir := t.TempDir()

	require.NoError(t, o.WriteFile(filepath.Join(dir, "a.txt"), []byte("1"), 0o600))
	require.NoError(t, o.WriteFile(filepath.Join(dir, "b.txt"), []byte("2"), 0o600))
	require.NoError(t, o.MkdirAll(filepath.Join(dir, "c"), 0o700))

	got, err := o.ReadDir(dir)
	require.NoError(t, err)

	names := map[string]bool{}
	for _, e := range got {
		names[e.Name()] = e.IsDir()
	}
	assert.False(t, names["a.txt"])
	assert.False(t, names["b.txt"])
	assert.True(t, names["c"])
}

func TestOSFS_ReadDir_NotExist(t *testing.T) {
	o := fs.NewOS()
	dir := t.TempDir()

	_, err := o.ReadDir(filepath.Join(dir, "nonexistent"))
	require.Error(t, err)
}

func TestOSFS_Stat_NotExist(t *testing.T) {
	o := fs.NewOS()
	dir := t.TempDir()

	_, err := o.Stat(filepath.Join(dir, "nonexistent"))
	require.Error(t, err)
}

func TestOSFS_Mkdir(t *testing.T) {
	o := fs.NewOS()
	dir := t.TempDir()

	target := filepath.Join(dir, "single")
	require.NoError(t, o.Mkdir(target, 0o700))

	st, err := o.Stat(target)
	require.NoError(t, err)
	assert.True(t, st.IsDir())
}
