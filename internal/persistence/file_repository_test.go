package persistence_test

import (
	"bytes"
	"errors"
	"os"
	"path/filepath"
	"runtime"
	"testing"
	"time"

	"github.com/issy20/chat-grove/internal/persistence"
	"github.com/issy20/chat-grove/internal/persistence/fs"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

var fixedTimeRepo = time.Date(2026, 5, 5, 12, 0, 0, 0, time.UTC)

func fixedClockRepo() time.Time { return fixedTimeRepo }

// repeatingReader は decoder をテストするため bytes.Reader と違って常に同じ
// バイトを返し続ける単純な io.Reader。
type repeatingReader struct{ b byte }

func (r *repeatingReader) Read(p []byte) (int, error) {
	for i := range p {
		p[i] = r.b
	}
	return len(p), nil
}

func TestNewFileRepository_CreatesSessionsDir(t *testing.T) {
	memfs := fs.NewMem()

	r, err := persistence.NewFileRepository(
		persistence.WithBaseDir("/test"),
		persistence.WithFS(memfs),
	)
	require.NoError(t, err)
	require.NotNil(t, r)

	st, err := memfs.Stat(filepath.Join("/test", "sessions"))
	require.NoError(t, err)
	assert.True(t, st.IsDir())
}

func TestNewFileRepository_IdempotentMkdir(t *testing.T) {
	memfs := fs.NewMem()
	require.NoError(t, memfs.MkdirAll("/test/sessions", 0o700))

	_, err := persistence.NewFileRepository(
		persistence.WithBaseDir("/test"),
		persistence.WithFS(memfs),
	)
	require.NoError(t, err, "constructor should be idempotent on existing dirs")
}

// failingMkdirFS は MkdirAll で必ず失敗するスタブ FS。
type failingMkdirFS struct{ fs.FS }

func (f *failingMkdirFS) MkdirAll(string, os.FileMode) error {
	return errors.New("disk full")
}

func TestNewFileRepository_MkdirFailureWraps(t *testing.T) {
	failing := &failingMkdirFS{FS: fs.NewMem()}

	_, err := persistence.NewFileRepository(
		persistence.WithBaseDir("/test"),
		persistence.WithFS(failing),
	)
	require.Error(t, err)
	assert.True(t, errors.Is(err, persistence.ErrIO),
		"MkdirAll failure should wrap ErrIO, got: %v", err)
}

func TestNewSessionID_FixedClockAndRand(t *testing.T) {
	memfs := fs.NewMem()

	r, err := persistence.NewFileRepository(
		persistence.WithBaseDir("/test"),
		persistence.WithFS(memfs),
		persistence.WithClock(fixedClockRepo),
		persistence.WithRandomSource(bytes.NewReader([]byte{0xa3, 0xf9, 0xb2, 0xc1})),
	)
	require.NoError(t, err)

	id, err := r.NewSessionID()
	require.NoError(t, err)
	assert.Equal(t, "2026-05-05_a3f9b2c1", id)
}

func TestNewSessionID_ConsumesRandPerCall(t *testing.T) {
	memfs := fs.NewMem()

	r, err := persistence.NewFileRepository(
		persistence.WithBaseDir("/test"),
		persistence.WithFS(memfs),
		persistence.WithClock(fixedClockRepo),
		// 4 バイト × 2 セット (異なる値)
		persistence.WithRandomSource(bytes.NewReader([]byte{
			0x01, 0x02, 0x03, 0x04,
			0xff, 0xee, 0xdd, 0xcc,
		})),
	)
	require.NoError(t, err)

	id1, err := r.NewSessionID()
	require.NoError(t, err)
	id2, err := r.NewSessionID()
	require.NoError(t, err)

	assert.NotEqual(t, id1, id2, "consecutive calls should consume rand to differ")
	assert.Equal(t, "2026-05-05_01020304", id1)
	assert.Equal(t, "2026-05-05_ffeeddcc", id2)
}

func TestNewSessionID_RandExhausted(t *testing.T) {
	memfs := fs.NewMem()

	r, err := persistence.NewFileRepository(
		persistence.WithBaseDir("/test"),
		persistence.WithFS(memfs),
		persistence.WithClock(fixedClockRepo),
		persistence.WithRandomSource(bytes.NewReader([]byte{0x01, 0x02})), // only 2 bytes
	)
	require.NoError(t, err)

	_, err = r.NewSessionID()
	require.Error(t, err)
}

func TestNewFileRepository_DefaultsResolveOSDir(t *testing.T) {
	// WithBaseDir も無くデフォルト解決させる。env が空なら失敗するはずなので
	// CHATGROVE_HOME を設定する。
	t.Setenv("CHATGROVE_HOME", t.TempDir())

	r, err := persistence.NewFileRepository()
	require.NoError(t, err)
	require.NotNil(t, r)
}

func TestNewFileRepository_RealRand(t *testing.T) {
	// rand source 未指定のデフォルト経路でも NewSessionID が動くことを確認
	memfs := fs.NewMem()
	r, err := persistence.NewFileRepository(
		persistence.WithBaseDir("/test"),
		persistence.WithFS(memfs),
		persistence.WithClock(fixedClockRepo),
	)
	require.NoError(t, err)

	id, err := r.NewSessionID()
	require.NoError(t, err)
	assert.Len(t, id, 19, "ID should be YYYY-MM-DD_<8hex> = 19 chars")
}

func TestNewSessionID_DefaultClockAndRand(t *testing.T) {
	// WithClock / WithRandomSource を省略し、real time.Now().UTC() と
	// crypto/rand.Reader が動くことを確認 (ID 形式のみ検証)。
	t.Setenv("CHATGROVE_HOME", t.TempDir())

	r, err := persistence.NewFileRepository()
	require.NoError(t, err)

	id, err := r.NewSessionID()
	require.NoError(t, err)
	assert.Len(t, id, 19, "default-config ID should be YYYY-MM-DD_<8hex> (19 chars)")
	assert.Equal(t, "_", string(id[10]))
}

func TestNewFileRepository_BaseDirResolutionFails(t *testing.T) {
	if runtime.GOOS == "windows" {
		t.Skip("APPDATA fallback behaves differently on Windows")
	}
	t.Setenv("CHATGROVE_HOME", "")
	t.Setenv("XDG_CONFIG_HOME", "")
	t.Setenv("HOME", "")

	_, err := persistence.NewFileRepository(persistence.WithFS(fs.NewMem()))
	require.Error(t, err, "no env vars should cause base dir resolution to fail")
}

// suppress unused warning if test relies on repeatingReader (kept for future use)
var _ = (&repeatingReader{}).Read
