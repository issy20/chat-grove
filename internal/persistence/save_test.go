package persistence_test

import (
	"encoding/json"
	"errors"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/issy20/chat-grove/internal/domain"
	"github.com/issy20/chat-grove/internal/persistence"
	"github.com/issy20/chat-grove/internal/persistence/fs"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

var saveTime = time.Date(2026, 5, 5, 10, 0, 0, 0, time.UTC)

// newTestRepo は memfs ベースの Repository とその memfs を返すヘルパ。
// clock は固定値 saveTime を返す (Save の updatedAt 検証で使う)。
func newTestRepo(t *testing.T) (persistence.Repository, *fs.MemFS) {
	t.Helper()
	memfs := fs.NewMem()
	r, err := persistence.NewFileRepository(
		persistence.WithBaseDir("/test"),
		persistence.WithFS(memfs),
		persistence.WithClock(func() time.Time { return saveTime }),
	)
	require.NoError(t, err)
	return r, memfs
}

// newSessionWithSeqIDs は決定的 ID + 固定 clock の Session を作る。
func newSessionWithSeqIDs(t *testing.T, title string) *domain.Session {
	t.Helper()
	var c domain.NodeID
	idGen := func() domain.NodeID { c++; return c }
	s, err := domain.NewSession(title,
		domain.WithClock(func() time.Time { return saveTime }),
		domain.WithIDGenerator(idGen),
	)
	require.NoError(t, err)
	return s
}

func TestSaveSession_WritesSessionAndNodeFiles(t *testing.T) {
	r, memfs := newTestRepo(t)
	s := newSessionWithSeqIDs(t, "test")

	require.NoError(t, r.SaveSession("sess-1", s))

	// session.json
	st, err := memfs.Stat(filepath.Join("/test/sessions/sess-1/session.json"))
	require.NoError(t, err)
	assert.False(t, st.IsDir())

	// node_1.json (root)
	st, err = memfs.Stat(filepath.Join("/test/sessions/sess-1/nodes/node_1.json"))
	require.NoError(t, err)
	assert.False(t, st.IsDir())
}

func TestSaveSession_InvalidIDRejected(t *testing.T) {
	r, memfs := newTestRepo(t)
	s := newSessionWithSeqIDs(t, "x")

	err := r.SaveSession("../etc/passwd", s)
	require.Error(t, err)
	assert.True(t, errors.Is(err, persistence.ErrInvalidID))

	// memfs に session subdir が作られていないこと (validateID が早期に弾く)
	entries, err := memfs.ReadDir("/test/sessions")
	require.NoError(t, err)
	assert.Empty(t, entries, "no session dir should be created when ID is invalid")
}

func TestSaveSession_AddNodeReSaved(t *testing.T) {
	r, memfs := newTestRepo(t)
	s := newSessionWithSeqIDs(t, "x")

	require.NoError(t, r.SaveSession("sess-2", s))
	_, err := memfs.Stat("/test/sessions/sess-2/nodes/node_1.json")
	require.NoError(t, err)

	// ノード追加して再保存
	_, err = s.Dive("child")
	require.NoError(t, err)
	require.NoError(t, r.SaveSession("sess-2", s))

	// 新ファイルが作成される
	_, err = memfs.Stat("/test/sessions/sess-2/nodes/node_2.json")
	require.NoError(t, err)
}

func TestSaveSession_OrphanNodeFilesRemoved(t *testing.T) {
	r, memfs := newTestRepo(t)
	s := newSessionWithSeqIDs(t, "x")
	c, err := s.Dive("victim")
	require.NoError(t, err)
	victimID := c.ID()

	require.NoError(t, r.SaveSession("sess-3", s))
	_, err = memfs.Stat(filepath.Join("/test/sessions/sess-3/nodes",
		"node_"+itoa(int(victimID))+".json"))
	require.NoError(t, err, "victim file should exist before delete")

	// ノード削除 → 再保存 → 古い node_*.json が消える
	require.NoError(t, s.Delete(victimID))
	require.NoError(t, r.SaveSession("sess-3", s))

	_, err = memfs.Stat(filepath.Join("/test/sessions/sess-3/nodes",
		"node_"+itoa(int(victimID))+".json"))
	require.Error(t, err, "orphan node file should be removed after re-save")
}

func TestSaveSession_PreservesCreatedAtOnReSave(t *testing.T) {
	memfs := fs.NewMem()
	clockTimes := []time.Time{
		saveTime,
		saveTime.Add(2 * time.Hour),
	}
	idx := 0
	clock := func() time.Time {
		t := clockTimes[idx]
		if idx < len(clockTimes)-1 {
			idx++
		}
		return t
	}
	r, err := persistence.NewFileRepository(
		persistence.WithBaseDir("/test"),
		persistence.WithFS(memfs),
		persistence.WithClock(clock),
	)
	require.NoError(t, err)
	s := newSessionWithSeqIDs(t, "x")

	// 1st save: createdAt = saveTime
	require.NoError(t, r.SaveSession("sess-4", s))

	// 2nd save: clock advanced. updatedAt should be new, createdAt should NOT change.
	require.NoError(t, r.SaveSession("sess-4", s))

	data, err := memfs.ReadFile("/test/sessions/sess-4/session.json")
	require.NoError(t, err)
	var sd struct {
		CreatedAt time.Time `json:"createdAt"`
		UpdatedAt time.Time `json:"updatedAt"`
	}
	require.NoError(t, json.Unmarshal(data, &sd))

	assert.Equal(t, saveTime, sd.CreatedAt, "createdAt must be preserved")
	assert.Equal(t, saveTime.Add(2*time.Hour), sd.UpdatedAt, "updatedAt must reflect new clock")
}

// failingFS は WriteFile / Rename で必ず失敗するスタブ。tmp ファイル残骸の
// クリーンアップを検証する。
type failingRenameFS struct {
	*fs.MemFS
	failOn string
}

func (f *failingRenameFS) Rename(src, dst string) error {
	if strings.Contains(dst, f.failOn) {
		return errors.New("rename failed")
	}
	return f.MemFS.Rename(src, dst)
}

// failingMkdirAllFS は特定パスの MkdirAll で失敗するスタブ。
type failingMkdirAllFS struct {
	*fs.MemFS
	failOn string
}

func (f *failingMkdirAllFS) MkdirAll(path string, perm os.FileMode) error {
	if strings.Contains(path, f.failOn) {
		return errors.New("mkdir failed")
	}
	return f.MemFS.MkdirAll(path, perm)
}

func TestSaveSession_NodesMkdirFailureMidway(t *testing.T) {
	memfs := fs.NewMem()
	// "nodes" だけ含むパスの MkdirAll で失敗するスタブ。
	// コンストラクタの MkdirAll(/test/sessions) はマッチしないため通過。
	failing := &failingMkdirAllFS{MemFS: memfs, failOn: "/nodes"}

	r, err := persistence.NewFileRepository(
		persistence.WithBaseDir("/test"),
		persistence.WithFS(failing),
		persistence.WithClock(func() time.Time { return saveTime }),
	)
	require.NoError(t, err)

	s := newSessionWithSeqIDs(t, "x")
	err = r.SaveSession("mk-fail", s)
	require.Error(t, err)
	assert.True(t, errors.Is(err, persistence.ErrIO))
}

// failingWriteFS は特定パスの WriteFile で失敗するスタブ。
type failingWriteFS struct {
	*fs.MemFS
	failOn string
}

func (f *failingWriteFS) WriteFile(path string, data []byte, perm os.FileMode) error {
	if strings.Contains(path, f.failOn) {
		return errors.New("write failed")
	}
	return f.MemFS.WriteFile(path, data, perm)
}

func TestSaveSession_NodeWriteFailure(t *testing.T) {
	memfs := fs.NewMem()
	failing := &failingWriteFS{MemFS: memfs, failOn: "node_2.json"}

	r, err := persistence.NewFileRepository(
		persistence.WithBaseDir("/test"),
		persistence.WithFS(failing),
		persistence.WithClock(func() time.Time { return saveTime }),
	)
	require.NoError(t, err)
	s := newSessionWithSeqIDs(t, "x")
	_, err = s.Dive("c") // 子ノードを作って node_2 を生成対象に
	require.NoError(t, err)

	err = r.SaveSession("nodefail", s)
	require.Error(t, err)
	assert.True(t, errors.Is(err, persistence.ErrIO))
}

// failingReadFS は特定パスの ReadFile で非-NotExist エラーを返すスタブ。
type failingReadFS struct {
	*fs.MemFS
	failOn string
}

func (f *failingReadFS) ReadFile(path string) ([]byte, error) {
	if strings.Contains(path, f.failOn) {
		return nil, errors.New("permission denied")
	}
	return f.MemFS.ReadFile(path)
}

func TestSaveSession_ReadCreatedAtNonNotExistErrorPropagates(t *testing.T) {
	memfs := fs.NewMem()
	require.NoError(t, memfs.MkdirAll("/test/sessions", 0o700))
	failing := &failingReadFS{MemFS: memfs, failOn: "session.json"}

	r, err := persistence.NewFileRepository(
		persistence.WithBaseDir("/test"),
		persistence.WithFS(failing),
		persistence.WithClock(func() time.Time { return saveTime }),
	)
	require.NoError(t, err)

	s := newSessionWithSeqIDs(t, "x")
	// session.json があれば readCreatedAt が読みに行く
	require.NoError(t, memfs.MkdirAll("/test/sessions/exists/nodes", 0o700))
	require.NoError(t, memfs.WriteFile("/test/sessions/exists/session.json",
		[]byte(`{"version":1,"id":"exists","title":"x","rootId":1,"currentId":1,"createdAt":"2026-05-05T10:00:00Z","updatedAt":"2026-05-05T10:00:00Z"}`),
		0o600))

	err = r.SaveSession("exists", s)
	require.Error(t, err, "non-NotExist read error should propagate")
	assert.True(t, errors.Is(err, persistence.ErrIO))
}

// failingReadDirFS は特定パスの ReadDir で非-NotExist エラーを返すスタブ。
type failingReadDirFS struct {
	*fs.MemFS
	failOn string
}

func (f *failingReadDirFS) ReadDir(path string) ([]fs.DirEntry, error) {
	if strings.Contains(path, f.failOn) {
		return nil, errors.New("permission denied")
	}
	return f.MemFS.ReadDir(path)
}

func TestListSessions_ReadDirNonNotExistErrorPropagates(t *testing.T) {
	memfs := fs.NewMem()
	require.NoError(t, memfs.MkdirAll("/test/sessions", 0o700))
	failing := &failingReadDirFS{MemFS: memfs, failOn: "sessions"}

	r, err := persistence.NewFileRepository(
		persistence.WithBaseDir("/test"),
		persistence.WithFS(failing),
		persistence.WithClock(func() time.Time { return saveTime }),
	)
	require.NoError(t, err)

	_, err = r.ListSessions()
	require.Error(t, err)
	assert.True(t, errors.Is(err, persistence.ErrIO))
}

func TestSaveSession_AtomicWriteFailureRollbacks(t *testing.T) {
	memfs := fs.NewMem()
	failing := &failingRenameFS{MemFS: memfs, failOn: "session.json"}
	r, err := persistence.NewFileRepository(
		persistence.WithBaseDir("/test"),
		persistence.WithFS(failing),
		persistence.WithClock(func() time.Time { return saveTime }),
	)
	require.NoError(t, err)
	s := newSessionWithSeqIDs(t, "x")

	err = r.SaveSession("sess-5", s)
	require.Error(t, err, "rename failure should propagate")

	// session.json は最終位置に存在しない
	_, err = memfs.Stat("/test/sessions/sess-5/session.json")
	require.Error(t, err)
	// tmp ファイルも残らない
	_, err = memfs.Stat("/test/sessions/sess-5/session.json.tmp")
	require.Error(t, err, "tmp file should be cleaned up on rename failure")
}

func itoa(i int) string {
	// Avoid importing strconv just for tests; this small helper is fine
	if i == 0 {
		return "0"
	}
	neg := false
	if i < 0 {
		neg = true
		i = -i
	}
	var buf [20]byte
	pos := len(buf)
	for i > 0 {
		pos--
		buf[pos] = byte('0' + i%10)
		i /= 10
	}
	if neg {
		pos--
		buf[pos] = '-'
	}
	return string(buf[pos:])
}
