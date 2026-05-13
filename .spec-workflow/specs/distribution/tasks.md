# Tasks Document — distribution

> **TDD 実施方針 (t_wada 流)**
> 各タスクは Red → Green → Refactor で進行。Test cases 欄に列挙したシナリオを 1 件ずつ消化する。
>
> **共通の前提**:
> - 実 OS リソース (実 HTTP / 実ファイルシステム) は使わず、`httptest` + `memfs` + `bytes.Buffer` で完結
> - 純粋関数 (compareSemver / BuildUpdateMessage) は table-driven テスト
> - HTTP / FS / Clock / Env はすべて Functional Options で注入
> - 各タスク完了時に `go test -race -cover ./internal/update/... ./internal/cli/...` でカバレッジ確認 (update 90%+, cli 追加分 85%+)
> - Makefile / GitHub Actions / Homebrew / npm / README はテスト不要のファイル雛形 (`make -n release` 等で構文確認)

---

## Phase 1: 基盤 (純粋関数 + パッケージ skeleton)

- [x] 1. `internal/update` パッケージ skeleton + doc.go
  - File: `internal/update/doc.go`
  - パッケージ概要 (他 spec と同書式: 概要 / 主要型 / 利用パターン / テスト方法 / エラー処理)
  - Purpose: 後続タスクの土台
  - _Leverage: net/http, encoding/json, persistencefs.FS_
  - _Requirements: 1.1, 1.7_
  - _Test cases:_
    - `go build ./...` が通る
    - `go vet ./internal/update/...` クリーン
    - `go doc github.com/issy20/veer/internal/update` で概要が表示される
  - _Prompt: Implement the task for spec distribution, first run spec-workflow-guide to get the workflow guide then implement the task: Role: Go パッケージ基盤を整える開発者 | Task: doc.go を作成し他 spec (domain/persistence/config/provider/cli/tui) と同書式で記述 | Restrictions: コードは書かない | _Leverage: なし_ | _Requirements: 1.1, 1.7_ | Success: ビルド + vet クリーン、godoc で読める。完了後 log-implementation 記録、tasks.md `[x]` 更新_

- [x] 2. compareSemver + isDev (純粋関数)
  - File: `internal/update/semver.go`, `internal/update/semver_test.go`
  - `compareSemver(a, b string) int`: "1.2.3" 形式を数値比較。"v" プレフィックス除去。不正値は 0 を返す
  - `isDev(v string) bool`: `""` / `"dev"` / 不正フォーマットを開発ビルドとみなす
  - Purpose: バージョン比較の単一実装
  - _Leverage: strings, strconv_
  - _Requirements: 1.7, 4.2_
  - _Test cases (table-driven):_
    - compare: ("1.2.3", "1.2.4") → -1
    - compare: ("1.2.3", "1.2.3") → 0
    - compare: ("2.0.0", "1.99.99") → 1
    - compare: ("v1.2.3", "1.2.3") → 0 (v 除去)
    - compare: ("1.2", "1.2.0") → 0 (省略は 0 補完)
    - compare: ("abc", "1.2.3") → 0 (不正値)
    - isDev: ""→true, "dev"→true, "1.2.3"→false, "v1.0.0"→false, "abc"→true
  - _Prompt: Implement the task for spec distribution, first run spec-workflow-guide to get the workflow guide then implement the task: Role: 純粋関数を TDD で書く Go 開発者 | Task: compareSemver と isDev を Test cases に従って実装 | Restrictions: pre-release / build metadata は本 spec ではサポートしない | _Leverage: strings, strconv_ | _Requirements: 1.7, 4.2_ | Success: 全テスト PASS、カバレッジ 100%。完了後 log-implementation 記録、tasks.md 更新_

