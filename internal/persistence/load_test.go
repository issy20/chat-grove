package persistence_test

import (
	"errors"
	"path/filepath"
	"testing"
	"time"

	"github.com/issy20/chat-grove/internal/domain"
	"github.com/issy20/chat-grove/internal/persistence"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestLoadSession_RoundTrip(t *testing.T) {
	r, _ := newTestRepo(t)
	original := newSessionWithSeqIDs(t, "Round Trip")
	original.Root().SetMemo("memo!")
	require.NoError(t, original.Root().AppendMessage(domain.RoleUser, "hi"))
	require.NoError(t, original.Root().AppendMessage(domain.RoleAssistant, "hello"))
	c1, err := original.Dive("child1")
	require.NoError(t, err)
	original.GoToRoot()
	c2, err := original.Dive("child2")
	require.NoError(t, err)
	require.NotNil(t, c1)
	require.NotNil(t, c2)

	require.NoError(t, r.SaveSession("rt-1", original))

	loaded, err := r.LoadSession("rt-1")
	require.NoError(t, err)

	assert.Equal(t, original.Title(), loaded.Title())
	assert.Equal(t, original.Root().Title(), loaded.Root().Title())
	assert.Equal(t, original.Root().Memo(), loaded.Root().Memo())
	assert.Equal(t, original.Root().Messages(), loaded.Root().Messages())
	assert.Equal(t, original.CurrentNode().ID(), loaded.CurrentNode().ID())
	assert.Equal(t, original.Root().ChildrenIDs(), loaded.Root().ChildrenIDs())
}

func TestLoadSession_NotFound(t *testing.T) {
	r, _ := newTestRepo(t)

	_, err := r.LoadSession("missing")
	require.Error(t, err)
	assert.True(t, errors.Is(err, persistence.ErrNotFound))
}

func TestLoadSession_InvalidID(t *testing.T) {
	r, _ := newTestRepo(t)

	_, err := r.LoadSession("../etc/passwd")
	require.Error(t, err)
	assert.True(t, errors.Is(err, persistence.ErrInvalidID))
}

func TestLoadSession_CorruptedSessionJSON(t *testing.T) {
	r, memfs := newTestRepo(t)
	require.NoError(t, memfs.MkdirAll("/test/sessions/corrupt/nodes", 0o700))
	require.NoError(t, memfs.WriteFile("/test/sessions/corrupt/session.json",
		[]byte("{not valid json"), 0o600))

	_, err := r.LoadSession("corrupt")
	require.Error(t, err)
	assert.True(t, errors.Is(err, persistence.ErrCorrupted))
}

func TestLoadSession_CorruptedNodeJSON(t *testing.T) {
	r, memfs := newTestRepo(t)
	original := newSessionWithSeqIDs(t, "x")
	require.NoError(t, r.SaveSession("ok", original))

	// node_1.json を壊す
	require.NoError(t, memfs.WriteFile("/test/sessions/ok/nodes/node_1.json",
		[]byte("{nope"), 0o600))

	_, err := r.LoadSession("ok")
	require.Error(t, err)
	assert.True(t, errors.Is(err, persistence.ErrCorrupted))
}

func TestLoadSession_InconsistentTree(t *testing.T) {
	// session.json は valid だが nodes が整合しない (parent が存在しない)
	r, memfs := newTestRepo(t)
	require.NoError(t, memfs.MkdirAll("/test/sessions/bad/nodes", 0o700))

	sd := []byte(`{"version":1,"id":"bad","title":"bad","rootId":1,"currentId":2,"createdAt":"2026-05-05T10:00:00Z","updatedAt":"2026-05-05T10:00:00Z"}`)
	require.NoError(t, memfs.WriteFile("/test/sessions/bad/session.json", sd, 0o600))

	// node 1 (root) は OK
	root := []byte(`{"version":1,"id":1,"title":"root","parentId":0,"createdAt":"2026-05-05T10:00:00Z"}`)
	require.NoError(t, memfs.WriteFile("/test/sessions/bad/nodes/node_1.json", root, 0o600))
	// node 2 は parent=99 (存在しない)
	bad := []byte(`{"version":1,"id":2,"title":"orphan","parentId":99,"createdAt":"2026-05-05T10:00:00Z"}`)
	require.NoError(t, memfs.WriteFile("/test/sessions/bad/nodes/node_2.json", bad, 0o600))

	_, err := r.LoadSession("bad")
	require.Error(t, err)
	assert.True(t, errors.Is(err, persistence.ErrCorrupted),
		"inconsistent snapshot should surface as ErrCorrupted, got: %v", err)
}

func TestLoadSession_IDGenContinuesFromMaxPlusOne(t *testing.T) {
	r, _ := newTestRepo(t)
	original := newSessionWithSeqIDs(t, "x")
	_, err := original.Dive("c1")
	require.NoError(t, err)
	original.GoToRoot()
	_, err = original.Dive("c2")
	require.NoError(t, err)
	// max ID = 3 at this point
	require.NoError(t, r.SaveSession("idgen", original))

	loaded, err := r.LoadSession("idgen")
	require.NoError(t, err)

	loaded.GoToRoot()
	n, err := loaded.Dive("new")
	require.NoError(t, err)
	assert.Equal(t, domain.NodeID(4), n.ID(), "new ID should be max+1=4")
}

func TestLoadSession_RestoresMessagesAndAttributes(t *testing.T) {
	r, _ := newTestRepo(t)
	original := newSessionWithSeqIDs(t, "rich")
	original.Root().SetSummary("S")
	original.Root().SetMemo("M")
	require.NoError(t, original.Root().AppendMessage(domain.RoleUser, "u"))
	require.NoError(t, original.Root().AppendMessage(domain.RoleAssistant, "a"))
	require.NoError(t, r.SaveSession("rich", original))

	loaded, err := r.LoadSession("rich")
	require.NoError(t, err)

	assert.Equal(t, "S", loaded.Root().Summary())
	assert.Equal(t, "M", loaded.Root().Memo())
	assert.Len(t, loaded.Root().Messages(), 2)
}

func TestLoadSession_MissingNodesDirIsCorrupted(t *testing.T) {
	r, memfs := newTestRepo(t)
	require.NoError(t, memfs.MkdirAll("/test/sessions/nodir", 0o700))
	sd := []byte(`{"version":1,"id":"nodir","title":"x","rootId":1,"currentId":1,"createdAt":"2026-05-05T10:00:00Z","updatedAt":"2026-05-05T10:00:00Z"}`)
	require.NoError(t, memfs.WriteFile("/test/sessions/nodir/session.json", sd, 0o600))
	// nodes/ ディレクトリを作らない

	_, err := r.LoadSession("nodir")
	require.Error(t, err)
	assert.True(t, errors.Is(err, persistence.ErrCorrupted),
		"missing nodes dir should be corrupted, got: %v", err)
}

// 100ノード規模での簡易パフォーマンス確認 (テストランタイムへの実害がない範囲)
func TestLoadSession_LargeTree(t *testing.T) {
	if testing.Short() {
		t.Skip("skip large tree test in short mode")
	}
	r, _ := newTestRepo(t)
	original := newSessionWithSeqIDs(t, "big")
	for i := 0; i < 100; i++ {
		_, err := original.Dive("n")
		require.NoError(t, err)
		original.GoToRoot()
	}

	require.NoError(t, r.SaveSession("big", original))

	start := time.Now()
	loaded, err := r.LoadSession("big")
	elapsed := time.Since(start)
	require.NoError(t, err)

	assert.Less(t, elapsed, time.Second, "100-node load should be sub-second")
	assert.Len(t, loaded.Root().ChildrenIDs(), 100)
}

func TestLoadSession_InvalidRoleInNodeJSON(t *testing.T) {
	r, memfs := newTestRepo(t)
	require.NoError(t, memfs.MkdirAll("/test/sessions/badrole/nodes", 0o700))

	sd := []byte(`{"version":1,"id":"badrole","title":"x","rootId":1,"currentId":1,"createdAt":"2026-05-05T10:00:00Z","updatedAt":"2026-05-05T10:00:00Z"}`)
	require.NoError(t, memfs.WriteFile("/test/sessions/badrole/session.json", sd, 0o600))

	// node に invalid role
	root := []byte(`{"version":1,"id":1,"title":"root","parentId":0,"createdAt":"2026-05-05T10:00:00Z","messages":[{"role":"badrole","content":"x"}]}`)
	require.NoError(t, memfs.WriteFile("/test/sessions/badrole/nodes/node_1.json", root, 0o600))

	_, err := r.LoadSession("badrole")
	require.Error(t, err)
	assert.True(t, errors.Is(err, persistence.ErrCorrupted),
		"invalid role in node json should surface as ErrCorrupted, got: %v", err)
}

// path 操作の自前ヘルパが他テストで使われるためダミー参照
var _ = filepath.Join
