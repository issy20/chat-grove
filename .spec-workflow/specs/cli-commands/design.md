# Design Document — cli-commands

## Overview

`internal/cli` パッケージは Cobra ベースで `veer` バイナリのサブコマンドを
構築する。本パッケージはドメインロジックを持たず、引数パース → 既存レイヤ
(config / persistence / provider) のメソッド呼び出し → 結果整形 → 出力
だけを担当する。`cmd/veer/main.go` から呼ぶ唯一のエントリは
`cli.NewRootCmd(opts...).Execute()`。

## Code Reuse Analysis

### 既存コンポーネントの活用

- **`internal/config.Manager`**: 全 config コマンドの実体。
  `GetProvider`, `SetProvider`, `SetProviderConfig`, `UnsetProviderConfig`,
  `SetSummaryAuto`, `SetAPIKey`, `GetAPIKey`, `UnsetAPIKey`, `Display`,
  `Verify`, `Snapshot` を呼び出す。本パッケージはこれを公開しない。
- **`internal/persistence.Repository`**: sessions コマンドと export コマンドが
  `ListSessions`, `LoadSession`, `DeleteSession` を呼ぶ。
- **`internal/provider/registry.Resolver`**: `config.Manager.Verify` で
  既に注入済みのため、cli は直接触らない (Manager 経由で動作する)。
- **`internal/domain.Session` / `domain.Node`**: export 時の Markdown 整形で読み取り専用に走査する。

### 統合ポイント

- **`cmd/veer/main.go`** (新規): 本番依存をまとめて構築し、`cli.NewRootCmd` に
  注入。`Execute()` のエラーを exit code 1 にマップ。
- **TUI**: 本 spec は `TUIRunner` interface だけを公開。実装は `tui` spec で
  提供されるが、cli は import せず interface 越しに呼ぶ (DIP)。

## Architecture

### モジュラ設計原則

- **Single File Responsibility**: 1 サブコマンド = 1 ファイル
- **依存方向**: cli → (domain / persistence / config / provider)。逆方向ゼロ
- **テスト境界**: すべての依存は Functional Options で注入可能

```
                    ┌────────────────┐
                    │ cmd/veer/main  │
                    └────────┬───────┘
                             │ NewRootCmd(opts...)
                             ▼
                    ┌────────────────┐
                    │  cli (本 spec)  │
                    │  - NewRootCmd  │
                    │  - 各 cmd       │
                    │  - DSL parser  │
                    │  - markdown    │
                    │  - output      │
                    │  - TUIRunner I │
                    └────────┬───────┘
                             │
        ┌──────────┬─────────┼──────────┐
        ▼          ▼         ▼          ▼
  ┌─────────┐┌─────────┐┌─────────┐┌─────────┐
  │ config  ││persistence││ domain  ││  tui    │
  │ Manager ││Repository││ Session ││ Runner  │
  └─────────┘└─────────┘└─────────┘└─────────┘
                                    (interface
                                     only,
                                     impl by
                                     tui spec)
```

### パッケージ配置

```
internal/cli/
├── doc.go               // パッケージ概要
├── cli.go               // NewRootCmd + Option + 内部 config
├── output.go            // printOK / printErr / printWarn / printRaw
├── tui_runner.go        // TUIRunner interface + RunOpts
├── version.go           // newVersionCmd
├── config.go            // newConfigCmd (parent) + 全 sub (get/set/unset/verify)
├── config_dsl.go        // parseDottedKey + 型定義
├── sessions.go          // newSessionsCmd (parent + ls + rm)
├── export.go            // newExportCmd
├── markdown.go          // formatSessionMarkdown (pure 関数)
├── tui_cmds.go          // newNewCmd + newOpenCmd
└── *_test.go            // 各々
```

### コマンドツリー

```
veer
├── version              # バージョン表示
├── new                  # TUI: 新規セッション
├── open [<id>]          # TUI: 既存セッション再開 (引数なしは最新)
├── config
│   ├── get              # 設定一覧 (マスク済み)
│   ├── set <key> <val>  # 設定値変更 (dotted key)
│   ├── unset <key>      # 設定値削除
│   └── verify <key>     # API キー検証
├── sessions             # 一覧 (引数なしは ls 相当)
│   └── rm [<id>] [--all]
└── export <id> [--no-log]
```

## Components and Interfaces

### Component 1: NewRootCmd + Option

