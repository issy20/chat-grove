package persistence

import (
	"crypto/rand"
	"errors"
	"fmt"
	"io"
	"path/filepath"
	"time"

	persistencefs "github.com/issy20/chat-grove/internal/persistence/fs"
)

// errNoBaseDir はベースディレクトリが解決できなかった内部エラー。
// テストから errors.Is で判定するために sentinel として定義。
var errNoBaseDir = errors.New("persistence: no suitable base dir (set CHATGROVE_HOME, XDG_CONFIG_HOME, HOME, or APPDATA)")

// Option は [NewFileRepository] の挙動を変更する Functional Options。
type Option func(*config)

// config は [NewFileRepository] が組み立てる内部設定。
type config struct {
	baseDir string
	fs      persistencefs.FS
	clock   func() time.Time
	rand    io.Reader
}

// defaultConfig は本番デフォルトを返す。
//   - fs: OS ファイルシステム実装
//   - clock: time.Now().UTC()
//   - rand: crypto/rand.Reader
//   - baseDir: 未設定 (呼び出し側で resolveDefaultBaseDir を呼ぶ)
func defaultConfig() config {
	return config{
		fs:    persistencefs.NewOS(),
		clock: func() time.Time { return time.Now().UTC() },
		rand:  rand.Reader,
	}
}

// WithBaseDir はベースディレクトリを明示的に指定する Option を返す。
// 環境変数や OS 既定よりも優先される。
func WithBaseDir(path string) Option {
	return func(c *config) { c.baseDir = path }
}

// WithFS はファイルシステム実装を差し替える Option を返す。
// テストで [persistence/fs.NewMem] を注入するために使う。
func WithFS(f persistencefs.FS) Option {
	return func(c *config) { c.fs = f }
}

// WithClock は時刻ソースを差し替える Option を返す。
func WithClock(c func() time.Time) Option {
	return func(cfg *config) { cfg.clock = c }
}

// WithRandomSource は SessionID 生成用の乱数源を差し替える Option を返す。
func WithRandomSource(r io.Reader) Option {
	return func(c *config) { c.rand = r }
}

// resolveDefaultBaseDir は env と goos に基づいてデフォルトのベースディレクトリを
// 解決する。優先順位:
//  1. CHATGROVE_HOME (全 OS 共通、最優先)
//  2. Windows: APPDATA/chat-grove
//  3. その他: XDG_CONFIG_HOME/chat-grove
//  4. その他: HOME/.config/chat-grove
//
// どれにもマッチしない場合は errNoBaseDir をラップしたエラーを返す。
func resolveDefaultBaseDir(env func(string) string, goos string) (string, error) {
	if h := env("CHATGROVE_HOME"); h != "" {
		return h, nil
	}
	if goos == "windows" {
		if a := env("APPDATA"); a != "" {
			return filepath.Join(a, "chat-grove"), nil
		}
		return "", fmt.Errorf("%w: APPDATA not set on Windows", errNoBaseDir)
	}
	if x := env("XDG_CONFIG_HOME"); x != "" {
		return filepath.Join(x, "chat-grove"), nil
	}
	if h := env("HOME"); h != "" {
		return filepath.Join(h, ".config", "chat-grove"), nil
	}
	return "", errNoBaseDir
}
