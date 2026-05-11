# Requirements Document — cli-commands

## Introduction

Veer の **コマンドラインインターフェース層** を定義する。`veer` バイナリの
サブコマンドルーティング (`config`, `sessions`, `export`, `version`, TUI
起動など) と、各コマンドが既存のドメインレイヤ (config/persistence/provider)
を呼び出して結果を整形 → stdout/stderr に出力する責務を担う。

`SPECIFICATION.md` の以下のセクションを実現する:

- 「APIキーの操作コマンド」(`veer config set/unset/get/verify`)
- 「コマンド設計」セクション全体 (sessions/export/config/version/TUI 起動)
- 「キーが無効な場合の挙動」(verify 失敗時のメッセージ)

**スコープ外** (別 spec で扱う):

- TUI 本体 (Bubble Tea ベースの画面実装) → `tui` (本 spec では起動 hook のみ用意)
- `veer update` (GitHub API でバージョン取得) → `distribution`
- ビルド / リリース / クロスコンパイル → `distribution`

設計上の重要ポイント:

- **Cobra ベース** で実装 (Go の標準的な CLI フレームワーク)
- **依存はすべて注入**: `config.Manager` / `persistence.Repository` /
  `provider.Resolver` / TUI runner / 出力先 io.Writer / 時計 / 環境変数取得
  関数を Functional Options で注入。テスト時はスタブ化
- **dotted key DSL** (`apikey.claude`, `model.groq`, `custom.endpoint` 等) を
  config コマンド内でパースし、対応する Manager メソッド呼び出しに変換
- **TUI 起動は hook 注入**: 本 spec は `TUIRunner interface` を定義するだけで
  実装は持たず、`tui` spec が実装を提供する。本 spec のテスト中は no-op
  ランナーで起動済みフラグを立てるだけ
- **出力は io.Writer 経由**: stdout/stderr を `*cobra.Command` の Out/Err に
  バインドし、テストで `bytes.Buffer` で内容を検証可能に
- **エラーは終了コード + stderr メッセージ**: Cobra の `RunE` でエラーを返し、
  上位で終了コードを設定 (0=成功, 1=ユーザエラー, 2=システムエラー想定)

## Alignment with Product Vision

`SPECIFICATION.md` の以下のフローを 1 つの `veer` バイナリで実現:

```
$ veer config set provider claude
✓ プロバイダーを claude に設定しました

$ veer config set apikey.claude sk-ant-xxx
✓ APIキーをキーチェーンに保存しました

$ veer config get
provider: claude
apikey.claude:  sk-ant-...xxxx
apikey.openai:  未設定
apikey.gemini:  未設定

$ veer config verify apikey.claude
✓ Claude APIキーは有効です

$ veer sessions
ID                    Title         Updated
2026-04-14_abc123    機械学習      2026-04-14 10:30

$ veer export 2026-04-14_abc123 > ml.md
$ veer new           # → TUI 起動 (本 spec では起動 hook の呼び出しまで)
```

## Requirements

### Requirement 1: ルートコマンドとグローバルフラグ

**User Story:** 利用者として、`veer` というバイナリ名から階層的なサブコマンド (`veer config get`, `veer sessions rm`, etc.) を起動でき、共通のグローバルフラグでヘルプ・バージョン表示が可能であってほしい。

#### Acceptance Criteria

1. WHEN 利用者が `veer --help` を実行する THEN system SHALL 全サブコマンド一覧と短い説明を表示し、終了コード 0 で終了する
2. WHEN 利用者が `veer --version` を実行する THEN system SHALL バージョン文字列を 1 行で出力し、終了コード 0 で終了する (実体は `veer version` と同じ)
3. WHEN 利用者がサブコマンド名なしで `veer` を実行する THEN system SHALL ヘルプを表示する (TUI 自動起動はせず明示的なコマンド `veer new` を要求)
4. WHEN 利用者が未定義のサブコマンドを実行する THEN system SHALL `unknown command` エラーをstderr に出して終了コード 1 で終了する

### Requirement 2: config get / set / unset / verify

**User Story:** ユーザとして、API キーやプロバイダー設定を `veer config` 系のサブコマンドで管理したい。dotted key (`apikey.claude`, `model.groq`, `custom.endpoint`) で設定対象を指定できると一貫していて覚えやすい。

#### Acceptance Criteria

1. WHEN `veer config set provider claude` を実行する THEN system SHALL `Manager.SetProvider("claude")` を呼び、成功時に `✓ プロバイダーを claude に設定しました` を出力する
2. WHEN `veer config set apikey.<provider> <key>` を実行する THEN system SHALL `Manager.SetAPIKey(provider, key)` を呼び、`SaveOutcome.UsedKeychain` に応じて以下を出力する:
   - 成功 (keychain): `✓ APIキーをキーチェーンに保存しました`
   - フォールバック: `⚠ キーチェーンが利用できません` + `~/.config/veer/config.json に保存しました (パーミッション: 600)`
