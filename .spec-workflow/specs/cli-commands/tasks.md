# Tasks Document — cli-commands

> **TDD 実施方針 (t_wada 流)**
> 各タスクは Red → Green → Refactor で進行。Test cases 欄に列挙したシナリオを 1 件ずつ消化する。
>
> **共通の前提**:
> - Cobra コマンドは `cmd.SetOut(buf)` / `cmd.SetErr(buf)` + `cmd.SetArgs([]string{...})` + `cmd.Execute()` で end-to-end テスト
> - 実 OS リソース (FS/keychain/HTTP/TUI) は使わず、`memfs` + `memkc` + `httptest` + 注入スタブで完結
> - 各タスク完了時に `go test -cover` でカバレッジ確認 (パッケージ目標 90%)

---

## Phase 1: 基盤 (Cobra 導入 + CLI skeleton + 出力ヘルパ + version)

- [x] 1. Cobra 依存追加 + cli パッケージ skeleton + ルートコマンド
  - File: `internal/cli/doc.go`, `internal/cli/cli.go`, `internal/cli/cli_test.go`, `go.mod`, `go.sum`
  - `go get github.com/spf13/cobra` で依存追加
  - `Option` 型 + 内部 `config` 構造体 (cfgMgr / repo / tuiRunner / stdout / stderr / clock / version) を定義
  - `WithConfigManager / WithRepository / WithTUIRunner / WithStdout / WithStderr / WithClock / WithVersion` の Functional Options を実装
  - `NewRootCmd(opts ...Option) *cobra.Command` を実装: ルートコマンド名 "veer" + Short 説明 + SilenceErrors=true + SilenceUsage=true
  - Purpose: 後続タスクの土台
  - _Leverage: spf13/cobra_
  - _Requirements: 1.1, 1.3, 1.4, 8.1, 8.2_
  - _Test cases:_
    - `NewRootCmd()` が non-nil の `*cobra.Command` を返し Use="veer"
    - `WithStdout/WithStderr` で渡した io.Writer が `cmd.OutOrStdout()` / `cmd.ErrOrStderr()` から取れる
    - `cmd.SetArgs([]string{"--help"})` + `Execute()` で Long/Short が出力される + 戻り値 nil
    - `cmd.SetArgs([]string{"unknown-command"})` + `Execute()` で error を返す
    - `cmd.SilenceErrors == true && cmd.SilenceUsage == true` (cobra デフォルトを上書き)
  - _Prompt: Implement the task for spec cli-commands, first run spec-workflow-guide to get the workflow guide then implement the task: Role: CLI 基盤を構築する Go 開発者 | Task: Cobra 依存追加 + cli パッケージスケルトン + Functional Options + NewRootCmd を Test cases に従って TDD で実装。SilenceErrors/SilenceUsage を true にし、後で各サブコマンドが自前で stderr に書く前提を整える | Restrictions: サブコマンドはまだ実装しない (Long/Short の説明テキストのみ)。テストは cmd.SetOut/SetErr/SetArgs/Execute で完結 | _Leverage: spf13/cobra_ | _Requirements: 1.1, 1.3, 1.4, 8.1, 8.2_ | Success: 全テスト PASS、カバレッジ 100%。完了後 log-implementation 記録、tasks.md `[x]` 更新_

- [x] 2. 出力ヘルパ (printOK / printErr / printWarn / printRaw)
  - File: `internal/cli/output.go`, `internal/cli/output_test.go`
  - `printOK(w io.Writer, format string, args ...any)` で `✓ <msg>\n` を出力
  - `printErr(w io.Writer, format string, args ...any)` で `✗ <msg>\n` を出力
  - `printWarn(w io.Writer, format string, args ...any)` で `⚠ <msg>\n` を出力
  - `printRaw(w io.Writer, format string, args ...any)` でシンボルなしの素出力
  - Purpose: コマンド全体で統一されたシンボル表示
  - _Leverage: fmt_
  - _Requirements: 7.1_
  - _Test cases:_
    - `printOK(buf, "saved %s", "key")` → `"✓ saved key\n"`
    - `printErr(buf, "%s", "boom")` → `"✗ boom\n"`
    - `printWarn(buf, "fallback")` → `"⚠ fallback\n"`
    - `printRaw(buf, "hi")` → `"hi"` (改行なし: 呼び出し側責任)
    - 改行 / 引数なし / 複数引数 を網羅
  - _Prompt: Implement the task for spec cli-commands, first run spec-workflow-guide to get the workflow guide then implement the task: Role: 出力整形ヘルパを書く Go 開発者 | Task: 4 ヘルパを Test cases に従って TDD で実装 | Restrictions: シンボルは UTF-8 固定 (NO_COLOR 等は本 spec では尊重しない)。printRaw は改行を付けない | _Leverage: fmt_ | _Requirements: 7.1_ | Success: 全テスト PASS、カバレッジ 100%。完了後 log-implementation 記録、tasks.md 更新_

