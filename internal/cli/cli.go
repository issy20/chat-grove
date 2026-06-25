package cli

import (
	"io"
	"os"
	"time"

	"github.com/spf13/cobra"

	configpkg "github.com/issy20/chat-grove/internal/config"
	"github.com/issy20/chat-grove/internal/persistence"
	"github.com/issy20/chat-grove/internal/update"
)

// BuildInfo はビルド時に ldflags で注入されるメタ情報。
//
// 通常は `cmd/chatgrove/main.go` の package-level 変数 (version / commit / buildDate)
// を本構造体に詰め直して [WithBuildInfo] で注入する。
type BuildInfo struct {
	Version   string // 例: "1.2.3" or "dev"
	Commit    string // 例: "abc1234" or "unknown"
	BuildDate string // 例: "2026-05-15" or "unknown"
}

// Option は [NewRootCmd] の挙動を変更する Functional Option。
type Option func(*config)

// config は [NewRootCmd] 内で各サブコマンドが共有する内部依存。
type config struct {
	cfgMgr        *configpkg.Manager
	repo          persistence.Repository
	tuiRunner     TUIRunner
	stdout        io.Writer
	stderr        io.Writer
	clock         func() time.Time
	version       string
	buildInfo     BuildInfo
	updateChecker *update.Checker
}

// defaultConfig は本番デフォルト依存を返す。
//
//   - stdout / stderr: os.Stdout / os.Stderr (テストで上書き可能)
//   - clock: time.Now().UTC()
//   - cfgMgr / repo / tuiRunner / version: 未設定 (呼び出し側が注入)
func defaultConfig() config {
	return config{
		stdout: os.Stdout,
		stderr: os.Stderr,
		clock:  func() time.Time { return time.Now().UTC() },
	}
}

// WithConfigManager は config.Manager を注入する。
func WithConfigManager(m *configpkg.Manager) Option { return func(c *config) { c.cfgMgr = m } }

// WithRepository は persistence.Repository を注入する。
func WithRepository(r persistence.Repository) Option { return func(c *config) { c.repo = r } }

// WithTUIRunner は TUI 起動 hook を注入する。
// 未注入の場合 new/open コマンドは "TUI is not available" エラーを返す。
func WithTUIRunner(r TUIRunner) Option { return func(c *config) { c.tuiRunner = r } }

// WithStdout は通常出力先を差し替える (テストで bytes.Buffer 注入用)。
func WithStdout(w io.Writer) Option { return func(c *config) { c.stdout = w } }

// WithStderr はエラー出力先を差し替える。
func WithStderr(w io.Writer) Option { return func(c *config) { c.stderr = w } }

// WithClock は時刻ソースを差し替える。
func WithClock(f func() time.Time) Option { return func(c *config) { c.clock = f } }

// WithVersion はバージョン文字列を注入する (ldflags 経由想定)。
// 空文字なら version コマンドは "dev" を出力する。
func WithVersion(v string) Option { return func(c *config) { c.version = v } }

// WithBuildInfo は version/commit/buildDate を含むビルドメタを注入する。
// 注入されたフィールドは `chatgrove version --verbose` で表示される。
func WithBuildInfo(b BuildInfo) Option { return func(c *config) { c.buildInfo = b } }

// WithUpdateChecker は起動バナー / `chatgrove update` で使う [update.Checker] を注入する。
// 未注入時はバナーが出ず、`chatgrove update` は起動エラーになる。
func WithUpdateChecker(ch *update.Checker) Option { return func(c *config) { c.updateChecker = ch } }

// NewRootCmd は chat-grove の root cobra コマンドを構築する。
//
// 戻り値の `*cobra.Command` は SilenceErrors / SilenceUsage が両方 true で、
// エラー表示は各サブコマンドの中で `printErr` を使って明示的に行う。
func NewRootCmd(opts ...Option) *cobra.Command {
	c := defaultConfig()
	for _, opt := range opts {
		opt(&c)
	}

	root := &cobra.Command{
		Use:           "chatgrove",
		Short:         "chat-grove — AI 知識ツリー CLI",
		Long:          "chat-grove は AI との対話を知識ツリーとして構築する CLI ツールです。",
		SilenceErrors: true,
		SilenceUsage:  true,
		// 引数が来た場合は cobra のサブコマンドルックアップに任せ、不一致なら
		// unknown command エラーを返す。引数なしならヘルプ表示。
		Args: cobra.NoArgs,
		RunE: func(cmd *cobra.Command, args []string) error {
			return cmd.Help()
		},
	}
	root.SetOut(c.stdout)
	root.SetErr(c.stderr)

	// --version グローバルフラグ: version サブコマンドと同等出力
	root.Flags().BoolP("version", "V", false, "chat-grove のバージョンを表示する")
	origRunE := root.RunE
	root.RunE = func(cmd *cobra.Command, args []string) error {
		if v, _ := cmd.Flags().GetBool("version"); v {
			printRaw(cmd.OutOrStdout(), "%s\n", versionString(&c))
			return nil
		}
		return origRunE(cmd, args)
	}

	root.AddCommand(newVersionCmd(&c))
	root.AddCommand(newConfigCmd(&c))
	root.AddCommand(newSessionsCmd(&c))
	root.AddCommand(newExportCmd(&c))
	root.AddCommand(newNewCmd(&c))
	root.AddCommand(newOpenCmd(&c))
	root.AddCommand(newUpdateCmd(&c))

	attachBanner(root, &c, nil)
	return root
}