- **Purpose**: ルートコマンドの構築 + 全依存の Functional Options 注入
- **Interfaces** (`cli.go`):
  ```go
  type Option func(*config)

  type config struct {
      cfgMgr    *config.Manager
      repo      persistence.Repository
      tuiRunner TUIRunner
      stdout    io.Writer
      stderr    io.Writer
      clock     func() time.Time
      version   string
  }

  func NewRootCmd(opts ...Option) *cobra.Command

  // Functional Options
  func WithConfigManager(m *configpkg.Manager) Option
  func WithRepository(r persistence.Repository) Option
  func WithTUIRunner(r TUIRunner) Option
  func WithStdout(w io.Writer) Option
  func WithStderr(w io.Writer) Option
  func WithClock(c func() time.Time) Option
  func WithVersion(v string) Option
  ```
- **動作**:
  - デフォルトは stdout/stderr が `io.Discard` (テスト便宜)。本番 main は明示的に注入
  - 各サブコマンドは `c *config` を closure キャプチャして登録
  - `cmd.SilenceErrors = true`, `cmd.SilenceUsage = true` でエラー表示を本パッケージで制御
- **Reuses**: `spf13/cobra`

### Component 2: TUIRunner interface

- **Purpose**: TUI 起動の境界 (DIP)
- **Interfaces** (`tui_runner.go`):
  ```go
  type TUIRunner interface {
      Run(ctx context.Context, opts RunOpts) error
  }

  type RunOpts struct {
      IsNew     bool
      SessionID string  // IsNew=false のときに使う既存セッション ID
  }
  ```
- **Reuses**: `context`
- **本 spec での実装**: なし。テスト用に `recordingTUIRunner` を test 内で定義

### Component 3: 出力ヘルパ

- **Purpose**: `✓ / ✗ / ⚠` シンボル付きメッセージを統一表示
- **Interfaces** (`output.go`):
  ```go
  func printOK(w io.Writer, format string, args ...any)   // "✓ ..."
  func printErr(w io.Writer, format string, args ...any)  // "✗ ..."
  func printWarn(w io.Writer, format string, args ...any) // "⚠ ..."
  func printRaw(w io.Writer, format string, args ...any)  // 装飾なし
  ```
- **設計**: `--quiet` フラグで `printOK` を no-op にする実装は本 spec ではしない (シンプル化)。必要になったら関数を `Quiet bool` フィールド付きの struct method に refactor

### Component 4: dotted key DSL parser

- **Purpose**: `apikey.claude`, `model.groq`, `custom.endpoint`, `summary.auto`,
  `provider` を解析して構造化
- **Interfaces** (`config_dsl.go`):
  ```go
  type keyTarget int

  const (
      targetUnknown keyTarget = iota
      targetProvider             // "provider"
      targetAPIKey               // "apikey.<provider>"
      targetModel                // "model.<provider>"
      targetCustomEndpoint       // "custom.endpoint"
      targetCustomModel          // "custom.model"
      targetSummaryAuto          // "summary.auto"
  )

  type parsedKey struct {
      target   keyTarget
      provider string  // apikey.<>, model.<> のとき
  }

  func parseDottedKey(s string) (parsedKey, error)
  ```
- **判定ロジック**:
  - `s == "provider"` → `targetProvider`
  - `s == "summary.auto"` → `targetSummaryAuto`
  - `s == "custom.endpoint"` → `targetCustomEndpoint`
  - `s == "custom.model"` → `targetCustomModel`
  - `strings.HasPrefix(s, "apikey.")` → `targetAPIKey`, provider = 後半
  - `strings.HasPrefix(s, "model.")` → `targetModel`, provider = 後半
  - 上記いずれでもない → エラー (`invalid key: ...`)
- **Reuses**: `strings`

### Component 5: config コマンド

- **Purpose**: `veer config {get,set,unset,verify}` の実装
- **Interfaces** (`config.go`):
  ```go
  func newConfigCmd(c *config) *cobra.Command
  // 内部で newConfigGetCmd / newConfigSetCmd / newConfigUnsetCmd /
  // newConfigVerifyCmd を作って AddCommand
  ```
- **set のディスパッチ** (parsedKey → Manager 呼び出し):
  | parsedKey | Manager 呼び出し |
  |---|---|
  | `targetProvider` | `SetProvider(value)` |
  | `targetAPIKey` (provider=p) | `SetAPIKey(p, value)` → SaveOutcome の表示 |
  | `targetModel` (provider=p) | `Snapshot().Providers[p]` を取って Model 更新 → `SetProviderConfig` |
  | `targetCustomEndpoint` | "custom" の ProviderConfig を upsert (Type="openai-compat") |
  | `targetCustomModel` | 同上 |
  | `targetSummaryAuto` | `parseBool(value)` → `SetSummaryAuto` |
