// Package tui は chat-grove のフルスクリーン Terminal User Interface を実装する。
//
// 本パッケージは [Bubble Tea] (Elm Architecture) を採用し、`internal/cli` で
// 定義された [cli.TUIRunner] interface を満たす [Runner] を公開する。
// 本番では `cmd/chatgrove/main.go` が [NewRunner] を構築し
// `cli.WithTUIRunner(...)` 経由で注入することで `chatgrove new` / `chatgrove open` の
// 実体が起動する。
//
// [Bubble Tea]: https://github.com/charmbracelet/bubbletea
//
// # 主要コンポーネント
//
//   - [Runner]: cli.TUIRunner を満たす起動エントリ。Run はブロッキング呼び出し
//   - Model (非公開): UI / セッション / 進行中 cmd の単一状態源
//   - Update (非公開): tea.Msg を受けて状態遷移 + tea.Cmd を返す
//   - View (非公開): Model から最終文字列を生成 ([Lip Gloss] でレイアウト)
//   - tea.Cmd 群 (非公開): Provider.Chat / Repository.SaveSession / Summarize を
//     非同期化したラッパ
//
// [Lip Gloss]: https://github.com/charmbracelet/lipgloss
//
// # 依存注入
//
// すべての依存は [Option] (Functional Options) で注入する:
//
//	r, err := tui.NewRunner(
//	    tui.WithResolver(resolver),       // 必須: provider 解決
//	    tui.WithRepository(repo),         // 必須: セッション永続化
//	    tui.WithConfigManager(cfgMgr),    // 必須: provider 名 / summary.auto 取得
//	    tui.WithClock(clock),             // 任意: time.Now().UTC()
//	    tui.WithIDGenerator(idGen),       // 任意: 単調増加カウンタ
//	    tui.WithInput(stdin),             // 任意: テスト用 bytes.Buffer
//	    tui.WithOutput(stdout),           // 任意: テスト用 bytes.Buffer
//	)
//
// 必須依存が欠ける場合 [NewRunner] はエラーを返す。
//
// # 入出力フロー
//
// 1 ターン分の流れ:
//
//  1. ユーザが入力欄でテキスト入力 + Enter
//  2. Update が parseInput で `/` コマンドかチャットかを判定
//  3. チャット送信なら chatCmd を tea.Cmd で発火 (Provider.Chat 非同期実行)
//  4. chatReplyMsg を受信 → assistant message を Session に追加 → saveCmd 発火
//  5. saveDoneMsg を受信 → 何もしない (失敗時のみ flash 表示)
//  6. ノード移動操作の前には自動要約 cmd (summary.auto=true 時のみ)
//
// # テスト方法
//
// 純粋関数 (parseInput / flattenTree / computeLayout / renderHelp) は
// table-driven テスト。Model.Update は値型遷移なので old/new Model を
// 直接比較。tea.NewProgram の起動を含む統合テストは tea.WithInput /
// tea.WithOutput に bytes.Buffer を注入することで実 TTY を必要とせず
// ヘッドレスで実行できる。
//
// # エラー処理
//
//   - プロバイダー未設定 / API キー未設定 (TUI 起動前): Runner.Run が error を
//     返し、TUI を起動しない
//   - AI 通信エラー (TUI 起動後): chat 下部の flash に分類済み日本語メッセージ
//   - 保存失敗: flash に `⚠ 自動保存失敗: ...` を 5 秒表示
//   - 想定外 panic: tea.Program 内で recover し、wrap して return
package tui