3. WHEN `veer config set model.<provider> <model>` を実行する THEN system SHALL 既存 `ProviderConfig` を読み (なければ新規)、Model フィールドを更新して `Manager.SetProviderConfig` を呼ぶ
4. WHEN `veer config set custom.endpoint <url>` または `custom.model <name>` を実行する THEN system SHALL provider 名 `"custom"` の ProviderConfig (Type=`openai-compat`) を更新する
5. WHEN `veer config set summary.auto <bool>` を実行する THEN system SHALL `Manager.SetSummaryAuto(parseBool(...))` を呼ぶ
6. WHEN `veer config unset apikey.<provider>` を実行する THEN system SHALL `Manager.UnsetAPIKey(provider)` を呼び、成功時に `✓ APIキーを削除しました` を出力する
7. WHEN `veer config get` を実行する THEN system SHALL `Manager.Display()` を呼び、Provider / 各 API キーの状態 (マスク済みキー or `未設定`) / Summary 設定を整形して出力する
8. WHEN `veer config verify apikey.<provider>` を実行する THEN system SHALL `Manager.Verify(ctx, provider)` を呼び、`nil` なら `✓ <Provider> APIキーは有効です`、`*provider.ProviderError{Code: ErrAuth}` なら `✗ <Provider> APIキーが無効です (401 Unauthorized)`、その他のエラーは類別ごとに対応するメッセージを出力する
9. WHEN dotted key の形式が不正 (例: `apikey`, `model`, `apikey.foo.bar`) THEN system SHALL `invalid key syntax` エラーを stderr に出力し終了コード 1
10. WHEN provider 名がホワイトリスト外 (validateProviderName 違反) THEN system SHALL `*config.InvalidProviderError` を上位レイヤから受けてユーザに `invalid provider name` を提示する

### Requirement 3: セッション管理 (sessions サブコマンド)

**User Story:** ユーザとして、過去のセッション一覧を見たり、不要なセッションを削除したりしたい。

#### Acceptance Criteria

1. WHEN `veer sessions` を実行する THEN system SHALL `Repository.ListSessions()` を呼び、ID / Title / UpdatedAt をテーブル形式 (3 カラム、ヘッダ付き) で出力する
2. WHEN セッションが 0 件 THEN system SHALL `セッションがありません` を表示し終了コード 0
3. WHEN `veer sessions rm <id>` を実行する THEN system SHALL `Repository.DeleteSession(id)` を呼び、成功時に `✓ セッション <id> を削除しました` を出力する
4. WHEN `veer sessions rm <id>` で対象が存在しない THEN system SHALL `*persistence.NotFoundError` を受けて `✗ セッションが見つかりません: <id>` を出して終了コード 1
5. WHEN `veer sessions rm --all` を実行する THEN system SHALL 全セッション ID を取得して個別に DeleteSession を呼ぶ。失敗があれば失敗ログを残しつつ継続、最後に成功件数を報告する
6. WHEN `veer sessions rm` で id も `--all` も指定がない THEN system SHALL 引数不足エラーを出して終了コード 1

### Requirement 4: エクスポート (export サブコマンド)

**User Story:** セッションの内容を Markdown 形式でファイルに残したい (要約 + メモ + 会話ログ全件、もしくは要約 + メモのみ)。

#### Acceptance Criteria

1. WHEN `veer export <id>` を実行する THEN system SHALL `Repository.LoadSession(id)` で取得した `domain.Session` を Markdown に整形して stdout に出力する
2. Markdown 形式は `SPECIFICATION.md` の「エクスポート (Markdown)」セクションに準拠:
   - セッションタイトル (root.title) を `# <title>` で
   - 各ノードを階層 (1 段下がるごとに `##`, `###`, ...) で出力
   - 要約 (summary) を blockquote `> ...` で表示
   - メモがあれば `**メモ**: <memo>`
   - 会話ログを `**you**: ...` / `**ai**: ...` 形式で出力
3. WHEN `--no-log` フラグ付き THEN system SHALL 会話ログ (messages) を含めず、要約 + メモまでで止める
4. WHEN セッションが存在しない THEN system SHALL `*persistence.NotFoundError` を受けて stderr にメッセージ、終了コード 1
5. WHEN id が引数で渡されない THEN system SHALL 引数不足エラー、終了コード 1

### Requirement 5: TUI 起動 (new / open サブコマンド)

**User Story:** 私は会話を続けたいので、`veer new` で新規セッションを TUI で開始し、`veer open` または `veer open <id>` で過去のセッションを再開したい。

#### Acceptance Criteria

1. WHEN 本 spec のスコープで `veer new` を実行する THEN system SHALL 注入された `TUIRunner` インターフェースの `Run(ctx, runOpts)` を `IsNew=true` で呼ぶ
2. WHEN `veer open` (引数なし) を実行する THEN system SHALL `Repository.ListSessions()` の最新エントリを選び `TUIRunner.Run(ctx, runOpts)` を `IsNew=false, SessionID=最新ID` で呼ぶ。セッションが 0 件なら `セッションがありません` + 終了コード 1
3. WHEN `veer open <id>` を実行する THEN system SHALL `TUIRunner.Run(ctx, runOpts)` を `IsNew=false, SessionID=<id>` で呼ぶ
4. WHEN TUIRunner が未注入 (本 spec のテスト時) THEN system SHALL `TUI is not available in this build` を stderr に出して終了コード 2
5. WHEN TUIRunner.Run がエラーを返す THEN system SHALL そのエラーメッセージを stderr に出して終了コード 1

