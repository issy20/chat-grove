package config

import (
	"fmt"
	"os"
	"runtime"

	"github.com/issy20/chat-grove/internal/config/keychain"
	persistencefs "github.com/issy20/chat-grove/internal/persistence/fs"
)

// Manager は config.json + キーチェーン + Verifier を集約した公開 API。
//
// 利用者は [New] でインスタンスを取得し、Snapshot/GetProvider/SetXxx/Verify 等を
// 通じて設定を読み書きする。Manager は内部状態への直接アクセスを提供せず、
// Snapshot を介したディープコピーで境界を強制する。
//
// Manager は単一プロセス内で並行アクセスされない前提で設計している
// (CLI ツールの想定ユースケース)。複数 goroutine から同時に Manager を
// 操作する場合は呼び出し側でロックを取ること。
type Manager struct {
	cfg      Config
	baseDir  string
	fs       persistencefs.FS
	keystore keychain.Keychain
	verifier Verifier
}

// New は Manager を構築する。
//
// 流れ:
//  1. [defaultManagerConfig] でデフォルト依存 (OS FS + OS Keychain) を取得
//  2. opts を順に適用
//  3. baseDir 未指定なら [resolveDefaultBaseDir] で OS / 環境変数から解決
//  4. <baseDir> を MkdirAll(0700) で確保
//  5. [loadConfig] で config.json を読み込む (不在ならデフォルト)
//
// 失敗ケース:
//   - baseDir 解決失敗: errNoBaseDir をラップしたエラー
//   - MkdirAll 失敗: [ErrIO] をラップしたエラー
//   - config.json 破損: [*CorruptedError] (errors.Is で [ErrCorrupted])
func New(opts ...Option) (*Manager, error) {
	c := defaultManagerConfig()
	for _, opt := range opts {
		opt(&c)
	}

	if c.baseDir == "" {
		base, err := resolveDefaultBaseDir(os.Getenv, runtime.GOOS)
		if err != nil {
			return nil, err
		}
		c.baseDir = base
	}

	if err := c.fs.MkdirAll(c.baseDir, 0o700); err != nil {
		return nil, fmt.Errorf("%w: create base dir %s: %v", ErrIO, c.baseDir, err)
	}

	cfg, err := loadConfig(c.fs, c.baseDir)
	if err != nil {
		return nil, err
	}

	return &Manager{
		cfg:      cfg,
		baseDir:  c.baseDir,
		fs:       c.fs,
		keystore: c.keystore,
		verifier: c.verifier,
	}, nil
}

// Snapshot は現在の設定のディープコピーを返す。
//
// 返却値の Maps は呼び出し側が自由に mutate しても Manager 内部状態に影響しない。
// nil マップは nil のまま (空マップに変換しない)。
func (m *Manager) Snapshot() Config {
	return Config{
		Version:   m.cfg.Version,
		Provider:  m.cfg.Provider,
		Providers: cloneProviderMap(m.cfg.Providers),
		Session:   m.cfg.Session,
		Update:    m.cfg.Update,
		Summary:   m.cfg.Summary,
		APIKeys:   cloneStringMap(m.cfg.APIKeys),
	}
}

// GetProvider は現在選択中のプロバイダー名を返す。未設定時は空文字列。
func (m *Manager) GetProvider() string { return m.cfg.Provider }

// cloneProviderMap は nil/空マップを保ったままディープコピーする。
// ProviderConfig は値型かつ参照フィールドを持たないため、shallow copy で十分。
func cloneProviderMap(src map[string]ProviderConfig) map[string]ProviderConfig {
	if src == nil {
		return nil
	}
	dst := make(map[string]ProviderConfig, len(src))
	for k, v := range src {
		dst[k] = v
	}
	return dst
}

// cloneStringMap は nil/空マップを保ったままコピーする。
func cloneStringMap(src map[string]string) map[string]string {
	if src == nil {
		return nil
	}
	dst := make(map[string]string, len(src))
	for k, v := range src {
		dst[k] = v
	}
	return dst
}
