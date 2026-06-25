// Package update は chat-grove のアップデートチェック / 通知 / `chatgrove update` 案内を
// 実装する。
//
// 本パッケージは GitHub Releases API (`/repos/<owner>/<repo>/releases/latest`)
// から `tag_name` を取得し、`~/.config/chat-grove/update-check.json` にキャッシュ
// (24h TTL) して、起動時にバナー表示や `chatgrove update` コマンドで案内する。
//
// 設計上の重要ポイント:
//
//   - すべての副作用 (HTTP / FS / 時刻 / 環境変数) は Functional Options で
//     注入し、`httptest` + `memfs` で完全ヘッドレステスト可能にする
//   - バックグラウンドチェックは fire-and-forget の goroutine で、エラーを
//     呑み込んで CLI 本体に絶対に影響しない
//   - `CHATGROVE_NO_UPDATE_CHECK=1` または開発ビルド (`version == "dev"`) は
//     チェックを完全スキップ
//   - SemVer 比較はシンプル実装 (1.2.3 形式のみ、pre-release は非対応)
//
// # 主要な型
//
//   - [Checker]: アップデートチェックの公開 API
//   - [Result]: [Checker.CheckSync] の戻り値
//   - [Option]: Functional Options
//
// # 利用パターン
//
//	checker := update.NewChecker(
//	    update.WithHTTPDoer(httpClient),
//	    update.WithReleaseURL("https://api.github.com/repos/issy20/chat-grove/releases/latest"),
//	)
//	checker.CheckInBackground(currentVersion)  // 起動時に呼ぶ (non-blocking)
//	if msg := checker.BannerMessage(currentVersion); msg != "" {
//	    fmt.Fprintln(os.Stderr, msg)
//	}
//	result, err := checker.CheckSync(ctx)       // `chatgrove update` で呼ぶ (同期)
//
// # テスト方法
//
// すべての依存は Option で差し替えられるため、`httptest.NewServer` を HTTP
// 先に注入し、`persistencefs.NewMem()` をキャッシュ FS に注入することで、
// 実 OS リソースゼロでフルフロー検証が可能。
//
// # エラー処理
//
//   - バックグラウンドチェック: すべてのエラーを無視 (CLI を停止させない)
//   - 同期チェック ([Checker.CheckSync]): error を返す (caller が表示)
//   - キャッシュ破損: [Checker.BannerMessage] は "" を返し、次回 [Checker.CheckInBackground] で上書きされる
package update