- [x] 3. TUIRunner interface + RunOpts
  - File: `internal/cli/tui_runner.go`, `internal/cli/tui_runner_test.go`
  - `TUIRunner` interface (`Run(ctx context.Context, opts RunOpts) error`)
  - `RunOpts{IsNew bool; SessionID string}`
  - Purpose: tui spec が実装する境界 interface を本 spec で定義
  - _Leverage: context_
  - _Requirements: 5.1-5.5_
  - _Test cases:_
    - `TUIRunner` interface のメソッドセットが `Run(ctx, opts) error` のみ (reflect)
    - `RunOpts` のゼロ値が `{IsNew: false, SessionID: ""}`
  - _Prompt: Implement the task for spec cli-commands, first run spec-workflow-guide to get the workflow guide then implement the task: Role: 境界 interface を定義する Go 開発者 | Task: TUIRunner と RunOpts を Test cases に従って実装 | Restrictions: 実装は本 spec で持たない (tui spec の責務) | _Leverage: context_ | _Requirements: 5.1-5.5_ | Success: ビルド成功 + reflect 検証 PASS。完了後 log-implementation 記録、tasks.md 更新_

- [x] 4. version コマンド
  - File: `internal/cli/version.go`, `internal/cli/version_test.go`
  - `newVersionCmd(c *config) *cobra.Command` を実装
  - `c.version == ""` なら `dev` を出力、それ以外はそのまま
  - `--verbose` フラグで `runtime.Version()` / GOOS / GOARCH も併記
  - ルートコマンドにも `--version` フラグを生やす (Cobra 標準) と `version` サブコマンドが同じ出力
  - Purpose: `veer version` / `veer --version` の実装
  - _Leverage: runtime, spf13/cobra_
  - _Requirements: 1.2, 6.1, 6.2, 6.3_
  - _Test cases:_
    - `WithVersion("1.2.3")` で `version` 実行 → stdout に "1.2.3\n"
    - `WithVersion 未注入` (空文字) → "dev\n"
    - `version --verbose` で stdout に Go version + GOOS + GOARCH を含む 3 行以上
    - `--version` (root) でも version 出力が出る
  - _Prompt: Implement the task for spec cli-commands, first run spec-workflow-guide to get the workflow guide then implement the task: Role: 静的情報を表示する Cobra コマンド開発者 | Task: version コマンドを Test cases に従って TDD で実装。--version グローバルフラグも version と同等出力 | Restrictions: ldflags 注入は本 spec ではしない (WithVersion で受けるだけ)。runtime info は最小限 | _Leverage: runtime_ | _Requirements: 1.2, 6.1-6.3_ | Success: 全テスト PASS、カバレッジ 100%。完了後 log-implementation 記録、tasks.md 更新_

## Phase 2: config コマンド (DSL + get / set / unset)

- [x] 5. dotted key DSL parser
  - File: `internal/cli/config_dsl.go`, `internal/cli/config_dsl_test.go`
  - `keyTarget` enum + `parsedKey{target, provider}` を定義
  - `parseDottedKey(s string) (parsedKey, error)` を実装
  - 受理: "provider", "summary.auto", "custom.endpoint", "custom.model", "apikey.X", "model.X"
  - 拒否: 空文字 / 単独 "apikey" / "model" / "apikey.X.Y" (3 段) / 不明 prefix
  - Purpose: config コマンドの引数解釈
  - _Leverage: strings_
  - _Requirements: 2.9_
  - _Test cases (table-driven):_
    - 正常: "provider" → targetProvider
    - "apikey.claude" → targetAPIKey, provider="claude"
    - "model.groq" → targetModel, provider="groq"
    - "custom.endpoint" → targetCustomEndpoint
    - "custom.model" → targetCustomModel
    - "summary.auto" → targetSummaryAuto
    - 異常: "" / "apikey" / "model" / "apikey.X.Y" / "foo.bar" / "summary.notify"
  - _Prompt: Implement the task for spec cli-commands, first run spec-workflow-guide to get the workflow guide then implement the task: Role: 文字列 DSL を実装する Go 開発者 | Task: parseDottedKey を Test cases に従って TDD で実装。pure 関数 + table-driven テスト | Restrictions: 副作用なし。エラーは fmt.Errorf で簡潔に | _Leverage: strings_ | _Requirements: 2.9_ | Success: 全テスト PASS、カバレッジ 100%。完了後 log-implementation 記録、tasks.md 更新_

