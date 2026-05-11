package cli

import "context"

// TUIRunner は TUI 起動の境界インターフェース。本パッケージは実装を持たず、
// `tui` spec で実装される。`cli.WithTUIRunner` で注入されない場合、
// new/open コマンドは "TUI is not available" エラーで終了する。
//
// Run はブロッキング呼び出し: TUI が終了するまで return しない。
// ctx のキャンセルで TUI 側がクリーンアップして抜ける契約。
type TUIRunner interface {
	Run(ctx context.Context, opts RunOpts) error
}

// RunOpts は TUI 起動時のパラメータ。
//
//   - IsNew=true  : 新規セッションを作って開始 (SessionID は無視)
//   - IsNew=false : SessionID で指定された既存セッションを再開
type RunOpts struct {
	IsNew     bool
	SessionID string
}
