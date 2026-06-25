// Package cli は chat-grove の CLI 層を実装する。
//
// 利用者 (`cmd/chatgrove/main.go`) は本番依存を構築して [NewRootCmd] に注入し、
// 戻り値の `*cobra.Command` の `Execute()` で全サブコマンドを起動する。
// 本パッケージはドメインロジックを持たず、引数パース → 既存レイヤ
// (config / persistence / provider) のメソッド呼び出し → 結果整形 → 出力
// だけを担当する。
//
// # 主要コマンド一覧
//
//   - chatgrove config get / set / unset / verify     - 設定値と API キーの管理
//   - chatgrove sessions / sessions rm                - セッション一覧と削除
//   - chatgrove export <id> [--no-log]                 - セッションを Markdown 出力
//   - chatgrove new / open [<id>]                      - TUI 起動 (TUIRunner 注入時のみ)
//   - chatgrove version [--verbose]                    - バージョン表示
//
// # 依存注入
//
// すべての依存は [Option] (Functional Options) で注入する。
// 本番では `cmd/chatgrove/main.go` が以下を構築:
//
//	cmd := cli.NewRootCmd(
//	    cli.WithConfigManager(cfgMgr),
//	    cli.WithRepository(repo),
//	    cli.WithTUIRunner(tuiImpl),  // tui spec 完成後に有効化
//	    cli.WithVersion(version),    // ldflags 注入想定
//	)
//	if err := cmd.Execute(); err != nil { os.Exit(1) }
//
// # TUIRunner の注入方法
//
// TUI 本体は別パッケージ (`internal/tui` 想定) で実装され、本パッケージの
// [TUIRunner] interface を満たす型を [WithTUIRunner] 経由で渡す。本 spec の
// 段階では nil でビルド可能で、`chatgrove new` / `chatgrove open` 実行時に
// "TUI is not available in this build" エラーで終了する。
//
// # テスト方法
//
// 全コマンドは `bytes.Buffer` を `WithStdout` / `WithStderr` に渡し、
// memfs + memkc + httptest を組み合わせることで実 OS リソースゼロで
// end-to-end 検証できる。詳細は `Example_configGet` と
// `TestIntegration_SetAndVerifyAPIKey` を参照。
//
// # 出力フォーマット
//
//   - 成功: `✓ <メッセージ>`  (printOK)
//   - 警告: `⚠ <メッセージ>`  (printWarn)  (例: キーチェーンフォールバック)
//   - エラー: `✗ <メッセージ>` (printErr に stderr へ)
//
// `chatgrove config verify` は provider レイヤの sentinel エラーを 8 種類の
// 日本語メッセージに変換する (401 認証エラー / レート制限 / サーバエラー /
// ネットワーク / 不正レスポンス / 未知プロバイダー / キー未設定 /
// Verifier 未設定)。
package cli
