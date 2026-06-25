package fs_test

import (
	"errors"
	"os"
	"sync"
	"testing"

	"github.com/issy20/chat-grove/internal/persistence/fs"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestMemFS_MkdirAll(t *testing.T) {
	m := fs.NewMem()

	require.NoError(t, m.MkdirAll("/a/b/c", 0o700))

	for _, p := range []string{"/a", "/a/b", "/a/b/c"} {
		st, err := m.Stat(p)
		require.NoErrorf(t, err, "Stat(%s)", p)
		assert.Truef(t, st.IsDir(), "%s should be a directory", p)
	}
}

func TestMemFS_MkdirAll_Idempotent(t *testing.T) {
	m := fs.NewMem()

	require.NoError(t, m.MkdirAll("/a/b", 0o700))
	require.NoError(t, m.MkdirAll("/a/b", 0o700), "MkdirAll on existing dir should be a no-op")
	require.NoError(t, m.MkdirAll("/a", 0o700), "MkdirAll on existing ancestor should also succeed")
}

func TestMemFS_MkdirAll_FailsWhenPathIsFile(t *testing.T) {
	m := fs.NewMem()
	require.NoError(t, m.MkdirAll("/a", 0o700))
	require.NoError(t, m.WriteFile("/a/x", []byte("hi"), 0o600))

	err := m.MkdirAll("/a/x/y", 0o700)
	require.Error(t, err, "MkdirAll under a file path must fail")
}

func TestMemFS_WriteAndReadFile(t *testing.T) {
	m := fs.NewMem()
	require.NoError(t, m.MkdirAll("/a/b", 0o700))

	want := []byte("hello world")
	require.NoError(t, m.WriteFile("/a/b/x.txt", want, 0o600))

	got, err := m.ReadFile("/a/b/x.txt")
	require.NoError(t, err)
	assert.Equal(t, want, got)
}

func TestMemFS_ReadFile_NotExist(t *testing.T) {
	m := fs.NewMem()

	_, err := m.ReadFile("/nope")
	require.Error(t, err)
	assert.True(t, errors.Is(err, os.ErrNotExist),
		"ReadFile of missing file should wrap os.ErrNotExist, got: %v", err)
}

func TestMemFS_WriteFile_RequiresParentDir(t *testing.T) {
	m := fs.NewMem()

	err := m.WriteFile("/a/b/x.txt", []byte("x"), 0o600)
	require.Error(t, err, "WriteFile without existing parent dir should fail")
}

func TestMemFS_Rename_File(t *testing.T) {
	m := fs.NewMem()
	require.NoError(t, m.MkdirAll("/a", 0o700))
	require.NoError(t, m.WriteFile("/a/x", []byte("data"), 0o600))

	require.NoError(t, m.Rename("/a/x", "/a/y"))

	_, err := m.Stat("/a/x")
	assert.True(t, errors.Is(err, os.ErrNotExist), "old path should not exist after rename")

	got, err := m.ReadFile("/a/y")
	require.NoError(t, err)
	assert.Equal(t, []byte("data"), got)
}

func TestMemFS_Rename_OverwritesExisting(t *testing.T) {
	m := fs.NewMem()
	require.NoError(t, m.MkdirAll("/a", 0o700))
	require.NoError(t, m.WriteFile("/a/x", []byte("new"), 0o600))
	require.NoError(t, m.WriteFile("/a/y", []byte("old"), 0o600))

	require.NoError(t, m.Rename("/a/x", "/a/y"), "rename should overwrite existing file")

	got, err := m.ReadFile("/a/y")
	require.NoError(t, err)
	assert.Equal(t, []byte("new"), got)
}

func TestMemFS_Rename_MissingSource(t *testing.T) {
	m := fs.NewMem()
	require.NoError(t, m.MkdirAll("/a", 0o700))

	err := m.Rename("/a/missing", "/a/dst")
	assert.True(t, errors.Is(err, os.ErrNotExist))
}

func TestMemFS_Remove_File(t *testing.T) {
	m := fs.NewMem()
	require.NoError(t, m.MkdirAll("/a", 0o700))
	require.NoError(t, m.WriteFile("/a/x", []byte("data"), 0o600))

	require.NoError(t, m.Remove("/a/x"))

	_, err := m.Stat("/a/x")
	assert.True(t, errors.Is(err, os.ErrNotExist))
}

func TestMemFS_Remove_MissingFile(t *testing.T) {
	m := fs.NewMem()

	err := m.Remove("/nope")
	assert.True(t, errors.Is(err, os.ErrNotExist))
}

func TestMemFS_RemoveAll_Subtree(t *testing.T) {
	m := fs.NewMem()
	require.NoError(t, m.MkdirAll("/a/b/c", 0o700))
	require.NoError(t, m.WriteFile("/a/x", []byte("1"), 0o600))
	require.NoError(t, m.WriteFile("/a/b/y", []byte("2"), 0o600))
	require.NoError(t, m.WriteFile("/a/b/c/z", []byte("3"), 0o600))

	require.NoError(t, m.RemoveAll("/a"))

	for _, p := range []string{"/a", "/a/b", "/a/b/c", "/a/x", "/a/b/y", "/a/b/c/z"} {
		_, err := m.Stat(p)
		assert.Truef(t, errors.Is(err, os.ErrNotExist), "%s should be gone", p)
	}
}

func TestMemFS_RemoveAll_NonExistentIsNoOp(t *testing.T) {
	m := fs.NewMem()

	require.NoError(t, m.RemoveAll("/nope"), "RemoveAll on missing path should be a no-op")
}

func TestMemFS_ReadDir_DirectChildrenOnly(t *testing.T) {
	m := fs.NewMem()
	require.NoError(t, m.MkdirAll("/a/b/c", 0o700))
	require.NoError(t, m.WriteFile("/a/b/x", []byte("x"), 0o600))
	require.NoError(t, m.WriteFile("/a/b/y", []byte("y"), 0o600))
	require.NoError(t, m.WriteFile("/a/b/c/z", []byte("z"), 0o600))

	got, err := m.ReadDir("/a/b")
	require.NoError(t, err)

	names := map[string]bool{}
	for _, e := range got {
		names[e.Name()] = e.IsDir()
	}

	require.Len(t, got, 3)
	assert.False(t, names["x"], "x is a file")
	assert.False(t, names["y"], "y is a file")
	assert.True(t, names["c"], "c is a directory")
	_, hasZ := names["z"]
	assert.False(t, hasZ, "z is a grandchild and should not appear")
}

func TestMemFS_ReadDir_Empty(t *testing.T) {
	m := fs.NewMem()
	require.NoError(t, m.MkdirAll("/empty", 0o700))

	got, err := m.ReadDir("/empty")
	require.NoError(t, err)
	assert.NotNil(t, got)
	assert.Empty(t, got)
}

func TestMemFS_ReadDir_NotExist(t *testing.T) {
	m := fs.NewMem()

	_, err := m.ReadDir("/nope")
	assert.True(t, errors.Is(err, os.ErrNotExist))
}

func TestMemFS_ReadDir_NotADirectory(t *testing.T) {
	m := fs.NewMem()
	require.NoError(t, m.MkdirAll("/a", 0o700))
	require.NoError(t, m.WriteFile("/a/x", []byte("x"), 0o600))

	_, err := m.ReadDir("/a/x")
	require.Error(t, err, "ReadDir on a file should fail")
}

func TestMemFS_Stat_File(t *testing.T) {
	m := fs.NewMem()
	require.NoError(t, m.MkdirAll("/a", 0o700))
	require.NoError(t, m.WriteFile("/a/x", []byte("hello"), 0o600))

	st, err := m.Stat("/a/x")
	require.NoError(t, err)
	assert.Equal(t, "x", st.Name())
	assert.Equal(t, int64(5), st.Size())
	assert.False(t, st.IsDir())
	assert.False(t, st.ModTime().IsZero(), "ModTime should be set")
}

func TestMemFS_Stat_Dir(t *testing.T) {
	m := fs.NewMem()
	require.NoError(t, m.MkdirAll("/a/b", 0o700))

	st, err := m.Stat("/a/b")
	require.NoError(t, err)
	assert.Equal(t, "b", st.Name())
	assert.True(t, st.IsDir())
}

func TestMemFS_Mkdir_Single(t *testing.T) {
	m := fs.NewMem()

	require.NoError(t, m.Mkdir("/a", 0o700))

	st, err := m.Stat("/a")
	require.NoError(t, err)
	assert.True(t, st.IsDir())
}

func TestMemFS_Mkdir_NoParent(t *testing.T) {
	m := fs.NewMem()

	err := m.Mkdir("/a/b", 0o700)
	require.Error(t, err, "Mkdir without parent should fail")
}

func TestMemFS_Mkdir_FailsWhenPathIsFile(t *testing.T) {
	m := fs.NewMem()
	require.NoError(t, m.Mkdir("/a", 0o700))
	require.NoError(t, m.WriteFile("/a/x", []byte("x"), 0o600))

	err := m.Mkdir("/a/x", 0o700)
	require.Error(t, err, "Mkdir on existing file path should fail")
}

func TestMemFS_WriteFile_FailsWhenPathIsDir(t *testing.T) {
	m := fs.NewMem()
	require.NoError(t, m.MkdirAll("/a/b", 0o700))

	err := m.WriteFile("/a/b", []byte("x"), 0o600)
	require.Error(t, err, "WriteFile on existing dir path should fail")
}

func TestMemFS_Remove_NonEmptyDirFails(t *testing.T) {
	m := fs.NewMem()
	require.NoError(t, m.MkdirAll("/a", 0o700))
	require.NoError(t, m.WriteFile("/a/x", []byte("x"), 0o600))

	err := m.Remove("/a")
	require.Error(t, err, "Remove on non-empty dir should fail")
}

func TestMemFS_Remove_EmptyDir(t *testing.T) {
	m := fs.NewMem()
	require.NoError(t, m.Mkdir("/a", 0o700))

	require.NoError(t, m.Remove("/a"))

	_, err := m.Stat("/a")
	assert.True(t, errors.Is(err, os.ErrNotExist))
}

func TestMemFS_RemoveAll_RootIsForbidden(t *testing.T) {
	m := fs.NewMem()

	err := m.RemoveAll("/")
	require.Error(t, err, "RemoveAll on root should fail")
}

func TestMemFS_Rename_NewParentMissing(t *testing.T) {
	m := fs.NewMem()
	require.NoError(t, m.MkdirAll("/a", 0o700))
	require.NoError(t, m.WriteFile("/a/x", []byte("x"), 0o600))

	err := m.Rename("/a/x", "/missing/y")
	require.Error(t, err, "Rename to non-existent parent should fail")
}

func TestMemFS_Rename_DirectoryNotSupported(t *testing.T) {
	m := fs.NewMem()
	require.NoError(t, m.MkdirAll("/a/b", 0o700))

	err := m.Rename("/a/b", "/a/c")
	require.Error(t, err, "directory rename is intentionally unsupported")
}

func TestMemFS_Remove_DirWithSubDirOnlyFails(t *testing.T) {
	// hasChildren の dirs ループ分岐をカバー
	m := fs.NewMem()
	require.NoError(t, m.MkdirAll("/a/b", 0o700))

	err := m.Remove("/a")
	require.Error(t, err, "Remove on dir with sub-dir (no files) should still fail")
}

func TestMemFS_MkdirAll_OnRoot(t *testing.T) {
	// splitAll の p == "/" 分岐を検証
	m := fs.NewMem()

	require.NoError(t, m.MkdirAll("/", 0o700))
	st, err := m.Stat("/")
	require.NoError(t, err)
	assert.True(t, st.IsDir())
}

func TestMemFS_Concurrent_ReadWriteRaceClean(t *testing.T) {
	// `go test -race` でこのテストがクリーンであることを確認する。
	m := fs.NewMem()
	require.NoError(t, m.MkdirAll("/a", 0o700))

	var wg sync.WaitGroup
	for i := 0; i < 8; i++ {
		wg.Add(1)
		go func(i int) {
			defer wg.Done()
			path := "/a/file"
			_ = m.WriteFile(path, []byte("data"), 0o600)
			_, _ = m.ReadFile(path)
		}(i)
	}
	wg.Wait()
}