- [x] 6. config get コマンド
  - File: `internal/cli/config.go`, `internal/cli/config_get_test.go`
  - `newConfigCmd(c *config)` (parent) を作成し、`newConfigGetCmd(c)` を AddCommand
  - get は `c.cfgMgr.Display()` を呼んで以下のフォーマットで出力:
    ```
    provider: claude
    apikey.claude:  sk-ant-...wxyz   (keychain)
    apikey.openai:  未設定
    apikey.gemini:  AIza...4321      (config)
    summary.auto:   true
    ```
  - Purpose: 設定の人間可読表示
  - _Leverage: text/tabwriter または fmt 整形, config.Manager.Display_
  - _Requirements: 2.7_
  - _Test cases:_
    - キーチェーンに claude キー設定済み + openai 未設定 → 上記形式の出力
    - Provider 未設定 → "provider: (未設定)" 等の表示
    - 全プロバイダー未設定 → APIKeyStatus が全て "未設定"
    - cfg.Manager 未注入 → エラー (上位で処理)
  - _Prompt: Implement the task for spec cli-commands, first run spec-workflow-guide to get the workflow guide then implement the task: Role: 表示整形を行う Go 開発者 | Task: config get + parent config コマンドを Test cases に従って TDD で実装 | Restrictions: マスク処理は config.Display() 由来の Masked 文字列をそのまま使う (再マスクしない)。出力は固定列幅で整える | _Leverage: config.Manager.Display_ | _Requirements: 2.7_ | Success: 全テスト PASS、カバレッジ 90% 以上。完了後 log-implementation 記録、tasks.md 更新_

- [x] 7. config set コマンド (provider / apikey / model / custom / summary)
  - File: `internal/cli/config.go` (追記), `internal/cli/config_set_test.go`
  - `newConfigSetCmd(c)` を実装。Args: 2 つ (key, value)
  - parseDottedKey の結果に応じて Manager メソッドへディスパッチ:
    | target | 呼び出し |
    |---|---|
    | provider | SetProvider(value) |
    | apikey | SetAPIKey(provider, value) → SaveOutcome 表示 |
    | model | SetProviderConfig (Snapshot して Model 上書き) |
    | custom.endpoint | SetProviderConfig("custom", ...) で Endpoint 更新 (Type=openai-compat) |
    | custom.model | 同上で Model 更新 |
    | summary.auto | parseBool → SetSummaryAuto |
  - 成功時は `printOK` で各種メッセージ
  - Purpose: 全設定値の更新
  - _Leverage: config.Manager の Set系, config.SaveOutcome, strconv.ParseBool_
  - _Requirements: 2.1-2.5_
  - _Test cases:_
    - "provider claude" → Manager.GetProvider() が "claude"
    - "apikey.claude sk-1234567890" → keychain に保存、stdout に "✓ APIキーをキーチェーンに保存"
    - "apikey.X xxx" + failingKeychain → fallback、stdout に "⚠ キーチェーンが利用できません"
    - "model.groq llama-3.3" → Snapshot.Providers["groq"].Model == "llama-3.3"
    - "custom.endpoint http://localhost:11434/v1" → Providers["custom"].Endpoint 更新
    - "custom.model llama3.2" → Providers["custom"].Model 更新
    - "summary.auto false" → Snapshot.Summary.Auto == false
    - "summary.auto invalid-bool" → parseBool エラー → exit code 1, stderr 出力
    - "apikey.../etc badkey" → InvalidProviderError → stderr 出力 + exit 1
    - 引数不足 (1 個だけ) → cobra のエラー
  - _Prompt: Implement the task for spec cli-commands, first run spec-workflow-guide to get the workflow guide then implement the task: Role: ディスパッチ実装を書く Go 開発者 | Task: config set を Test cases に従って TDD で実装。各 target ごとに Manager メソッドを呼び出し成功/失敗を整形 | Restrictions: model.X / custom.* は事前に Snapshot を取り Model フィールドだけ差し替えて SetProviderConfig を呼ぶ (他フィールドを潰さない) | _Leverage: config.Manager_ | _Requirements: 2.1-2.5_ | Success: 全テスト PASS、カバレッジ 90% 以上。完了後 log-implementation 記録、tasks.md 更新_

