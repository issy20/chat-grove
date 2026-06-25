package persistence

import (
	"path/filepath"
	"testing"

	"github.com/issy20/chat-grove/internal/domain"

	"github.com/stretchr/testify/assert"
)

// パスヘルパは package-private なので同パッケージのテスト
// (package persistence、_test なし) で検証する。

func TestPathHelpers(t *testing.T) {
	const base = "/base"
	const id = "2026-05-05_a3f9b2c1"

	cases := []struct {
		name string
		got  string
		want string
	}{
		{"sessionsDir", sessionsDir(base), filepath.Join(base, "sessions")},
		{"sessionDir", sessionDir(base, id), filepath.Join(base, "sessions", id)},
		{"sessionJSONPath", sessionJSONPath(base, id),
			filepath.Join(base, "sessions", id, "session.json")},
		{"nodesDir", nodesDir(base, id), filepath.Join(base, "sessions", id, "nodes")},
		{"nodeJSONPath id=5", nodeJSONPath(base, id, domain.NodeID(5)),
			filepath.Join(base, "sessions", id, "nodes", "node_5.json")},
		{"nodeJSONPath id=42", nodeJSONPath(base, id, domain.NodeID(42)),
			filepath.Join(base, "sessions", id, "nodes", "node_42.json")},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			assert.Equal(t, tc.want, tc.got)
		})
	}
}

func TestPathHelpers_UseFilepathSeparator(t *testing.T) {
	// filepath.Join が使われていることを保証 (手動で "/" 結合してはいけない)
	got := sessionDir("/base", "id")
	assert.Equal(t, filepath.Join("/base", "sessions", "id"), got)
}
