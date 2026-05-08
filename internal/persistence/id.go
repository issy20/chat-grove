package persistence

import (
	"encoding/hex"
	"io"
	"time"
)

// idRandBytes は SessionID のランダム部分のバイト数 (8バイト = 16文字 hex)。
const idRandBytes = 4 // hex で 8 文字になる

// generateID は "YYYY-MM-DD_<random8hex>" 形式の SessionID を生成する。
//
// 日付部分は clock の戻り値を UTC で、ランダム部分は rand から idRandBytes バイト
// 読んで hex エンコードする。rand が必要バイト数を返せない場合はそのエラーを伝播。
func generateID(clock func() time.Time, rand io.Reader) (string, error) {
	buf := make([]byte, idRandBytes)
	if _, err := io.ReadFull(rand, buf); err != nil {
		return "", err
	}
	date := clock().UTC().Format("2006-01-02")
	return date + "_" + hex.EncodeToString(buf), nil
}

// validateID は SessionID がパストラバーサル等の攻撃に使われない安全な文字列か
// を検証する。許可文字は a-z, A-Z, 0-9, '-', '_' のみ。空文字 / "." / ".." も拒否。
func validateID(id string) error {
	if id == "" || id == "." || id == ".." {
		return &InvalidIDError{ID: id}
	}
	for _, r := range id {
		switch {
		case r >= 'a' && r <= 'z':
		case r >= 'A' && r <= 'Z':
		case r >= '0' && r <= '9':
		case r == '-' || r == '_':
		default:
			return &InvalidIDError{ID: id}
		}
	}
	return nil
}