- [x] 8. config unset コマンド
  - File: `internal/cli/config.go` (追記), `internal/cli/config_unset_test.go`
  - `newConfigUnsetCmd(c)` を実装。Args: 1 つ (key)
  - apikey.X のみ受理 → `Manager.UnsetAPIKey(provider)` → "✓ APIキーを削除しました"
  - その他の target は "unset is only supported for apikey.* keys" エラー
  - Purpose: API キー削除
  - _Leverage: config.Manager.UnsetAPIKey_
  - _Requirements: 2.6_
  - _Test cases:_
    - "apikey.claude" 既存 → keychain と config の両方から消える + 成功メッセージ
    - "apikey.never-set" → 冪等 (UnsetAPIKey が no-op、CLI も成功扱い)
    - "provider" → "unset is only supported for apikey.*" エラー、exit 1
    - "summary.auto" → 同上エラー
    - 引数なし → cobra エラー
  - _Prompt: Implement the task for spec cli-commands, first run spec-workflow-guide to get the workflow guide then implement the task: Role: 削除コマンド実装者 | Task: config unset を Test cases に従って TDD で実装 | Restrictions: apikey 以外は明示的に拒否。冪等性は config.Manager.UnsetAPIKey に委譲 | _Leverage: config.Manager_ | _Requirements: 2.6_ | Success: 全テスト PASS、カバレッジ 90% 以上。完了後 log-implementation 記録、tasks.md 更新_

## Phase 3: config verify

- [x] 9. config verify コマンド + エラー種別マッピング
  - File: `internal/cli/config.go` (追記), `internal/cli/config_verify_test.go`
  - `newConfigVerifyCmd(c)` を実装。Args: 1 つ (`apikey.PROVIDER`)
  - apikey 以外は "verify is only supported for apikey.* keys" エラー
  - `c.cfgMgr.Verify(ctx, provider)` を呼び、エラー種別ごとに適切なメッセージ:
    - nil → "✓ Provider 名 + APIキーは有効です"
    - provider.ErrAuth → "✗ Provider 名 + APIキーが無効です (401 Unauthorized)"
    - provider.ErrRateLimit → "✗ レート制限が発生しています"
    - provider.ErrNetwork → "✗ ネットワークエラー: 詳細メッセージ"
    - provider.ErrServer → "✗ サーバエラー: 詳細メッセージ"
    - provider.ErrMalformedResponse → "✗ プロバイダーから不正なレスポンスを受信しました"
    - provider.ErrUnknownProvider → "✗ 未知のプロバイダー"
    - config.ErrKeyNotSet → "✗ APIキーが設定されていません" + ヒント
    - config.ErrVerifierNotConfigured → "✗ Verifier が未設定です (内部エラー)"
    - その他 → エラー本文を `✗` 付きで出力
  - Purpose: 実 API による有効性検証
  - _Leverage: config.Manager.Verify, provider sentinel エラー_
  - _Requirements: 2.8, 2.10_
  - _Test cases (httptest 経由):_
    - 200 → 成功メッセージ + exit 0
    - 401 → ErrAuth メッセージ + exit 1
    - 429 → ErrRateLimit メッセージ + exit 1
    - 500 → ErrServer メッセージ + exit 1
    - キー未設定 (Verifier 未注入時 / KeyNotSet 時) → 適切なメッセージ + exit 1
    - 未知 provider 名 → ErrUnknownProvider メッセージ + exit 1
    - apikey 以外 (例: "provider") → エラー + exit 1
  - _Prompt: Implement the task for spec cli-commands, first run spec-workflow-guide to get the workflow guide then implement the task: Role: エラーマッピングを書く Go 開発者 | Task: config verify を Test cases に従って TDD で実装。errors.Is で sentinel ごとに分岐 | Restrictions: API キー本体を stderr に絶対に含めない (テストで担保) | _Leverage: config.Manager.Verify, provider/registry_ | _Requirements: 2.8, 2.10_ | Success: 全テスト PASS、全エラー分岐網羅、カバレッジ 90% 以上。完了後 log-implementation 記録、tasks.md 更新_

## Phase 4: sessions コマンド

