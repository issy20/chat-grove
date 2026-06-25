package persistence

import (
	"path/filepath"
	"strconv"

	"github.com/issy20/chat-grove/internal/domain"
)

// パス組み立てヘルパ（package-private）。
// すべて [filepath.Join] を経由して OS 間の区切り文字差異を吸収する。

// sessionsDir は <base>/sessions を返す。
func sessionsDir(baseDir string) string {
	return filepath.Join(baseDir, "sessions")
}

// sessionDir は <base>/sessions/<id> を返す。
func sessionDir(baseDir, id string) string {
	return filepath.Join(sessionsDir(baseDir), id)
}

// sessionJSONPath は <base>/sessions/<id>/session.json を返す。
func sessionJSONPath(baseDir, id string) string {
	return filepath.Join(sessionDir(baseDir, id), "session.json")
}

// nodesDir は <base>/sessions/<id>/nodes を返す。
func nodesDir(baseDir, id string) string {
	return filepath.Join(sessionDir(baseDir, id), "nodes")
}

// nodeJSONPath は <base>/sessions/<id>/nodes/node_<NodeID>.json を返す。
func nodeJSONPath(baseDir, id string, nodeID domain.NodeID) string {
	return filepath.Join(nodesDir(baseDir, id), "node_"+strconv.Itoa(int(nodeID))+".json")
}
