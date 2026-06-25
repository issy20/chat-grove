package update

import (
	"encoding/json"
	"fmt"
	"time"

	persistencefs "github.com/issy20/chat-grove/internal/persistence/fs"
)

// cachedResult は `update-check.json` の中身。
type cachedResult struct {
	Latest    string    `json:"latest"`
	CheckedAt time.Time `json:"checked_at"`
}

// cacheFileName はキャッシュディレクトリ配下のファイル名。
const cacheFileName = "update-check.json"

// readCache は path から JSON を読み込んで cachedResult を返す。
// 不存在 / 破損は error。
func readCache(fs persistencefs.FS, path string) (cachedResult, error) {
	data, err := fs.ReadFile(path)
	if err != nil {
		return cachedResult{}, fmt.Errorf("update: read cache: %w", err)
	}
	var r cachedResult
	if err := json.Unmarshal(data, &r); err != nil {
		return cachedResult{}, fmt.Errorf("update: parse cache: %w", err)
	}
	return r, nil
}

// writeCache は cachedResult を path にアトミック書き込みする。
// パーミッション 0600 (ユーザのみ読み書き)。
//
// アトミック性: <path>.tmp に一度書いてから Rename する (POSIX 上は同 FS なら
// 原子的)。memfs の Rename もこれを満たす。
func writeCache(fs persistencefs.FS, path string, r cachedResult) error {
	data, err := json.Marshal(r)
	if err != nil {
		return fmt.Errorf("update: encode cache: %w", err)
	}
	tmp := path + ".tmp"
	if err := fs.WriteFile(tmp, data, 0o600); err != nil {
		return fmt.Errorf("update: write tmp cache: %w", err)
	}
	if err := fs.Rename(tmp, path); err != nil {
		return fmt.Errorf("update: rename cache: %w", err)
	}
	return nil
}
