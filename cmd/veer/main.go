// veer は知識ツリー型 AI CLI ツールのエントリポイント。
//
// 本 main は依存をすべて構築して [cli.NewRootCmd] に注入するだけで、
// ロジックは internal/cli 以下に閉じる。
package main

import (
	"context"
	"fmt"
	"os"

	"github.com/issy20/veer/internal/cli"
	configpkg "github.com/issy20/veer/internal/config"
	"github.com/issy20/veer/internal/persistence"
	providerpkg "github.com/issy20/veer/internal/provider"
	"github.com/issy20/veer/internal/provider/registry"
	"github.com/issy20/veer/internal/tui"
)

// version はビルド時に ldflags で注入される (例: `-ldflags "-X main.version=1.2.3"`)。
// 開発ビルドでは空のままで、cli パッケージが "dev" を表示する。
var version string

// configAdapter は *configpkg.Manager を registry.ConfigSource にアダプトする。
type configAdapter struct{ mgr *configpkg.Manager }

func (a configAdapter) GetProvider() string                   { return a.mgr.GetProvider() }
func (a configAdapter) GetAPIKey(name string) (string, error) { return a.mgr.GetAPIKey(name) }
func (a configAdapter) Snapshot() configpkg.Config            { return a.mgr.Snapshot() }

func main() {
	if err := run(); err != nil {
		os.Exit(1)
	}
}

func run() error {
	httpDoer := providerpkg.NewHTTPClient()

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

	cmd := cli.NewRootCmd(
		cli.WithConfigManager(cfgMgr),
		cli.WithRepository(repo),
		cli.WithTUIRunner(tuiRunner),
		cli.WithVersion(version),
	)
	return cmd.Execute()
}