- [x] 10. sessions ls + sessions rm
  - File: `internal/cli/sessions.go`, `internal/cli/sessions_test.go`
  - `newSessionsCmd(c)` (parent) + `newSessionsRmCmd(c)`
  - 引数なしの sessions: ListSessions → tabwriter で 3 カラム (ID / Title / Updated) 整形出力
  - 0 件: "セッションがありません"
  - rm に id 引数: DeleteSession 呼び出し、NotFound は printErr + exit 1
  - rm --all: 全 ID 取得 → 個別 Delete、失敗 IDs を集約してから "✓ N 件削除しました" or 失敗報告
  - rm 引数も --all もなし → cobra エラー
  - Purpose: セッション管理
  - _Leverage: persistence.Repository, text/tabwriter_
  - _Requirements: 3.1-3.6_
  - _Test cases:_
    - ListSessions 0 件 → "セッションがありません"
    - 2 件 → ヘッダ + 2 行のテーブル出力
    - rm 既存 ID → 成功メッセージ + Repository から消える
    - rm 不存在 ID → printErr + exit 1
    - rm --all (3 件) → 全削除 + "3 件削除しました"
    - rm --all で 1 件失敗 → "2 件成功、1 件失敗" 等の集約メッセージ + exit 1
    - rm 引数なし + --all なし → cobra エラー
  - _Prompt: Implement the task for spec cli-commands, first run spec-workflow-guide to get the workflow guide then implement the task: Role: セッション CRUD コマンド実装者 | Task: sessions ls + rm を Test cases に従って TDD で実装。tabwriter で見やすい出力 | Restrictions: rm --all は失敗を集約してから報告 (途中 break しない、冪等) | _Leverage: persistence.Repository, text/tabwriter_ | _Requirements: 3.1-3.6_ | Success: 全テスト PASS、カバレッジ 90% 以上。完了後 log-implementation 記録、tasks.md 更新_

## Phase 5: export + Markdown

- [x] 11. Markdown フォーマッタ (pure 関数)
  - File: `internal/cli/markdown.go`, `internal/cli/markdown_test.go`
  - `markdownOpts{IncludeLog bool}` を定義
  - `formatSessionMarkdown(s *domain.Session, opts markdownOpts) string` を実装
  - 構造: 各ノード階層に応じた `#` レベル、Summary を `> ...` blockquote、Memo を `**メモ**: ...`、`IncludeLog=true` のとき `**you**:` / `**ai**:`
  - Purpose: pure 関数で Markdown を構築
  - _Leverage: domain.Session/Node, strings.Builder_
  - _Requirements: 4.2, 4.3_
  - _Test cases:_
    - root のみ (タイトルだけ) → `# タイトル\n`
    - root + 子 1 + 孫 1 → "# / ## / ### " 階層
    - Summary あり → 要約行 `> ...` が出力される
    - Memo あり → メモ行 `**メモ**: ...` が出力される
    - Memo 空 → メモ行なし
    - Messages あり + IncludeLog=true → `**you**:` / `**ai**:` 出力
    - Messages あり + IncludeLog=false → 会話ログセクション省略
    - Messages 空 → ログセクション自体なし
    - 出力が決定的 (同じ session → 同じ出力)
  - _Prompt: Implement the task for spec cli-commands, first run spec-workflow-guide to get the workflow guide then implement the task: Role: Markdown 整形を書く Go 開発者 | Task: formatSessionMarkdown を pure 関数として TDD で実装。階層は深さ + 1 を heading レベルに | Restrictions: domain の getter のみ使う (内部状態変更なし)。strings.Builder で効率的に | _Leverage: domain_ | _Requirements: 4.2, 4.3_ | Success: 全テスト PASS、カバレッジ 100%。完了後 log-implementation 記録、tasks.md 更新_

- [x] 12. export コマンド
  - File: `internal/cli/export.go`, `internal/cli/export_test.go`
  - `newExportCmd(c)` を実装。Args: 1 つ (id)、`--no-log` フラグ
  - LoadSession → formatSessionMarkdown → stdout
  - NotFound → printErr + exit 1
  - Purpose: ID 指定で Markdown 出力
  - _Leverage: persistence.Repository, formatSessionMarkdown_
  - _Requirements: 4.1, 4.4, 4.5_
  - _Test cases:_
    - 既存 ID → Markdown が stdout に出る (含むキーワード検証)
    - --no-log で会話ログが含まれない
    - 不存在 ID → printErr + exit 1
    - 引数なし → cobra エラー
  - _Prompt: Implement the task for spec cli-commands, first run spec-workflow-guide to get the workflow guide then implement the task: Role: ファイル出力を書く Go 開発者 | Task: export を Test cases に従って TDD で実装 | Restrictions: 出力は stdout 固定 (ファイル書き込みは利用者がリダイレクト) | _Leverage: persistence, markdown_ | _Requirements: 4.1, 4.4, 4.5_ | Success: 全テスト PASS、カバレッジ 90% 以上。完了後 log-implementation 記録、tasks.md 更新_