- [x] 3. BuildUpdateMessage (純粋関数)
  - File: `internal/update/messages.go`, `internal/update/messages_test.go`
  - `BuildUpdateMessage(current, latest, owner, repo string) string`: SPECIFICATION 通りの更新案内テキストを返す
  - 出力形式 (固定):
    ```
    現在: <current>
    最新: <latest>
    更新:
      brew upgrade veer
      npm install -g veer
      https://github.com/<owner>/<repo>/releases/tag/v<latest>
    ```
  - Purpose: `veer update` の出力本体
  - _Leverage: fmt_
  - _Requirements: 3.1_
  - _Test cases:_
    - 通常: "1.0.0", "1.1.0", "issy20", "veer" → 上記形式に置換
    - URL に `v1.1.0` が含まれる
    - `brew upgrade veer` / `npm install -g veer` が含まれる
  - _Prompt: Implement the task for spec distribution, first run spec-workflow-guide to get the workflow guide then implement the task: Role: 出力整形を行う Go 開発者 | Task: BuildUpdateMessage を Test cases に従って TDD で実装 | Restrictions: pure 関数。色付け不要 | _Leverage: fmt_ | _Requirements: 3.1_ | Success: 全テスト PASS、カバレッジ 100%。完了後 log-implementation 記録、tasks.md 更新_

## Phase 2: HTTP + キャッシュ I/O

- [x] 4. fetchLatest (GitHub API クライアント)
  - File: `internal/update/github.go`, `internal/update/github_test.go`
  - `HTTPDoer` interface (Do メソッドのみ) を定義
  - `fetchLatest(ctx context.Context, doer HTTPDoer, url string) (string, error)`:
    - `GET <url>` + `Accept: application/vnd.github+json`
    - status 非 2xx → エラー
    - JSON `{"tag_name": "v1.2.3"}` をパース、"v" プレフィックスを剥がして返す
    - ctx タイムアウトはそのまま伝播
  - Purpose: GitHub Releases API への薄いラッパ
  - _Leverage: net/http, encoding/json_
  - _Requirements: 1.1, 3.2_
  - _Test cases:_
    - 200 + `{"tag_name":"v1.2.3"}` → "1.2.3", nil
    - 200 + `{"tag_name":"1.2.3"}` → "1.2.3" (v なしも許容)
    - 500 → error
    - 不正 JSON → error
    - ctx 即キャンセル → context.Canceled 系エラー
    - tag_name 欠落 → error
  - _Prompt: Implement the task for spec distribution, first run spec-workflow-guide to get the workflow guide then implement the task: Role: HTTP クライアントを書く Go 開発者 | Task: fetchLatest を httptest で TDD | Restrictions: トークン認証は使わない (匿名) | _Leverage: net/http, encoding/json, httptest_ | _Requirements: 1.1, 3.2_ | Success: 全テスト PASS、カバレッジ 95%+。完了後 log-implementation 記録、tasks.md 更新_

- [x] 5. キャッシュ I/O (readCache / writeCache)
  - File: `internal/update/cache.go`, `internal/update/cache_test.go`
  - `cachedResult{Latest string, CheckedAt time.Time}` を `update-check.json` 形式で読み書き
  - `readCache(fs persistencefs.FS, path string) (cachedResult, error)`: 不存在 / 破損は error
  - `writeCache(fs persistencefs.FS, path string, r cachedResult) error`: tmp + rename でアトミック、パーミッション 0600
  - Purpose: キャッシュ層
  - _Leverage: persistencefs.FS, encoding/json_
  - _Requirements: 1.1, 1.5_
  - _Test cases:_
    - write → read で同じ値が戻る (RFC3339 時刻も保持)
    - ファイル不存在 → error
    - 破損 JSON → error (caller は無視する想定)
    - 上書き OK (前回値が消える)
  - _Prompt: Implement the task for spec distribution, first run spec-workflow-guide to get the workflow guide then implement the task: Role: FS 抽象越しに JSON を読み書きする Go 開発者 | Task: readCache/writeCache を memfs で TDD | Restrictions: 実ファイルシステムを使わない | _Leverage: persistencefs.FS_ | _Requirements: 1.1, 1.5_ | Success: 全テスト PASS、カバレッジ 95%+。完了後 log-implementation 記録、tasks.md 更新_

## Phase 3: Checker (Options + バックグラウンド + バナー + 同期)

