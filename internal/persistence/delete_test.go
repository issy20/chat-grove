package persistence_test

import (
	"errors"
	"os"
	"testing"

	"github.com/issy20/chat-grove/internal/persistence"
	"github.com/issy20/chat-grove/internal/persistence/fs"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestDeleteSession_RemovesAllFiles(t *testing.T) {
	r, memfs := newTestRepo(t)
	s := newSessionWithSeqIDs(t, "x")
	require.NoError(t, r.SaveSession("del-1", s))

	// 削除前は存在
	_, err := memfs.Stat("/test/sessions/del-1/session.json")
	require.NoError(t, err)

	require.NoError(t, r.DeleteSession("del-1"))

	// 削除後はディレクトリも消える
	_, err = memfs.Stat("/test/sessions/del-1")
	require.Error(t, err)

	// Load すると ErrNotFound
	_, err = r.LoadSession("del-1")
	require.Error(t, err)
	assert.True(t, errors.Is(err, persistence.ErrNotFound))
}

func TestDeleteSession_NotFound(t *testing.T) {
	r, _ := newTestRepo(t)

	err := r.DeleteSession("missing")
	require.Error(t, err)
	assert.True(t, errors.Is(err, persistence.ErrNotFound))
}

func TestDeleteSession_InvalidID(t *testing.T) {
	r, _ := newTestRepo(t)

	err := r.DeleteSession("../etc")
	require.Error(t, err)
	assert.True(t, errors.Is(err, persistence.ErrInvalidID))
}

func TestDeleteSession_DoubleDeleteFails(t *testing.T) {
	r, _ := newTestRepo(t)
	s := newSessionWithSeqIDs(t, "x")
	require.NoError(t, r.SaveSession("dd", s))

	require.NoError(t, r.DeleteSession("dd"))

	err := r.DeleteSession("dd")
	require.Error(t, err)
	assert.True(t, errors.Is(err, persistence.ErrNotFound))
}

// failingRemoveAllFS は RemoveAll で失敗するスタブ FS。
type failingRemoveAllFS struct {
	*fs.MemFS
	failPath string
}

func (f *failingRemoveAllFS) RemoveAll(path string) error {
	if path == f.failPath {
		return errors.New("disk error")
	}
	return f.MemFS.RemoveAll(path)
}

func TestDeleteSession_IOErrorWrapped(t *testing.T) {
	memfs := fs.NewMem()
	failing := &failingRemoveAllFS{MemFS: memfs, failPath: "/test/sessions/io-fail"}

	r, err := persistence.NewFileRepository(
		persistence.WithBaseDir("/test"),
		persistence.WithFS(failing),
	)
	require.NoError(t, err)

	s := newSessionWithSeqIDs(t, "x")
	require.NoError(t, r.SaveSession("io-fail", s))

	err = r.DeleteSession("io-fail")
	require.Error(t, err)
	assert.True(t, errors.Is(err, persistence.ErrIO),
		"RemoveAll failure should wrap ErrIO, got: %v", err)
}

// 念のため未使用 import を抑制
var _ = os.ErrNotExist