- **unset**: `targetAPIKey` のみ受け付け。それ以外は「unset は apikey 系のみサポート」エラー
- **verify**: `targetAPIKey` のみ受け付け。`Manager.Verify(ctx, provider)` のエラー種別ごとにメッセージ:
  - nil → `✓ <Provider> APIキーは有効です`
  - `provider.ErrAuth` → `✗ <Provider> APIキーが無効です (401 Unauthorized)`
  - `provider.ErrRateLimit` → `✗ レート制限`
  - `provider.ErrNetwork` → `✗ ネットワークエラー`
  - `provider.ErrServer` → `✗ サーバエラー`
  - `provider.ErrMalformedResponse` → `✗ プロバイダー応答が不正です`
  - `provider.ErrUnknownProvider` → `✗ 未知のプロバイダー: ...`
  - `config.ErrKeyNotSet` → `✗ APIキーが設定されていません`
  - `config.ErrVerifierNotConfigured` → `✗ Verifier が未設定です`
  - その他 → エラー本文を `✗` 付きで出力
- **get**: `Manager.Display()` の `DisplayInfo` を整形:
  ```
  provider: claude
  apikey.claude:  sk-ant-...wxyz   (keychain)
  apikey.openai:  未設定
  apikey.gemini:  AIza...4321      (config)
  summary.auto:   true
  ```

### Component 6: sessions コマンド

- **Purpose**: `veer sessions` (一覧) と `veer sessions rm` の実装
- **Interfaces** (`sessions.go`):
  ```go
  func newSessionsCmd(c *config) *cobra.Command
  ```
- **list**: `Repository.ListSessions()` 結果を `tabwriter` でカラム整形:
  ```
  ID                    Title         Updated
  2026-04-14_abc123     機械学習      2026-04-14 10:30
  ```
- **rm**:
  - `--all` フラグ単体: 全 ID を取得 → 個別 Delete (失敗は集計してから報告)
  - 単発の `id` 引数: 単発削除。NotFound エラーは stderr + exit 1
- **Reuses**: `text/tabwriter`

### Component 7: export コマンド + Markdown フォーマッタ

- **Purpose**: `veer export ID` で Markdown 出力
- **Interfaces** (`export.go`, `markdown.go`):
  ```go
  func newExportCmd(c *config) *cobra.Command

  type markdownOpts struct {
      IncludeLog bool
  }
  // pure 関数。テストはテーブル駆動で多様な session 構造を検証
  func formatSessionMarkdown(s *domain.Session, opts markdownOpts) string
  ```
- **Markdown 構造** (`SPECIFICATION.md` 準拠):
  ```markdown
  # <root.title>

  ## <child.title>
  > <child.summary>

  **メモ**: <child.memo>

  ### 会話ログ
  **you**: ...
  **ai**: ...

  ## <child2.title>
  ...
  ```
- **`--no-log`**: `IncludeLog=false` で会話ログセクションを省略
- **Reuses**: `internal/domain.Session/Node` の読み取り API。`strings.Builder` で
  効率的に組み立て

### Component 8: TUI 起動コマンド

- **Purpose**: `veer new` / `veer open [ID]` で TUIRunner を呼ぶ
- **Interfaces** (`tui_cmds.go`):
  ```go
  func newNewCmd(c *config) *cobra.Command
  func newOpenCmd(c *config) *cobra.Command
  ```
- **動作**:
  - `new`: `c.tuiRunner == nil` ならエラー "TUI is not available"。それ以外は `Run(ctx, RunOpts{IsNew: true})`
  - `open` (引数なし): `Repository.ListSessions()` → 最新 ID を選ぶ。0 件ならエラー
  - `open <ID>`: `Run(ctx, RunOpts{IsNew: false, SessionID: id})`
- **Reuses**: TUIRunner interface + Repository

### Component 9: version コマンド

- **Purpose**: `veer version`, `veer --version`
- **Interfaces** (`version.go`):
  ```go
  func newVersionCmd(c *config) *cobra.Command
  ```
- **動作**:
  - `c.version == ""` なら `dev`
  - `--verbose` で `runtime.Version()`, `runtime.GOOS`, `runtime.GOARCH` も併記

## Data Models

本 spec で新たに導入するデータ型は以下:

```go
// tui_runner.go
type RunOpts struct {
    IsNew     bool
    SessionID string
}

// config_dsl.go
type keyTarget int
type parsedKey struct {
    target   keyTarget
    provider string
}
```