### Requirement 6: バージョン表示 (version サブコマンド)

**User Story:** 利用者として、現在使っている Veer のバージョンを `veer version` で確認したい。

#### Acceptance Criteria

1. WHEN `veer version` を実行する THEN system SHALL バージョン文字列 (ldflags 注入想定の変数) を 1 行で出力し終了コード 0
2. WHEN ldflags でバージョンが注入されていない (開発ビルド) THEN system SHALL `dev` を出力する
3. WHEN `veer version --verbose` を実行する THEN system SHALL バージョン + Go バージョン + OS/Arch + ビルド時刻 (ldflags 注入想定) を複数行で出力する

### Requirement 7: 出力フォーマット統一

**User Story:** 利用者として、コマンド全体で一貫した出力スタイル (`✓` 成功 / `✗` エラー / `⚠` 警告) を見たい。スクリプトから利用しやすいよう機械可読モードも欲しい。

#### Acceptance Criteria

1. WHEN 通常モード THEN system SHALL UTF-8 のシンボル (`✓` / `✗` / `⚠`) を使ってステータスを表示する
2. WHEN `--quiet` フラグが指定された THEN system SHALL 成功メッセージを抑制し、エラーのみ stderr に出力する (副作用は実行される)
3. WHEN ターミナル出力先が TTY でない (pipe / redirect) AND 自動判定が有効 THEN system SHALL シンボルを ASCII (`OK` / `NG` / `WARN`) に縮退してもよい (実装上は固定の UTF-8 でも可、本 spec では強制しない)

### Requirement 8: エントリポイントと依存注入

**User Story:** Veer 本体 (`cmd/veer/main.go`) は最小限の wiring だけを行い、テストでは内部依存をすべて差し替えられるようにしたい。

#### Acceptance Criteria

1. WHEN `cmd/veer/main.go` から `cli.NewRootCmd(...)` を呼ぶ THEN system SHALL `*cobra.Command` を返し、`Execute()` で全コマンドが起動可能になる
2. WHEN `NewRootCmd` を呼ぶ THEN system SHALL Functional Options で以下を注入できる:
   - `WithConfigManager(*config.Manager)` (省略時は本番コンストラクタを呼ぶ)
   - `WithRepository(persistence.Repository)`
   - `WithResolver(registry.Resolver)`
   - `WithTUIRunner(TUIRunner)` (本 spec では nil 可、未注入時は requirement 5.4 のメッセージ)
   - `WithStdout(io.Writer)` / `WithStderr(io.Writer)` (省略時は os.Stdout/os.Stderr)
   - `WithClock(func() time.Time)`
   - `WithVersion(string)` (ldflags 注入用)
3. WHEN テストで全コマンドを実行する THEN system SHALL 実 OS リソース (ファイルシステム / キーチェーン / HTTP / TUI) を使わず、注入されたモック/スタブだけで完結する

## Non-Functional Requirements

### Code Architecture and Modularity

- **Single Responsibility**: 各サブコマンドは独立した Go ファイル (1 ファイル 1 コマンド) で実装
- **Modular Design**: dotted key DSL のパースは独立した pure 関数。Markdown フォーマッタも独立 pure 関数
- **Dependency Management**: cli パッケージは domain / persistence / config / provider に依存するが、逆方向の依存はゼロ
- **Clear Interfaces**: 公開 API は `NewRootCmd`, `TUIRunner` interface, `Option` 型に絞る

### Performance

- 起動時間: cold start で `veer --help` が 100ms 以内に返る (Cobra のオーバーヘッド程度)
- 大量セッション (~1000 件) の `veer sessions` でもメモリ常駐を避け、ストリーミングで出力できることが望ましい (本 spec では Repository.ListSessions が一括返却前提なので max 100 件想定で OK)

### Security

- API キー本体を stdout に出力しない (config get では必ず maskAPIKey を経由)
- ログファイル / クラッシュレポートに API キーを書かない (本 spec ではログ出力なし)
- `--verbose` 等のデバッグ系フラグでも API キーを露出しない

### Reliability

- どのコマンドも内部で panic させない。回復可能なエラーは `error` として返す
- ファイル I/O / HTTP / キーチェーンの失敗はすべて err として上位に伝播し、stderr + 終了コード 1 で終了
- 部分的に失敗した操作 (例: `sessions rm --all`) は失敗を集約してから報告

### Testability

- すべてのコマンドは `bytes.Buffer` を Out/Err に注入して stdout/stderr の内容を assert できる
- 依存はすべて interface or 関数オプションで差し替え可能
- カバレッジ目標: 90% 以上

### Compatibility

- Go 1.25 以上
- ターミナルは UTF-8 想定。Windows でも Cobra が正しく動くこと
- 環境変数 `NO_COLOR` を尊重 (色付きを行う場合)。本 spec では色付けは最小限 (Cobra デフォルト) に留める