## Phase 6: TUI 起動 + main.go + 統合 + doc 整備

- [x] 13. TUI 起動コマンド (new / open)
  - File: `internal/cli/tui_cmds.go`, `internal/cli/tui_cmds_test.go`
  - `newNewCmd(c)`: `TUIRunner.Run(ctx, RunOpts{IsNew: true})` を呼ぶ
  - `newOpenCmd(c)`: 引数なしなら最新 session を ListSessions で取得、引数 1 つなら ID 指定
  - TUIRunner 未注入 → printErr "TUI is not available in this build" + exit 2
  - TUIRunner.Run のエラー → printErr + exit 1
  - Purpose: TUI 層への入り口
  - _Leverage: TUIRunner interface, Repository_
  - _Requirements: 5.1-5.5_
  - _Test cases:_
    - new → TUIRunner.Run が IsNew=true で 1 回呼ばれる (recordingTUIRunner)
    - open (no args) + 2 セッション → 最新 ID で IsNew=false 呼び出し
    - open (no args) + 0 セッション → "セッションがありません" + exit 1
    - open に id 引数 → IsNew=false, SessionID=指定値 で呼び出し
    - new + TUIRunner 未注入 → printErr + exit 2
    - TUIRunner.Run がエラーを返す → printErr + exit 1
  - _Prompt: Implement the task for spec cli-commands, first run spec-workflow-guide to get the workflow guide then implement the task: Role: 境界 hook を書く Go 開発者 | Task: new + open を Test cases に従って TDD で実装。TUIRunner はテスト内で recordingTUIRunner スタブを定義 | Restrictions: TUI 本体は実装しない | _Leverage: TUIRunner_ | _Requirements: 5.1-5.5_ | Success: 全テスト PASS、カバレッジ 90% 以上。完了後 log-implementation 記録、tasks.md 更新_

- [x] 14. cmd/veer/main.go + 統合テスト + Example + doc 拡充
  - File: `cmd/veer/main.go`, `internal/cli/integration_test.go`, `internal/cli/example_test.go`, `internal/cli/doc.go` (拡充)
  - main.go: config.New / persistence.NewFileRepository / registry.Default で本番依存を構築 → cli.NewRootCmd → Execute → 終了コード処理 (error が non-nil なら exit 1)
  - 統合テスト: memfs + memkc + httptest で `veer config set apikey.claude → verify` を貫通検証
  - Example: 典型コマンドの使い方を godoc 用に Output 付きで示す (例: `Example_configGet`)
  - doc.go: 「主要コマンド一覧」「TUIRunner 注入方法」「テスト方法」を記述
  - `go test ./internal/cli/... -cover` で 90% 以上を確認
  - Purpose: spec 完了 + 利用者向けドキュメント整備 + バイナリビルド可能化
  - _Leverage: 全タスク + cmd/veer/main.go_
  - _Requirements: 全要件_
  - _Test cases:_
    - main.go が `go build ./...` 成功 (コンパイル可能)
    - 統合: SetAPIKey → Verify (httptest 200) で `✓ Claude APIキーは有効です` が stdout に出る
    - Example が godoc + Output 検証で PASS
    - 全パッケージ ≥ 90% カバレッジ
  - _Prompt: Implement the task for spec cli-commands, first run spec-workflow-guide to get the workflow guide then implement the task: Role: パッケージ全体を仕上げる Go 開発者 | Task: main.go + 統合テスト + Example + doc を完成。バイナリ build 可能、統合シナリオ通過 | Restrictions: TUIRunner は main.go では nil 注入 (tui spec 未完成のため)。ldflags 注入は将来 (distribution spec)、main.go では `version = "dev"` をデフォルトに | _Leverage: 全実装_ | _Requirements: 全要件_ | Success: build 成功、統合テスト PASS、Example PASS、カバレッジ 90% 以上。完了後 log-implementation 記録、tasks.md `[x]` 最終更新_
