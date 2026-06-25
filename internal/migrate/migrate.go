// Package migrate は旧プロダクト名 "veer" 時代のローカルデータを現行の
// "chat-grove" レイアウトへ一度だけ移行する処理を提供する。
//
// 対象は 2 つ:
//   - 設定/セッションディレクトリ ~/.config/veer → ~/.config/chat-grove
//     ([MigrateDir])
//   - OS キーチェーンのサービス名 veer → chat-grove ([MigrateKeys])
//
// いずれも [persistence/fs.FS] / [keychain.Keychain] インターフェース越しに
// 動作するため、in-memory 実装を注入して実 I/O ゼロでテストできる。
package migrate

import (
	"errors"
	"path/filepath"

	"github.com/issy20/chat-grove/internal/config/keychain"
	"github.com/issy20/chat-grove/internal/persistence/fs"
)

// MigrateDir は oldDir 配下のツリーを newDir へ再帰コピーし、成功後に oldDir を
// 削除する。次のいずれかに該当する場合は何もせず (false, nil) を返す:
//
//   - newDir が既に存在する (移行済み or 新規インストール)
//   - oldDir が存在しない、またはディレクトリでない
//
// 戻り値の bool は実際に移行を行ったかどうか。
func MigrateDir(fsys fs.FS, oldDir, newDir string) (bool, error) {
	// 新ディレクトリが既にあれば移行しない (上書き事故を防ぐ)。
	if _, err := fsys.Stat(newDir); err == nil {
		return false, nil
	}

	// 旧ディレクトリが無い / ファイルなら移行対象なし。
	oldInfo, err := fsys.Stat(oldDir)
	if err != nil || !oldInfo.IsDir() {
		return false, nil
	}

	if err := copyTree(fsys, oldDir, newDir); err != nil {
		return false, err
	}
	if err := fsys.RemoveAll(oldDir); err != nil {
		// コピーは完了しているので移行済みとして扱いつつエラーを返す。
		return true, err
	}
	return true, nil
}

// copyTree は src ディレクトリ配下をすべて dst へ再帰的に複製する。
func copyTree(fsys fs.FS, src, dst string) error {
	if err := fsys.MkdirAll(dst, 0o700); err != nil {
		return err
	}
	entries, err := fsys.ReadDir(src)
	if err != nil {
		return err
	}
	for _, e := range entries {
		srcPath := filepath.Join(src, e.Name())
		dstPath := filepath.Join(dst, e.Name())
		if e.IsDir() {
			if err := copyTree(fsys, srcPath, dstPath); err != nil {
				return err
			}
			continue
		}
		data, err := fsys.ReadFile(srcPath)
		if err != nil {
			return err
		}
		if err := fsys.WriteFile(dstPath, data, 0o600); err != nil {
			return err
		}
	}
	return nil
}

// MigrateKeys は providers の各キーを src キーチェーンから dst へ移し替える。
//
// 各 provider について:
//   - dst に既にキーがある → スキップ (上書きしない)
//   - src にキーが無い → スキップ
//   - src にあり dst に無い → dst へコピーし、src から削除
//
// 戻り値は実際に移行したキー数。src/dst のどちらかでエラーが起きた場合は
// それまでの移行数とともにエラーを返す (ベストエフォート)。
func MigrateKeys(src, dst keychain.Keychain, providers []string) (int, error) {
	migrated := 0
	for _, p := range providers {
		// dst に既にあるなら触らない。
		if _, err := dst.Get(p); err == nil {
			continue
		}
		val, err := src.Get(p)
		if err != nil {
			if errors.Is(err, keychain.ErrNotInKeychain) {
				continue
			}
			return migrated, err
		}
		if err := dst.Set(p, val); err != nil {
			return migrated, err
		}
		if err := src.Delete(p); err != nil {
			return migrated, err
		}
		migrated++
	}
	return migrated, nil
}
