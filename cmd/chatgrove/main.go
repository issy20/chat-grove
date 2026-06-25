// chat-grove は知識ツリー型 AI CLI ツールのエントリポイント。
//
// 本 main は依存をすべて構築して [cli.NewRootCmd] に注入するだけで、
// ロジックは internal/cli 以下に閉じる。
package main

import (
	"context"
	"fmt"
	"os"

	"github.com/issy20/chat-grove/internal/cli"
	configpkg "github.com/issy20/chat-grove/internal/config"
	"github.com/issy20/chat-grove/internal/config/keychain"
	"github.com/issy20/chat-grove/internal/migrate"
	"github.com/issy20/chat-grove/internal/persistence"
	persistencefs "github.com/issy20/chat-grove/internal/persistence/fs"
	providerpkg "github.com/issy20/chat-grove/internal/provider"
	"github.com/issy20/chat-grove/internal/provider/registry"
	"github.com/issy20/chat-grove/internal/tui"
	"github.com/issy20/chat-grove/internal/update"
)

// ldflags 注入用のビルドメタ。例:
//
//	go build -ldflags "-X main.version=1.2.3 -X main.commit=abc1234 -X main.buildDate=2026-05-13"
//
// 開発ビルドでは空のまま (`cli.BuildInfo` で "dev" / "unknown" にフォールバック)。
var (
	version   string
	commit    string
	buildDate string
)

// configAdapter は *configpkg.Manager を registry.ConfigSource にアダプトする。
type configAdapter struct{ mgr *configpkg.Manager }

func (a configAdapter) GetProvider() string                   { return a.mgr.GetProvider() }
func (a configAdapter) GetAPIKey(name string) (string, error) { return a.mgr.GetAPIKey(name) }
func (a configAdapter) Snapshot() configpkg.Config            { return a.mgr.Snapshot() }

// coalesce は s が空文字なら fallback を返す。
func coalesce(s, fallback string) string {
	if s == "" {
		return fallback
	}
	return s
}

// migrateLegacyDir は旧 "veer" データディレクトリを現行 "chat-grove" へ移行する。
// 実際に移行した場合のみ true を返す。失敗してもベストエフォートで起動を続ける。
func migrateLegacyDir() bool {
	newDir, oldDir, ok, err := configpkg.LegacyMigrationDirs()
	if err != nil || !ok {
		return false
	}
	migrated, err := migrate.MigrateDir(persistencefs.NewOS(), oldDir, newDir)
	if err != nil {
		fmt.Fprintf(os.Stderr, "warning: 旧データディレクトリの移行に失敗しました: %v\n", err)
	}
	if migrated {
		fmt.Fprintf(os.Stderr, "%s から %s へ設定とセッションを移行しました\n", oldDir, newDir)
	}
	return migrated
}

// migrateLegacyKeys は旧サービス名のキーチェーンエントリを現行サービスへ移す。
// 候補プロバイダーはビルトイン + 設定済みプロバイダー。失敗してもベストエフォート。
func migrateLegacyKeys(snap configpkg.Config) {
	n, err := migrate.MigrateKeys(keychain.NewOSLegacy(), keychain.NewOS(), migrationCandidates(snap))
	if err != nil {
		fmt.Fprintf(os.Stderr, "warning: キーチェーンの移行に失敗しました: %v\n", err)
		return
	}
	if n > 0 {
		fmt.Fprintf(os.Stderr, "前バージョンから %d 件の API キーを移行しました\n", n)
	}
}

// migrationCandidates はキー移行の候補プロバイダー名を返す
// (ビルトイン claude/openai/gemini + 設定中の provider + Providers マップのキー)。
func migrationCandidates(snap configpkg.Config) []string {
	set := map[string]bool{"claude": true, "openai": true, "gemini": true}
	if snap.Provider != "" {
		set[snap.Provider] = true
	}
	for name := range snap.Providers {
		set[name] = true
	}
	out := make([]string, 0, len(set))
	for name := range set {
		out = append(out, name)
	}
	return out
}

func main() {
	if err := run(); err != nil {
		os.Exit(1)
	}
}

func run() error {
	httpDoer := providerpkg.NewHTTPClient()

	// 旧プロダクト名 "veer" 時代のデータディレクトリを現行 "chat-grove" へ
	// 一度だけ移行する。config.New が新ディレクトリを作る前に実行する必要がある。
	dirMigrated := migrateLegacyDir()

	// Verifier は cfgMgr 構築前に必要だが Resolver は cfgMgr を必要とする
	// (chicken-and-egg)。closure が cfgMgr 変数の最新値を参照することで解決。
	var cfgMgr *configpkg.Manager
	verifier := configpkg.VerifierFunc(func(ctx context.Context, provider, key string) error {
		if cfgMgr == nil {
			return fmt.Errorf("internal: config manager not yet initialized")
		}
		r := registry.Default(httpDoer, configAdapter{mgr: cfgMgr})
		return registry.NewVerifier(r).Verify(ctx, provider, key)
	})

	cfgMgr, err := configpkg.New(configpkg.WithVerifier(verifier))
	if err != nil {
		fmt.Fprintf(os.Stderr, "failed to initialize config: %v\n", err)
		return err
	}

	// ディレクトリ移行が走った初回起動時のみ、旧サービス名のキーチェーン
	// エントリも移行する (毎回 OS キーチェーンへ問い合わせないためゲートする)。
	if dirMigrated {
		migrateLegacyKeys(cfgMgr.Snapshot())
	}

	repo, err := persistence.NewFileRepository()
	if err != nil {
		fmt.Fprintf(os.Stderr, "failed to initialize repository: %v\n", err)
		return err
	}

	resolver := registry.Default(httpDoer, configAdapter{mgr: cfgMgr})
	tuiRunner, err := tui.NewRunner(
		tui.WithResolver(resolver),
		tui.WithRepository(repo),
		tui.WithConfigManager(cfgMgr),
	)
	if err != nil {
		fmt.Fprintf(os.Stderr, "failed to initialize TUI: %v\n", err)
		return err
	}

	buildInfo := cli.BuildInfo{
		Version:   coalesce(version, "dev"),
		Commit:    coalesce(commit, "unknown"),
		BuildDate: coalesce(buildDate, "unknown"),
	}

	checker := update.NewChecker(
		update.WithHTTPDoer(httpDoer),
	)
	// 起動時のバックグラウンドチェックを発火 (fire-and-forget)
	checker.CheckInBackground(buildInfo.Version)

	cmd := cli.NewRootCmd(
		cli.WithConfigManager(cfgMgr),
		cli.WithRepository(repo),
		cli.WithTUIRunner(tuiRunner),
		cli.WithBuildInfo(buildInfo),
		cli.WithUpdateChecker(checker),
		cli.WithVersion(buildInfo.Version),
	)
	return cmd.Execute()
}
