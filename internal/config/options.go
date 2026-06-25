package config

import (
	"errors"
	"fmt"
	"path/filepath"

	"github.com/issy20/chat-grove/internal/config/keychain"
	persistencefs "github.com/issy20/chat-grove/internal/persistence/fs"
)

// errNoBaseDir はベースディレクトリが解決できなかった内部エラー。
// テストから errors.Is で判定するために sentinel として定義。
var errNoBaseDir = errors.New("config: no suitable base dir (set CHATGROVE_HOME, XDG_CONFIG_HOME, HOME, or APPDATA)")

// Option は [Manager] (`New`) の挙動を変更する Functional Options。
type Option func(*config)

// config は [New] が組み立てる Manager の内部設定。
//
// テストでは [WithFS] / [WithKeychain] / [WithBaseDir] / [WithVerifier] を
// 用いてフィールドを差し替え、実 I/O ゼロで Manager を組み立てられる。
type config struct {
	baseDir  string
	fs       persistencefs.FS
	keystore keychain.Keychain
	verifier Verifier
}

// defaultManagerConfig は本番デフォルトを返す。
//   - fs: OS ファイルシステム実装
//   - keystore: OS キーチェーン実装
//   - verifier: nil (Manager.Verify を使う場合は WithVerifier で注入が必要)
//   - baseDir: 未設定 (呼び出し側で resolveDefaultBaseDir を呼ぶ)
func defaultManagerConfig() config {
	return config{
		fs:       persistencefs.NewOS(),
		keystore: keychain.NewOS(),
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

// WithKeychain はキーチェーン実装を差し替える Option を返す。
// テストで [keychain.NewMem] を注入するために使う。
func WithKeychain(k keychain.Keychain) Option {
	return func(c *config) { c.keystore = k }
}

// WithVerifier は API キー検証実装を注入する Option を返す。
// 未指定の場合 [Manager.Verify] は [ErrVerifierNotConfigured] を返す。
func WithVerifier(v Verifier) Option {
	return func(c *config) { c.verifier = v }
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