- [x] 6. Checker + NewChecker + Functional Options
  - File: `internal/update/checker.go`, `internal/update/checker_test.go`
  - `Option func(*config)` 型 + 内部 `config` 構造体 (httpDoer / fs / cacheDir / clock / env / timeoutBG / timeoutSync / ttl / releaseURL)
  - `WithHTTPDoer / WithFS / WithCacheDir / WithClock / WithEnv / WithReleaseURL / WithTimeoutBackground / WithTimeoutSync / WithTTL` を実装
  - `defaultConfig()`: timeoutBG=1s, timeoutSync=5s, ttl=24h, env=os.Getenv, clock=time.Now().UTC, releaseURL="https://api.github.com/repos/issy20/veer/releases/latest"
  - `NewChecker(opts ...Option) *Checker`: defaults + opts 適用
  - Purpose: 公開 API の骨組み
  - _Leverage: net/http (HTTPDoer), persistencefs_
  - _Requirements: 1.1, 1.4, 1.6, 1.7_
  - _Test cases:_
    - `NewChecker()` でデフォルト値が入る (timeoutBG=1s 等)
    - 各 Option がフィールドを更新する (8 関数)
    - releaseURL デフォルトに "github.com" が含まれる
  - _Prompt: Implement the task for spec distribution, first run spec-workflow-guide to get the workflow guide then implement the task: Role: Functional Options を実装する Go 開発者 | Task: Checker + Options を Test cases に従って TDD | Restrictions: メソッド本体 (CheckInBackground/BannerMessage/CheckSync) は次タスク以降 | _Leverage: persistencefs_ | _Requirements: 1.1, 1.4, 1.6, 1.7_ | Success: 全テスト PASS、カバレッジ 100%。完了後 log-implementation 記録、tasks.md 更新_

- [x] 7. CheckInBackground (バックグラウンドチェック)
  - File: `internal/update/checker.go` (追記), `internal/update/checker_background_test.go`
  - `(c *Checker) CheckInBackground(current string)`:
    - env("VEER_NO_UPDATE_CHECK") == "1" → 即 return
    - isDev(current) → 即 return
    - 既存キャッシュ.CheckedAt + ttl > clock() → 即 return (チェック不要)
    - 上記以外 → goroutine 起動: ctx with timeoutBG → fetchLatest → writeCache
    - エラーは無視 (panic も recover)
  - Purpose: 起動時の非ブロッキング更新確認
  - _Leverage: context, sync, fetchLatest, readCache, writeCache_
  - _Requirements: 1.1, 1.2, 1.3, 1.4, 1.5, 1.6, 1.7_
  - _Test cases:_
    - VEER_NO_UPDATE_CHECK=1 → HTTP 呼ばれない
    - current="dev" → HTTP 呼ばれない
    - キャッシュが 23h 前 → HTTP 呼ばれない
    - キャッシュが 25h 前 → goroutine が走り writeCache 完了 (sync.WaitGroup でテスト同期)
    - キャッシュなし → goroutine 起動
    - HTTP 500 → エラー無視、キャッシュ更新しない
    - HTTP タイムアウト → エラー無視
    - panic 起こす HTTP → recover してプロセス継続
  - _Prompt: Implement the task for spec distribution, first run spec-workflow-guide to get the workflow guide then implement the task: Role: 非同期処理を TDD で書く Go 開発者 | Task: CheckInBackground を Test cases に従って実装 | Restrictions: テストは sync.WaitGroup 風の通知メカニズムで goroutine 完了を待つ (テスト用に内部 hook を生やす)。本番では完全 fire-and-forget | _Leverage: context, sync_ | _Requirements: 1.1-1.7_ | Success: 全テスト PASS、カバレッジ 90%+。完了後 log-implementation 記録、tasks.md 更新_

