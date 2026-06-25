package config

import (
	"os"
	"path/filepath"
	"runtime"
)

// LegacyMigrationDirs は旧プロダクト名 "veer" 時代のデータディレクトリ (oldDir) と
// 現行 "chat-grove" のデータディレクトリ (newDir) を解決して返す。
//
// ok=false のときは移行元を機械的に導出できない (CHATGROVE_HOME が任意パスを
// 指している等) ことを示し、呼び出し側はディレクトリ移行をスキップする。
//
// config と persistence は同一のベースディレクトリを共有するため、この 1 ペアの
// ディレクトリ移行で config.json・セッション・update キャッシュがまとめて移る。
func LegacyMigrationDirs() (newDir, oldDir string, ok bool, err error) {
	return legacyMigrationDirs(os.Getenv, runtime.GOOS)
}

// legacyMigrationDirs は [LegacyMigrationDirs] のテスト可能な実体。
func legacyMigrationDirs(env func(string) string, goos string) (newDir, oldDir string, ok bool, err error) {
	newDir, err = resolveDefaultBaseDir(env, goos)
	if err != nil {
		return "", "", false, err
	}
	// newDir の basename が "chat-grove" のときだけ、同じ親配下の "veer" を
	// 移行元として導出する。任意パス指定 (CHATGROVE_HOME) では導出しない。
	if filepath.Base(newDir) != "chat-grove" {
		return newDir, "", false, nil
	}
	oldDir = filepath.Join(filepath.Dir(newDir), "veer")
	return newDir, oldDir, true, nil
}
