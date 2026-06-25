package config

import (
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"path/filepath"

	persistencefs "github.com/issy20/chat-grove/internal/persistence/fs"
)

// configFileName は baseDir 直下に置かれる設定ファイル名。
const configFileName = "config.json"

// configJSONPath は baseDir 直下の config.json のフルパスを返す。
func configJSONPath(baseDir string) string {
	return filepath.Join(baseDir, configFileName)
}

// loadConfig は <baseDir>/config.json を読み込み、デフォルト値とマージした
// [Config] を返す。
//
// 動作仕様:
//   - ファイル不在: [defaultConfig] をそのまま返す (エラーなし)
//   - 部分 JSON: 明示されたフィールドだけを上書き、未指定はデフォルトのまま
//     (encoding/json が既存値を保持する性質を利用)
//   - 破損 JSON: [*CorruptedError] (errors.Is(err, [ErrCorrupted]) が true)
//
// I/O エラーは [ErrIO] でラップして返す。
func loadConfig(filesys persistencefs.FS, baseDir string) (Config, error) {
	path := configJSONPath(baseDir)
	data, err := filesys.ReadFile(path)
	if err != nil {
		if errors.Is(err, os.ErrNotExist) {
			return defaultConfig(), nil
		}
		return Config{}, fmt.Errorf("%w: read %s: %v", ErrIO, path, err)
	}

	cfg := defaultConfig()
	if err := json.Unmarshal(data, &cfg); err != nil {
		return Config{}, &CorruptedError{Path: path, Reason: err.Error()}
	}
	return cfg, nil
}

// saveConfig は cfg を <baseDir>/config.json にアトミックに書き込む。
//
// 書き込みは tmp ファイル + Rename パターンで行い、rename 失敗時は tmp を
// best-effort で削除する。パーミッションは 0600。
//
// I/O エラーは [ErrIO] でラップして返す。
func saveConfig(filesys persistencefs.FS, baseDir string, cfg Config) error {
	data, err := json.MarshalIndent(cfg, "", "  ")
	if err != nil {
		// 通常起こり得ない (Config は marshal 可能な型のみで構成)
		return fmt.Errorf("%w: marshal: %v", ErrIO, err)
	}
	return writeAtomic(filesys, configJSONPath(baseDir), data, 0o600)
}

// writeAtomic は finalPath に対し tmp + Rename でアトミックに書き込む。
// rename 失敗時は tmp ファイルを best-effort で削除する。
//
// persistence パッケージにも同等のヘルパがあるが、パッケージ独立性を保つため
// 本パッケージ内に小さなコピーを持つ (将来 fs パッケージに集約する余地あり)。
func writeAtomic(filesys persistencefs.FS, finalPath string, data []byte, perm os.FileMode) error {
	tmp := finalPath + ".tmp"
	if err := filesys.WriteFile(tmp, data, perm); err != nil {
		return fmt.Errorf("%w: write tmp %s: %v", ErrIO, tmp, err)
	}
	if err := filesys.Rename(tmp, finalPath); err != nil {
		_ = filesys.Remove(tmp) // best-effort cleanup
		return fmt.Errorf("%w: rename %s -> %s: %v", ErrIO, tmp, finalPath, err)
	}
	return nil
}