- [x] 8. BannerMessage (バナー判定) + CheckSync (同期チェック)
  - File: `internal/update/checker.go` (追記), `internal/update/checker_message_test.go`, `internal/update/checker_sync_test.go`
  - `(c *Checker) BannerMessage(current string) string`:
    - env("VEER_NO_UPDATE_CHECK") == "1" → ""
    - isDev(current) → ""
    - readCache → 失敗時 ""
    - compareSemver(current, cache.Latest) < 0 → `"⚠ Veer <latest> が利用可能です (veer update で詳細)"`、それ以外 ""
  - `(c *Checker) CheckSync(ctx context.Context) (Result, error)`:
    - timeoutSync で fetchLatest を呼ぶ
    - 成功時 writeCache + Result を返す
    - 失敗時 error
  - Purpose: cli 統合用の同期 API 2 種
  - _Leverage: compareSemver, fetchLatest, readCache, writeCache_
  - _Requirements: 2.1, 2.4, 3.1, 3.2, 3.5_
  - _Test cases (Banner):_
    - VEER_NO_UPDATE_CHECK=1 → ""
    - current="dev" → ""
    - キャッシュなし → ""
    - キャッシュに latest="1.1.0", current="1.0.0" → 非空メッセージ
    - キャッシュに latest="1.0.0", current="1.0.0" → "" (同じ)
    - キャッシュに latest="0.9.0", current="1.0.0" → "" (古い)
    - 破損キャッシュ → ""
  - _Test cases (Sync):_
    - httptest 200 → Result.Latest 取得 + writeCache 呼ばれる
    - httptest 500 → error
    - ctx pre-cancel → error
  - _Prompt: Implement the task for spec distribution, first run spec-workflow-guide to get the workflow guide then implement the task: Role: 同期 API を TDD で書く Go 開発者 | Task: BannerMessage + CheckSync を Test cases に従って実装 | Restrictions: BannerMessage は副作用なし (read のみ)、CheckSync は writeCache 副作用あり | _Leverage: compareSemver, fetchLatest_ | _Requirements: 2.1, 2.4, 3.1, 3.2, 3.5_ | Success: 全テスト PASS、カバレッジ 90%+。完了後 log-implementation 記録、tasks.md 更新_

## Phase 4: CLI 統合 (BuildInfo / WithUpdateChecker / バナー / update コマンド / version 拡張)

- [x] 9. cli.BuildInfo + WithBuildInfo + WithUpdateChecker
  - File: `internal/cli/cli.go` (修正), `internal/cli/cli_test.go` (追記)
  - `BuildInfo{Version, Commit, BuildDate string}` を公開構造体として追加
  - 既存 `config` 構造体に `buildInfo BuildInfo` と `updateChecker *update.Checker` フィールドを追加
  - `WithBuildInfo(b BuildInfo) Option` と `WithUpdateChecker(c *update.Checker) Option` を実装
  - 既存の `WithVersion` も維持 (BuildInfo.Version と二重で渡せる設計)
  - Purpose: cli の依存注入セット拡張
  - _Leverage: 既存 cli.Option パターン_
  - _Requirements: 4.4, 8.2_
  - _Test cases:_
    - `BuildInfo{}` のゼロ値テスト
    - `WithBuildInfo(b)` が config.buildInfo にセットされる
    - `WithUpdateChecker(c)` が config.updateChecker にセットされる
    - 後勝ち (Option を 2 回適用すると後者が勝つ)
  - _Prompt: Implement the task for spec distribution, first run spec-workflow-guide to get the workflow guide then implement the task: Role: cli の Option を拡張する Go 開発者 | Task: BuildInfo / WithBuildInfo / WithUpdateChecker を Test cases に従って TDD で追加 | Restrictions: 既存テストは壊さない (cli 全テストが PASS のまま) | _Leverage: 既存 Option パターン_ | _Requirements: 4.4, 8.2_ | Success: 全 cli テスト PASS、カバレッジ 90%+。完了後 log-implementation 記録、tasks.md 更新_

