package tui

import (
	"context"
	"errors"
	"fmt"

	"github.com/issy20/chat-grove/internal/cli"
	configpkg "github.com/issy20/chat-grove/internal/config"
	"github.com/issy20/chat-grove/internal/domain"
	"github.com/issy20/chat-grove/internal/provider"

	tea "github.com/charmbracelet/bubbletea"
)

// errMissingResolver は WithResolver が指定されていないときに返す sentinel。
var errMissingResolver = errors.New("tui: WithResolver is required")

// errMissingRepository は WithRepository が指定されていないときに返す sentinel。
var errMissingRepository = errors.New("tui: WithRepository is required")

// errMissingConfigManager は WithConfigManager が指定されていないときに返す sentinel。
var errMissingConfigManager = errors.New("tui: WithConfigManager is required")

// Runner は chat-grove の TUI 起動エントリ。[cli.TUIRunner] を満たす。
//
// 構築は [NewRunner] のみ。Run はブロッキング呼び出しで、TUI が終了するまで
// return しない。
type Runner struct {
	cfg runnerConfig
}

// NewRunner は Functional Options から Runner を構築する。
//
// 必須オプション (resolver / repo / cfgMgr) のいずれかが欠けていると、
// 対応する sentinel エラーを返し Runner は生成されない。
func NewRunner(opts ...Option) (*Runner, error) {
	c := defaultRunnerConfig()
	for _, opt := range opts {
		opt(&c)
	}
	if c.resolver == nil {
		return nil, errMissingResolver
	}
	if c.repo == nil {
		return nil, errMissingRepository
	}
	if c.cfgMgr == nil {
		return nil, errMissingConfigManager
	}
	return &Runner{cfg: c}, nil
}

// Run は TUI を起動する。
//
// 流れ:
//  1. setupModel で provider 解決 + セッションロード / 新規作成
//  2. tea.NewProgram で Bubble Tea プログラムを起動
//  3. ctx のキャンセルで終了するよう tea.WithContext を指定
//  4. Run() がブロックし、TUI 終了で return
func (r *Runner) Run(ctx context.Context, runOpts cli.RunOpts) error {
	m, err := r.setupModel(ctx, runOpts)
	if err != nil {
		return err
	}
	prog := tea.NewProgram(
		m,
		tea.WithContext(ctx),
		tea.WithInput(r.cfg.input),
		tea.WithOutput(r.cfg.output),
		tea.WithAltScreen(),
	)
	if _, err := prog.Run(); err != nil {
		return fmt.Errorf("tui: program failed: %w", err)
	}
	return nil
}

// setupModel は provider 解決 + セッション準備を行い Model を返す。
//
// 失敗ケース:
//   - cfgMgr.GetProvider() が空 → "provider が設定されていません" エラー
//   - resolver.Get がエラー → "apikey.<provider> が設定されていません" or wrap
//   - runOpts.IsNew=false で LoadSession 失敗 → エラー伝播
func (r *Runner) setupModel(ctx context.Context, runOpts cli.RunOpts) (Model, error) {
	provName := r.cfg.cfgMgr.GetProvider()
	if provName == "" {
		return Model{}, fmt.Errorf("provider が設定されていません。chatgrove config set provider <name> を実行してください")
	}
	p, err := r.cfg.resolver.Get(provName)
	if err != nil {
		if errors.Is(err, configpkg.ErrKeyNotSet) {
			return Model{}, fmt.Errorf("apikey.%s が設定されていません。chatgrove config set apikey.%s <key> を実行してください", provName, provName)
		}
		var pe *provider.ProviderError
		if errors.As(err, &pe) {
			return Model{}, fmt.Errorf("プロバイダー %q を解決できません: %w", provName, err)
		}
		return Model{}, fmt.Errorf("プロバイダー解決に失敗しました: %w", err)
	}

	modelName := ""
	if pc, ok := r.cfg.cfgMgr.Snapshot().Providers[provName]; ok {
		modelName = pc.Model
	}

	var (
		session   *domain.Session
		sessionID string
	)
	if runOpts.IsNew {
		id, err := r.cfg.repo.NewSessionID()
		if err != nil {
			return Model{}, fmt.Errorf("セッション ID 採番失敗: %w", err)
		}
		s, err := domain.NewSession(
			"無題",
			domain.WithClock(r.cfg.clock),
			domain.WithIDGenerator(r.cfg.idGen),
		)
		if err != nil {
			return Model{}, fmt.Errorf("セッション作成失敗: %w", err)
		}
		if err := r.cfg.repo.SaveSession(id, s); err != nil {
			return Model{}, fmt.Errorf("セッション初回保存失敗: %w", err)
		}
		session = s
		sessionID = id
	} else {
		s, err := r.cfg.repo.LoadSession(runOpts.SessionID)
		if err != nil {
			return Model{}, err
		}
		session = s
		sessionID = runOpts.SessionID
	}

	return newModel(ctx, p, r.cfg.repo, r.cfg.cfgMgr, r.cfg.clock, r.cfg.idGen, session, sessionID, modelName), nil
}