その他は既存パッケージの型 (`config.Config`, `config.DisplayInfo`,
`config.SaveOutcome`, `domain.Session`, `domain.Node`,
`persistence.NotFoundError` 等) を直接利用する。

## Error Handling

### エラー → 終了コード方針

- 各コマンドは `RunE` で error を返す
- `cmd.SilenceErrors = true` で Cobra 自動メッセージを抑制
- ルートで `Execute()` の戻り値を見て、`*ExitError{Code: 1}` 等の sentinel を介さず
  単純に「error が non-nil なら exit code 1」とする (シンプル方針)
- 各コマンド内で stderr に `printErr` を呼んでからエラーを返す (二重表示にならないよう
  Cobra の自動エラーは抑制済み)

### 主要なエラーシナリオ

1. **dotted key パース失敗** (`apikey`, `xxx.yyy`):
   - **Handling**: `parseDottedKey` が error を返す → printErr "invalid key syntax: ..."
   - **Exit**: 1

2. **config.InvalidProviderError**:
   - **Handling**: provider 名検証失敗。printErr "invalid provider name: ..."
   - **Exit**: 1

3. **config.KeyNotSetError** (verify 時):
   - **Handling**: printErr "APIキーが設定されていません" + ヒント `veer config set apikey.PROVIDER VALUE` を案内
   - **Exit**: 1

4. **persistence.NotFoundError** (sessions rm / export):
   - **Handling**: printErr "セッションが見つかりません: ID"
   - **Exit**: 1

5. **provider.ProviderError** (verify 時):
   - **Handling**: Code 別に printErr (上の Component 5 verify 表参照)
   - **Exit**: 1

6. **TUI 未注入** (new/open):
   - **Handling**: printErr "TUI is not available in this build"
   - **Exit**: 2 (システム由来エラー)

7. **ファイル I/O エラー** (`config.ErrIO`, `persistence.ErrIO`):
   - **Handling**: printErr "I/O エラー: %s" (元エラーメッセージを流用、API キーは含まれない)
   - **Exit**: 1

## Testing Strategy

### Unit Testing

- **dotted key parser** (`config_dsl.go`): table-driven で正常 5 + 異常 6 ケース
- **Markdown フォーマッタ** (`markdown.go`): table-driven で空ノード / 単一ノード / 多階層 / メモ付き / `--no-log` / 空 messages を検証
- **出力ヘルパ** (`output.go`): bytes.Buffer + ✓/✗/⚠ プレフィックス検証

### Command Testing

各コマンドは以下のテンプレートで:

```go
func TestConfigGet_DisplaysAllFields(t *testing.T) {
    mem := persistencefs.NewMem()
    mk := keychain.NewMem()
    _ = mk.Set("claude", "sk-ant-1234567890")
    cfgMgr, _ := config.New(config.WithBaseDir("/v"), config.WithFS(mem), config.WithKeychain(mk))
    _ = cfgMgr.SetProvider("claude")

    var stdout, stderr bytes.Buffer
    cmd := NewRootCmd(
        WithConfigManager(cfgMgr),
        WithStdout(&stdout),
        WithStderr(&stderr),
    )
    cmd.SetArgs([]string{"config", "get"})
    require.NoError(t, cmd.Execute())
    assert.Contains(t, stdout.String(), "provider: claude")
    assert.Contains(t, stdout.String(), "sk-ant...7890")
}
```

### Integration Testing

- `bytes.Buffer` 出力 + memfs + memkc + httptest を組み合わせ、`config verify`
  が provider レイヤまで貫通することを 1 シナリオ検証
- TUIRunner はテスト用 stub (`recordingTUIRunner`) で `Run` 呼び出しの引数を記録

### End-to-End

- 実バイナリ実行は本 spec ではしない (`distribution` で QA 想定)
- カバレッジ目標: 90% 以上

## トレードオフと将来拡張

- **Cobra への lock-in**: 採用後の差し替えは大変だが、Go 標準的な選択肢として
  受容できる
- **エクスポート形式が Markdown のみ**: JSON / HTML 出力は将来仕様で必要になれば
  formatter インターフェースに昇格
- **`--quiet` フラグ未実装** (本 spec ではシンプル化): 必要になったら
  `printOK` を `outputter` 構造体メソッドに refactor
- **`veer update` コマンド**: distribution spec で実装。本 spec では未提供
  (利用者には `--help` から見えないようにする)
- **多言語対応**: 現状日本語固定 (`✓ APIキーをキーチェーンに保存しました` 等)。
  i18n が必要になれば文字列リソースを別モジュールに切り出す