- [x] 10. `veer update` コマンド + cli 配線
  - File: `internal/cli/update_cmd.go`, `internal/cli/update_cmd_test.go`, `internal/cli/cli.go` (AddCommand 追記)
  - `newUpdateCmd(c *config) *cobra.Command`:
    - `c.updateChecker == nil` → エラー (本番では起こらないが防衛的に)
    - `isDev(c.buildInfo.Version)` → "開発ビルドを使用中です。リリース版は ..." メッセージ
    - `c.updateChecker.CheckSync(ctx)` → latest 取得
    - `compareSemver(current, latest) >= 0` → `✓ Veer は最新です (<current>)` + 終了コード 0
    - `compareSemver(current, latest) < 0` → `BuildUpdateMessage(...)` を出力 + 終了コード 0
    - エラー時 → `✗ アップデート情報を取得できませんでした: <err>` + 終了コード 1
  - root.AddCommand(newUpdateCmd(c)) を `cli.go` に追加
  - Purpose: `veer update` 実装
  - _Leverage: update.Checker, update.BuildUpdateMessage, update.compareSemver, printOK/printErr/printRaw_
  - _Requirements: 3.1, 3.2, 3.3, 3.4, 3.5_
  - _Test cases:_
    - dev ビルド → 開発ビルドメッセージ
    - 最新 (current == latest) → `✓ Veer は最新です`
    - 古い (current < latest) → BuildUpdateMessage 出力 (brew/npm/URL を含む)
    - CheckSync エラー → stderr `✗ アップデート情報を取得できませんでした`
    - updateChecker 未注入 → エラー
  - _Prompt: Implement the task for spec distribution, first run spec-workflow-guide to get the workflow guide then implement the task: Role: cobra コマンドを TDD で書く Go 開発者 | Task: newUpdateCmd を Test cases に従って実装し AddCommand する | Restrictions: stub Checker でテスト (httptest 経由ではなく Checker メソッドを差し替えできるよう interface 化を検討) | _Leverage: update.Checker_ | _Requirements: 3.1-3.5_ | Success: 全テスト PASS、カバレッジ 85%+。完了後 log-implementation 記録、tasks.md 更新_

- [x] 11. 起動バナー (cobra.PersistentPreRun)
  - File: `internal/cli/banner.go`, `internal/cli/banner_test.go`, `internal/cli/cli.go` (修正)
  - `attachBanner(root *cobra.Command, c *config, isTTY func(io.Writer) bool)`:
    - root に PersistentPreRunE を仕込む
    - サブコマンド名が "version" / "update" / "help" / "completion" → 抑制
    - `--help` / `-h` フラグ付き呼び出し → 抑制
    - env("VEER_NO_UPDATE_CHECK")=="1" → 抑制
    - stderr が非 TTY → 抑制
    - 上記以外: `c.updateChecker.BannerMessage(c.buildInfo.Version)` を呼んで非空なら stderr に 1 行
  - isTTY デフォルト: `*os.File` の `Stat()` で `os.ModeCharDevice` 判定
  - cli.go の NewRootCmd 末尾で attachBanner を呼ぶ
  - Purpose: 起動時通知バナー
  - _Leverage: cobra.PersistentPreRunE, os.File.Stat_
  - _Requirements: 2.1, 2.2, 2.3, 2.4_
  - _Test cases:_
    - normal cmd (config get) + バナー文字列あり + TTY → stderr に出力
    - version cmd → 出力なし (抑制)
    - update cmd → 出力なし
    - help cmd → 出力なし
    - VEER_NO_UPDATE_CHECK=1 → 出力なし
    - 非 TTY → 出力なし
    - BannerMessage が空 → 出力なし
  - _Prompt: Implement the task for spec distribution, first run spec-workflow-guide to get the workflow guide then implement the task: Role: cobra middleware を実装する Go 開発者 | Task: attachBanner を Test cases に従って TDD | Restrictions: isTTY 関数を引数化してテストで stub 化。Checker は stub (BannerMessage を任意の文字列で返す) | _Leverage: cobra_ | _Requirements: 2.1-2.4_ | Success: 全テスト PASS、カバレッジ 90%+。完了後 log-implementation 記録、tasks.md 更新_

