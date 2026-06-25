package tui

import (
	"io"
	"os"
	"time"

	configpkg "github.com/issy20/chat-grove/internal/config"
	"github.com/issy20/chat-grove/internal/domain"
	"github.com/issy20/chat-grove/internal/persistence"
	"github.com/issy20/chat-grove/internal/provider/registry"
)

// Option は [NewRunner] の挙動を変更する Functional Option。
type Option func(*runnerConfig)

// runnerConfig は [NewRunner] が組み立てる内部依存セット。
//
// 必須フィールド (resolver / repo / cfgMgr) が欠ける場合、[NewRunner] が
// エラーを返す。任意フィールドは [defaultRunnerConfig] で初期化される。
type runnerConfig struct {
	resolver registry.Resolver
	repo     persistence.Repository
	cfgMgr   *configpkg.Manager
	clock    func() time.Time
	idGen    domain.IDGenerator
	input    io.Reader
	output   io.Writer
}

// defaultRunnerConfig は任意フィールドにデフォルト値を入れた config を返す。
//
//   - clock: time.Now().UTC()
//   - idGen: 1 から始まる単調増加カウンタ (本 config 固有のカウンタを closure に保持)
//   - input: os.Stdin
//   - output: os.Stdout
//
// 必須フィールド (resolver / repo / cfgMgr) は nil。
func defaultRunnerConfig() runnerConfig {
	var counter domain.NodeID
	return runnerConfig{
		clock: func() time.Time { return time.Now().UTC() },
		idGen: func() domain.NodeID {
			counter++
			return counter
		},
		input:  os.Stdin,
		output: os.Stdout,
	}
}

// WithResolver は provider 解決に使う [registry.Resolver] を注入する (必須)。
func WithResolver(r registry.Resolver) Option {
	return func(c *runnerConfig) { c.resolver = r }
}

// WithRepository はセッション永続化に使う [persistence.Repository] を注入する (必須)。
func WithRepository(r persistence.Repository) Option {
	return func(c *runnerConfig) { c.repo = r }
}

// WithConfigManager は provider 名 / summary.auto 取得に使う
// [config.Manager] を注入する (必須)。
func WithConfigManager(m *configpkg.Manager) Option {
	return func(c *runnerConfig) { c.cfgMgr = m }
}

// WithClock は時刻ソースを差し替える (テスト用)。
func WithClock(f func() time.Time) Option {
	return func(c *runnerConfig) { c.clock = f }
}

// WithIDGenerator は NodeID 採番関数を差し替える (テスト用)。
func WithIDGenerator(g domain.IDGenerator) Option {
	return func(c *runnerConfig) { c.idGen = g }
}

// WithInput は TUI への入力ソースを差し替える (テストで bytes.Buffer 注入用)。
func WithInput(r io.Reader) Option {
	return func(c *runnerConfig) { c.input = r }
}

// WithOutput は TUI の出力先を差し替える (テストで bytes.Buffer 注入用)。
func WithOutput(w io.Writer) Option {
	return func(c *runnerConfig) { c.output = w }
}