- [x] 12. version --verbose の BuildInfo 表示拡張
  - File: `internal/cli/version.go` (修正), `internal/cli/version_test.go` (追記)
  - 既存の `versionString` を維持しつつ、--verbose 時に `c.buildInfo` を表示するよう拡張
  - 新フォーマット (verbose):
    ```
    version:    <version>
    commit:     <commit>
    built:      <buildDate>
    go:         <runtime.Version()>
    os/arch:    <GOOS>/<GOARCH>
    ```
  - `c.buildInfo` のいずれかが "unknown" or "dev" でも問題なく動作
  - Purpose: より詳細なバージョン情報
  - _Leverage: 既存 newVersionCmd_
  - _Requirements: 4.1, 4.2, 4.3_
  - _Test cases:_
    - WithBuildInfo + --verbose → 上記 5 行が含まれる
    - `WithBuildInfo({Version:"1.2.3", Commit:"abc1234", BuildDate:"2026-05-15"})` → 各値が表示される
    - WithBuildInfo 未注入 + --verbose → "dev" / "unknown" / "unknown" が表示
    - --verbose なし → "1.2.3\n" or "dev\n" のみ (既存仕様維持)
    - WithVersion("1.2.3") のみ (BuildInfo なし) → 互換維持
  - _Prompt: Implement the task for spec distribution, first run spec-workflow-guide to get the workflow guide then implement the task: Role: 既存コマンドを後方互換に拡張する Go 開発者 | Task: version --verbose の出力を拡張 | Restrictions: WithVersion 単独使用の既存ユーザを壊さない。BuildInfo 優先、なければ WithVersion フォールバック | _Leverage: 既存 version.go_ | _Requirements: 4.1-4.3_ | Success: 全テスト PASS、cli カバレッジ 90%+ 維持。完了後 log-implementation 記録、tasks.md 更新_

## Phase 5: main 配線 + ビルド + リリース

- [x] 13. cmd/veer/main.go に ldflags 受け + update.Checker 構築
  - File: `cmd/veer/main.go` (修正), 必要なら `cmd/veer/main_test.go`
  - `var version, commit, buildDate string` を package-level に追加
  - `coalesce(s, fallback string) string` ヘルパ (空文字なら fallback)
  - `update.NewChecker(WithHTTPDoer(httpDoer), WithReleaseURL("https://api.github.com/repos/issy20/veer/releases/latest"))` を構築
  - `checker.CheckInBackground(version)` を起動
  - cli.NewRootCmd に WithBuildInfo + WithUpdateChecker を渡す
  - Purpose: 本番バイナリでアップデート通知を有効化
  - _Leverage: update.NewChecker, cli.WithBuildInfo, cli.WithUpdateChecker_
  - _Requirements: 4.1, 4.4, 1.1_
  - _Test cases:_
    - `go build -ldflags "-X main.version=1.2.3 ..." ./cmd/veer` 成功
    - 出来たバイナリに `veer version --verbose` で `1.2.3` が表示される (手動 smoke で確認 → bash test 化)
  - _Prompt: Implement the task for spec distribution, first run spec-workflow-guide to get the workflow guide then implement the task: Role: main の wiring を更新する Go 開発者 | Task: ldflags 変数 + checker 構築 + cli 注入を実装 | Restrictions: 既存の verifier closure / repository / tuiRunner wiring を壊さない | _Leverage: update, cli_ | _Requirements: 4.1, 4.4, 1.1_ | Success: build OK、go test ./... PASS、`go build -ldflags "..." ./cmd/veer` で version 反映を確認。完了後 log-implementation 記録、tasks.md 更新_

- [x] 14. Makefile (build / test / release / clean / checksums)
  - File: `Makefile`
  - 設計書の通り 5 ターゲット + LDFLAGS (VERSION/COMMIT/DATE)
  - VERSION ?= 自動推定 (`git describe --tags --always --dirty || echo dev`)
  - クロスコンパイル: darwin/arm64, darwin/amd64, linux/amd64, windows/amd64
  - checksums は `shasum -a 256 *` を使う (macOS / Linux 互換)
  - Purpose: ローカル + CI 両用のビルド標準化
  - _Leverage: GNU make, go build, shasum_
  - _Requirements: 5.1, 5.2, 5.3, 5.4, 5.5, 5.6_
  - _Test cases:_
    - `make -n release VERSION=1.2.3` が dry-run 成功 (構文 OK)
    - `make build` で `bin/veer` が生成される
    - `make test` が `go test -race -cover ./...` を呼ぶ
    - `make clean` で bin/dist 削除
  - _Prompt: Implement the task for spec distribution, first run spec-workflow-guide to get the workflow guide then implement the task: Role: Makefile を書くリリースエンジニア | Task: 5 ターゲットを実装。シェルポータビリティ (POSIX sh) に配慮 | Restrictions: GNU make 拡張は最小限。GoReleaser 等の外部依存は使わない | _Leverage: make, go build_ | _Requirements: 5.1-5.6_ | Success: `make -n release` 構文 OK、`make build` でバイナリ生成 + `bin/veer version` 動作。完了後 log-implementation 記録、tasks.md 更新_

- [x] 15. GitHub Actions リリースワークフロー
  - File: `.github/workflows/release.yml`
  - `v*` タグで trigger、test → release → checksums → softprops/action-gh-release@v2
  - Go 1.25、ubuntu-latest ランナー
  - `contents: write` permission
  - Release body に直近タグ間の git log を添付 (`git log <prev>..<current> --oneline`)
  - Purpose: CI で再現可能なリリースパイプライン
  - _Leverage: actions/checkout@v4, actions/setup-go@v5, softprops/action-gh-release@v2_
  - _Requirements: 6.1, 6.2, 6.3, 6.4_
  - _Test cases:_
    - YAML 構文 OK (`yamllint` 風の手動レビュー、または `actionlint` があれば使用)
    - `make test` 失敗時はジョブ失敗
    - `v` プレフィックス付きタグでのみ trigger (`tags: ['v*']`)
  - _Prompt: Implement the task for spec distribution, first run spec-workflow-guide to get the workflow guide then implement the task: Role: GitHub Actions を書く CI エンジニア | Task: release.yml を Test cases に従って実装 | Restrictions: 第三者の不要なアクションは使わない (checkout / setup-go / softprops のみ) | _Leverage: github actions ecosystem_ | _Requirements: 6.1-6.4_ | Success: YAML 構文 OK、実 trigger テストはレポ運用後。完了後 log-implementation 記録、tasks.md 更新_

## Phase 6: パッケージング雛形 + README

- [x] 16. Homebrew Formula 雛形
  - File: `packaging/homebrew/veer.rb`
  - 設計書の Formula 雛形をベースに作成
  - version は `0.0.0` プレースホルダ (リリース時に make スクリプトが置換する想定)
  - sha256 は `TBD` で OK
  - test ブロックに `assert_match "veer #{version}", shell_output("#{bin}/veer version")` を含む
  - Purpose: Homebrew tap で配布する Formula の出発点
  - _Leverage: Homebrew Ruby DSL_
  - _Requirements: 7.1, 7.2, 7.3_
  - _Test cases:_
    - `ruby -c packaging/homebrew/veer.rb` で構文 OK
    - 4 OS/ARCH のうち少なくとも darwin-arm64 と darwin-amd64 がカバーされている
    - test ブロックが存在する
  - _Prompt: Implement the task for spec distribution, first run spec-workflow-guide to get the workflow guide then implement the task: Role: Homebrew Formula を書く配布担当 | Task: 雛形を Test cases に従って実装 | Restrictions: bottle / depends_on などは最小限。GoReleaser 風の bottle DSL は使わない | _Leverage: Homebrew DSL_ | _Requirements: 7.1-7.3_ | Success: ruby -c で構文 OK、ファイル存在確認。完了後 log-implementation 記録、tasks.md 更新_

- [x] 17. npm パッケージ雛形 (package.json + install.js)
  - File: `packaging/npm/package.json`, `packaging/npm/install.js`, `packaging/npm/README.md`
  - `package.json`: name "veer", version "0.0.0", bin map, postinstall = "node install.js", os/cpu 制限
  - `install.js`: process.platform/arch でバイナリ URL を組み立て、`https.get` でダウンロード → `node_modules/.bin/veer` に配置
  - ダウンロード失敗時は warning を出して `process.exit(0)` (npm install を成功させる)
  - サポート: darwin-arm64, darwin-amd64, linux-amd64, windows-amd64
  - Purpose: npm 配布チャネル
  - _Leverage: Node.js stdlib (https, fs, path)_
  - _Requirements: 8.1, 8.2, 8.3, 8.4_
  - _Test cases:_
    - `node --check packaging/npm/install.js` で構文 OK
    - `package.json` を Node で require → 正しい JSON
    - `bin.veer` が "bin/veer" を指す
    - `os` 配列に darwin/linux/win32 がある
  - _Prompt: Implement the task for spec distribution, first run spec-workflow-guide to get the workflow guide then implement the task: Role: npm パッケージを設計する Node エンジニア | Task: package.json と install.js を Test cases に従って実装 | Restrictions: node の外部依存は使わない (https stdlib のみ)。axios 等は禁止 | _Leverage: Node stdlib_ | _Requirements: 8.1-8.4_ | Success: node --check と JSON.parse 成功、ファイル群存在。完了後 log-implementation 記録、tasks.md 更新_

- [x] 18. README.md
  - File: `README.md` (新規)
  - 1 段落の概要 + asciinema プレースホルダ
  - インストール手順: Homebrew (`brew install issy20/tap/veer`), npm (`npm install -g veer`), GitHub Releases
  - 初期セットアップ: `veer config set provider claude` / `veer config set apikey.claude sk-ant-...` / `veer config verify`
  - クイックスタート: `veer new`
  - ライセンス: MIT (LICENSE ファイル参照)
  - Purpose: ユーザ向けランディング
  - _Leverage: SPECIFICATION.md (情報源)_
  - _Requirements: 9.1, 9.2_
  - _Test cases:_
    - README.md が存在し、上記 5 セクションを含む (grep でセクション見出しを確認)
    - インストール 3 手段が記述されている
  - _Prompt: Implement the task for spec distribution, first run spec-workflow-guide to get the workflow guide then implement the task: Role: 技術ライターとして README を書く Go 開発者 | Task: 必須 5 セクション + コードブロックを実装 | Restrictions: バッジ (CI / version 等) は付けない (タグ無しレポでは無意味)。スクリーンショットは将来差し替えのプレースホルダ | _Leverage: SPECIFICATION.md_ | _Requirements: 9.1, 9.2_ | Success: README 各セクションが grep で確認できる。完了後 log-implementation 記録、tasks.md 更新_

## Phase 7: 仕上げ

- [x] 19. 全体カバレッジ + race + vet 確認 + smoke
  - File: (なし、コマンド実行のみ)
  - `go test -race -cover ./...` で全パッケージ PASS
  - `go vet ./...` クリーン
  - `go build ./...` 成功
  - `make build` でバイナリ生成、`./bin/veer version --verbose` で BuildInfo 表示確認
  - `./bin/veer update` を VEER_NO_UPDATE_CHECK=1 で起動 (HTTP なしで動くこと)
  - tui パッケージは既存維持 (リグレッションなし)
  - Purpose: 全 spec 完了時の品質ゲート
  - _Leverage: go test, go vet, make_
  - _Requirements: 全件_
  - _Test cases:_
    - 全パッケージカバレッジが既存 + 新規ターゲット (update 90%+, cli 追加 85%+) を満たす
    - race / vet / build クリーン
    - smoke: `make build && ./bin/veer --help` で update コマンドが表示される
  - _Prompt: Implement the task for spec distribution, first run spec-workflow-guide to get the workflow guide then implement the task: Role: 品質保証ロール | Task: テスト・vet・build・smoke を回し、カバレッジ目標達成を確認 | Restrictions: 失敗があれば該当タスクに戻って修正 | _Leverage: 全パッケージ_ | _Requirements: 全件_ | Success: 全テスト PASS、target カバレッジ達成、`./bin/veer update` が完走。完了後 log-implementation 記録、tasks.md 更新_
