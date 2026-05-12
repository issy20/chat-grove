# Design Document — tui

## Overview

`internal/tui` パッケージは Bubble Tea (Elm Architecture) ベースのフルスクリーン TUI を
実装し、`cli.TUIRunner` interface を満たす `Runner` を公開する。`cmd/veer/main.go` は
`tui.NewRunner(...)` を構築して `cli.WithTUIRunner(...)` で注入する。

設計の核は次の 4 点:

1. **Model is the single source of truth**: 描画状態・フォーカス・入力モード・
   セッションスナップショット・進行中の要求 ID をすべて `Model` の値型フィールドで
   保持する (Bubble Tea の規約)。
2. **副作用は tea.Cmd**: AI 通信 / 保存 / 要約 / リサイズ後の再計算は `tea.Cmd` に
   閉じ込め、Update は決定的な状態遷移のみ。
3. **依存は Functional Options で注入**: 本物の Repository / Resolver / Manager は
   main で渡し、テストでは fake で差し替える。
4. **Layout は Lip Gloss で計算可能な関数**: `layout(model)` から各ペインの
   width/height を導出し、View はその枠内でレンダリングする。

本 spec では `internal/tui` 配下に 1 ファイル 1 担当の構成で 12〜15 ファイル程度を
新規作成し、`cmd/veer/main.go` から `cli.WithTUIRunner(tuiRunner)` を渡す行を 1 行
追加する。

## Code Reuse Analysis

### 既存コンポーネントの活用

- **`internal/cli.TUIRunner` interface**: 本 spec が満たすターゲット。`cli.RunOpts`
  をそのまま受け、`Run(ctx, opts) error` を返す型を提供する。cli パッケージは
  本 spec を import せず、main 経由でのみ繋がる。
- **`internal/domain.Session`**: TUI の中央状態。`NewSession` で生成、`Dive` /
  `Branch` / `Up` / `GoToRoot` / `GoToID` / `GoToTitle` / `Reparent` /
  `DeletePromote` / `DeleteRecursive` を呼び出す。Walk / Children / Path で
  tree ペイン描画。
- **`internal/domain.Node`**: `Title` / `Summary` / `Memo` / `Messages` を読み、
  `Rename` / `SetMemo` / `SetSummary` / `AppendMessage` を書き込む。
- **`internal/persistence.Repository`**: `NewSessionID` (新規)、`LoadSession`
  (`open <id>`)、`SaveSession` (ターン後 / メモ更新後)、`ListSessions` は
  cli 側で消費するので本 spec では使わない。
- **`internal/provider.Provider`**: `Chat(ctx, ChatRequest)` を非同期 cmd で呼ぶ。
  System prompt は `provider.BuildSystemPrompt(tree, current)` で組み立て、
  1 ターン目は `GenerateTitle = true`。
- **`internal/provider.Summarize`**: `/summarize` および自動要約で使用。
- **`internal/provider/registry.Resolver` (interface)**: プロバイダー名 →
  `provider.Provider`。本 spec はこの interface を消費するだけ (実体は registry.Default
  が main で注入)。
- **`internal/config.Manager`**: `GetProvider()` / `Snapshot().Summary.Auto` を読み、
  TUI 起動時のプロバイダー解決と自動要約 ON/OFF 判定で使用。

### 統合ポイント

- **`cmd/veer/main.go`**: `tui.NewRunner(...)` を構築し `cli.WithTUIRunner(...)` で
  注入。本 spec の最後に main 側を 1 ブロック追加して TUI を有効化する。
- **`go.mod`**: `github.com/charmbracelet/bubbletea` / `lipgloss` / `bubbles` を
  追加。indirect deps として `muesli/termenv` 等が入る想定。

## Architecture

### モジュラ設計原則

- **Single File Responsibility**: 1 機能 1 ファイル
- **依存方向**: tui → (domain / persistence / provider / provider/registry / config / cli interface)。
  tui からの逆方向依存ゼロ
- **State 集約**: Model が単一の状態源。Update は old Model + msg → new Model + cmd

```
                ┌────────────────┐
                │ cmd/veer/main  │
                └────────┬───────┘
                         │ NewRunner(opts...)
                         ▼
                ┌────────────────┐
                │  tui (本 spec) │
                │                │
                │  Runner        │
                │   ↓ (BubbleTea program)
                │  Model         │
                │   ↑↓ Update    │
                │   ↓ View       │
                │   ↓ tea.Cmd    │
                └────────┬───────┘
                         │
       ┌─────────┬───────┼─────────┬──────────┐
       ▼         ▼       ▼         ▼          ▼
  ┌────────┐┌─────────┐┌────────┐┌─────────┐┌─────────┐
  │ domain ││persistence││provider││registry ││ config  │
  │Session ││Repository ││Provider││Resolver ││ Manager │
  └────────┘└─────────┘└────────┘└─────────┘└─────────┘

       (cli.TUIRunner interface は cli 側で定義、
        tui パッケージはそれを満たすだけで cli を import する)
```

### パッケージ配置

```
internal/tui/
├── doc.go                 // パッケージ概要
├── runner.go              // NewRunner + Option + Runner.Run (cli.TUIRunner 実装)
├── options.go             // Functional Options
├── model.go               // Model 構造体 + 初期化
├── update.go              // Model.Update メッセージディスパッチ
├── view.go                // Model.View レイアウト + 各ペイン描画
├── layout.go              // pane 幅/高さ計算 (純粋関数)
├── styles.go              // Lip Gloss スタイル定義
├── keymap.go              // 各フォーカスのキーバインド表
├── input_modes.go         // 入力モード state machine 定義
├── messages.go            // tea.Msg 全種類 (chatReply / chatErr / saveDone / ...)
├── chat_cmd.go            // Provider.Chat を tea.Cmd でラップ
├── summary_cmd.go         // provider.Summarize を tea.Cmd でラップ
├── save_cmd.go            // Repository.SaveSession を tea.Cmd でラップ
├── tree_view.go           // Session → provider.TreeView 変換 + 表示用 flat 化
├── command_parser.go      // /dive 等のテキストコマンドパース (純粋関数)
├── help.go                // ヘルプオーバーレイ
└── *_test.go              // 各々
```

## Components and Interfaces

### Component 1: Runner + Option (公開 API)

- **Purpose**: `cli.TUIRunner` を満たす型を提供。Bubble Tea プログラムを起動して
  ブロック実行する。
- **Interfaces** (`runner.go`):

  ```go
  package tui

  type Option func(*runnerConfig)

  type runnerConfig struct {
      resolver registry.Resolver
      repo     persistence.Repository
      cfgMgr   *config.Manager
      clock    func() time.Time
      idGen    domain.IDGenerator
      input    io.Reader   // テスト時 bytes.Buffer 注入
      output   io.Writer   // テスト時 bytes.Buffer 注入
  }

  type Runner struct {
      cfg runnerConfig
  }

  func NewRunner(opts ...Option) (*Runner, error)
  func (r *Runner) Run(ctx context.Context, runOpts cli.RunOpts) error
  ```

- **動作**:
  - `NewRunner` は必須依存 (resolver / repo / cfgMgr) の存在を検証
  - `Run` は (1) プロバイダー解決、(2) セッションロード or 新規生成、(3)
    Bubble Tea プログラム作成、(4) `tea.WithContext(ctx)` で cancel 連動、
    (5) `program.Run()` をブロック呼び出し
- **Reuses**: `bubbletea.Program`, `cli.RunOpts`, `registry.Resolver`,
  `persistence.Repository`, `config.Manager`

### Component 2: Functional Options

- **Purpose**: 必須/任意の依存を 1 つずつ注入。
- **Interfaces** (`options.go`):

  ```go
  func WithResolver(r registry.Resolver) Option
  func WithRepository(r persistence.Repository) Option
  func WithConfigManager(m *config.Manager) Option
  func WithClock(c func() time.Time) Option
  func WithIDGenerator(g domain.IDGenerator) Option
  func WithInput(r io.Reader) Option
  func WithOutput(w io.Writer) Option
  ```

- **デフォルト**:
  - `clock = time.Now().UTC`
  - `idGen = domain.NewSequentialIDGenerator()` (domain 既存)
  - `input = os.Stdin`, `output = os.Stdout`
  - `resolver / repo / cfgMgr = nil` → `NewRunner` がエラーで弾く

### Component 3: Model (state)

- **Purpose**: TUI の単一状態源。Update が更新、View が読む。
- **Interfaces** (`model.go`):

  ```go
  type Model struct {
      // 不変依存 (Runner から注入)
      provider provider.Provider
      repo     persistence.Repository
      cfgMgr   *config.Manager
      clock    func() time.Time
      idGen    domain.IDGenerator

      // セッション状態
      session   *domain.Session
      sessionID string
      modelName string  // タイトルバー表示用 (cfg.Provider.Model)

      // UI 状態
      width, height int
      focus         focusPane         // tree / chat / input / memo
      mode          inputMode         // normal / dive / branch / rename / reparent / memoEdit / deleteConfirm / deleteRecursiveConfirm / help
      treeCursor    domain.NodeID     // tree ペインの選択ノード
      chatScroll    int               // chat ペインのスクロール位置
      input         textinput.Model   // bubbles textinput
      memoArea      textarea.Model    // bubbles textarea

      // 進行中の状態
      pending       pendingState      // 進行中の cmd 識別 (chat / summary / save)
      flash         flashMessage      // chat 下部の一時メッセージ (✗ / ⚠)

      // 保存対象 cmd の dedup 用 token
      saveTokenSeq uint64
  }

  type focusPane int
  const (
      focusTree focusPane = iota
      focusChat
      focusInput
      focusMemo
  )
  ```

- **Reuses**: `bubbles/textinput`, `bubbles/textarea`, `domain.Session`, `domain.NodeID`

### Component 4: Update (state machine)

- **Purpose**: Bubble Tea の `tea.Msg` を受け、新 Model + tea.Cmd を返す。
- **Interfaces** (`update.go`):

  ```go
  func (m Model) Init() tea.Cmd
  func (m Model) Update(msg tea.Msg) (tea.Model, tea.Cmd)
  ```

- **メッセージ分岐**:

  | Msg 型 | ハンドラ | 主な遷移 |
  |---|---|---|
  | `tea.WindowSizeMsg` | `onResize` | width/height 更新、ペイン再計算 |
  | `tea.KeyMsg` | `onKey` | `mode` × `focus` で振り分け |
  | `chatReplyMsg` | `onChatReply` | assistant メッセージ追加 → save cmd |
  | `chatErrorMsg` | `onChatError` | flash にエラー、user msg を rollback |
  | `summaryDoneMsg` | `onSummaryDone` | 対象ノードに SetSummary → save cmd |
  | `summaryErrorMsg` | `onSummaryError` | flash に `⚠ 要約失敗` |
  | `saveDoneMsg` | `onSaveDone` | flash に `⚠` 出さない (成功は無音) |
  | `saveErrorMsg` | `onSaveError` | flash に `⚠ 自動保存失敗` |
  | `flashExpireMsg` | `onFlashExpire` | flash クリア |

- **キー入力分岐 (onKey)**:
  - `mode == help` → `?`/`q`/`Esc` で閉じる
  - `mode == deleteConfirm` / `deleteRecursiveConfirm` → `y`/`n`/`Esc`
  - `mode == memoEdit` → textarea にデリゲート、`Ctrl+S` で保存、`Esc` で破棄
  - `mode == dive` / `branch` / `rename` / `reparent` → input にデリゲート、`Enter` で確定、`Esc` でキャンセル
  - `mode == normal` :
    - `tab` → focus 巡回
    - フォーカス別: tree なら j/k/Enter/d/b/u/e/m/r/x/X、input なら textinput デリゲート、chat/memo はスクロールのみ
    - グローバル: `?` → help、`Ctrl+C` → tea.Quit
- **設計原則**: Update は決定的な値型遷移のみ。HTTP / 保存 / cancel は cmd で抽象化。

### Component 5: View (描画)

- **Purpose**: Model から最終文字列を生成。Lip Gloss でペインを組み立てる。
- **Interfaces** (`view.go`):

  ```go
  func (m Model) View() string
  ```

- **構造**:

  ```
  view = lipgloss.JoinVertical(
      Top,
      titleBar(m),
      lipgloss.JoinHorizontal(
          Top,
          leftColumn(m),    // tree (上) + memo (下)
          rightColumn(m),   // chat (上) + input (下)
      ),
      statusBar(m),
  )
  ```

- **layout 純粋関数**:
  - `computeLayout(width, height)` → `paneSizes{tree, memo, chat, input}` 構造体
  - 左右比率: 左 38%, 右 62% (固定)
  - tree:memo = 7:3, chat:input = 7:3 (固定)
  - 最小サイズ未満は専用メッセージペインを返す (要件 2.2)
- **ヘルプ**: `mode == help` のときは画面中央に lipgloss.Place で重ねる

### Component 6: tea.Cmd 群

- **Purpose**: 副作用 (HTTP / Repo / Time) を Bubble Tea の世界に持ち込む。
- **Interfaces**:

  - `chat_cmd.go`:

    ```go
    func chatCmd(ctx context.Context, p provider.Provider, req provider.ChatRequest, token uint64) tea.Cmd
    ```

    呼び出し時に goroutine で `p.Chat(ctx, req)` を実行し、結果を `chatReplyMsg{Token, Resp}` または `chatErrorMsg{Token, Err}` で返す。token は途中キャンセル後の遅延応答を捨てるための識別子。

  - `summary_cmd.go`:

    ```go
    func summaryCmd(ctx context.Context, p provider.Provider, msgs []provider.Message, target domain.NodeID, token uint64) tea.Cmd
    ```

    `provider.Summarize` をラップ。`summaryDoneMsg{Target, Text, Token}` または `summaryErrorMsg{Target, Err, Token}` を返す。

  - `save_cmd.go`:

    ```go
    func saveCmd(repo persistence.Repository, sessionID string, snapshot *domain.Session, token uint64) tea.Cmd
    ```

    `repo.SaveSession` を呼ぶ。`saveDoneMsg{Token}` / `saveErrorMsg{Token, Err}` を返す。`snapshot` は呼び出し時点で freeze された状態 (Update 中に session の参照渡しでよい — 同 goroutine から同時 mutation はない)。

  - `flashCmd.go` 内: `tea.Tick(3*time.Second, ...) → flashExpireMsg`

### Component 7: tree_view (Session → 表示用変換)

- **Purpose**: Bubble Tea とは独立した純粋関数で、ツリー描画 + AI への提示用
  ビューを構築する。
- **Interfaces** (`tree_view.go`):

  ```go
  // toProviderTree は Session を provider.TreeView に変換 (system prompt 用)
  func toProviderTree(s *domain.Session) provider.TreeView

  // flattenTree は tree ペイン用に深さ優先 + インデント情報付きの flat list を返す
  type flatRow struct {
      ID       domain.NodeID
      Depth    int
      Title    string
      IsCurr   bool
      IsCursor bool
  }
  func flattenTree(s *domain.Session, current, cursor domain.NodeID) []flatRow
  ```

- **テスト**: 純粋関数のみ → table-driven test で網羅

### Component 8: command_parser

- **Purpose**: `/dive 線形回帰` のような入力を構造化コマンドに変換。
- **Interfaces** (`command_parser.go`):

  ```go
  type cmdKind int
  const (
      cmdNone cmdKind = iota   // /で始まらない (=チャット送信)
      cmdDive
      cmdBranch
      cmdUp
      cmdRoot
      cmdGoto
      cmdSummarize
      cmdMemo
      cmdRename
      cmdDelete
      cmdDeleteRecursive
      cmdUnknown
  )

  type parsedCmd struct {
      Kind cmdKind
      Arg  string  // /dive <arg>, /goto <arg>, /rename <arg>
  }

  func parseInput(s string) parsedCmd
  ```

- **判定**:
  - `s` が `/` で始まらない → `cmdNone, Arg = s`
  - `/dive ...` → `cmdDive, Arg = 残り`
  - `/delete --recursive` → `cmdDeleteRecursive`
  - `/delete` → `cmdDelete`
  - 知らない `/foo` → `cmdUnknown`
- **テスト**: 純粋関数 → table-driven

### Component 9: keymap

- **Purpose**: フォーカス × モードに対応するキーと Update のヘルパ。
- **Interfaces** (`keymap.go`): bubbles `key.Binding` を使った構造体定義のみ。
  Update から参照される。
- **設計**: ヘルプ画面でも同じ keymap を読んで一覧表示する (DRY)

### Component 10: help

- **Purpose**: `?` で開くオーバーレイヘルプ。
- **Interfaces** (`help.go`):

  ```go
  func renderHelp(width, height int, km keymap) string
  ```

- **内容**: テキストコマンド一覧 + キーバインド一覧。Lip Gloss で枠付き中央配置。

## Data Models

### Model (UI state)

```go
// model.go
type Model struct {
    provider  provider.Provider
    repo      persistence.Repository
    cfgMgr    *config.Manager
    clock     func() time.Time
    idGen     domain.IDGenerator

    session   *domain.Session
    sessionID string
    modelName string

    width, height int
    focus         focusPane
    mode          inputMode
    treeCursor    domain.NodeID
    chatScroll    int
    input         textinput.Model
    memoArea      textarea.Model

    pending      pendingState
    flash        flashMessage
    saveTokenSeq uint64
}

type pendingState struct {
    chatToken     uint64   // 0 = idle
    summaryTokens map[domain.NodeID]uint64
}

type flashMessage struct {
    Text  string  // "" = no flash
    Level flashLevel
    Until time.Time
}

type flashLevel int
const (
    flashNone flashLevel = iota
    flashWarn
    flashError
)
```

### tea.Msg 全種

```go
// messages.go
type chatReplyMsg struct {
    Token uint64
    Resp  provider.ChatResponse
}
type chatErrorMsg struct {
    Token uint64
    Err   error
}
type summaryDoneMsg struct {
    Token  uint64
    Target domain.NodeID
    Text   string
}
type summaryErrorMsg struct {
    Token  uint64
    Target domain.NodeID
    Err    error
}
type saveDoneMsg struct {
    Token uint64
}
type saveErrorMsg struct {
    Token uint64
    Err   error
}
type flashExpireMsg struct{}
```

## Error Handling

### Error Scenarios

1. **プロバイダー未設定 / API キー未設定 (TUI 起動前)**
   - **Handling**: `Runner.Run` の冒頭で `cfgMgr.GetProvider()` が空、または
     `resolver.Get(name)` がエラーを返した場合、TUI を起動せず `error` を返す。
   - **User Impact**: `cli` 層が `printErr` で stderr に表示し終了コード 2。
     TUI は開かない。

2. **セッションロード失敗 (`open <id>`)**
   - **Handling**: `repo.LoadSession(id)` のエラー (`*persistence.NotFoundError`)
     を Run の冒頭で捕捉して return。
   - **User Impact**: cli 側で「セッションが見つかりません: `<id>`」表示。

3. **AI 通信エラー (TUI 起動後)**
   - **Handling**: `chat_cmd` が `chatErrorMsg` を返し、`onChatError` が
     `flash` に `✗ <分類済み日本語>` を 5 秒表示。送信中の user message は
     rollback (Append したものを取り消すために、append 前の状態を pending に
     保持する設計とする)。
   - **User Impact**: 入力欄が再有効化、もう一度入力できる。

4. **要約失敗 (バックグラウンド)**
   - **Handling**: `summaryErrorMsg` を `onSummaryError` が flash `⚠ 要約失敗` を
     3 秒。要約自体は次のノード移動でリトライしない (本 spec では single-shot)。
   - **User Impact**: 操作はブロックされない。

5. **保存失敗**
   - **Handling**: `saveErrorMsg` を flash `⚠ 自動保存失敗: <err>` 5 秒表示。
     失敗したターン以降の操作で次回 save が実行されると再試行されたことになる
     (同ファイル全書き出し方式のため)。
   - **User Impact**: 致命的でないため UI は継続。

6. **想定外 panic**
   - **Handling**: `Runner.Run` 内で `defer recover()` を行い、
     `*tea.Program.Kill()` 呼び出し + error wrap。`bubbletea` 自体の panic も
     `tea.Program.Run()` の戻り値で受ける。
   - **User Impact**: TUI が終了し、stderr に短いエラーメッセージ + 終了コード 1。
     クラッシュログは書かない。

7. **ターミナルが小さすぎる (要件 2.2)**
   - **Handling**: `computeLayout` が `errTooSmall` を返したら View は固定文字列
     `「ウィンドウが小さすぎます (最低 80x24)」` を中央表示。Update は通常通り
     リサイズメッセージを受けて再計算。
   - **User Impact**: ウィンドウを広げると自動復帰。

8. **ctx キャンセル (Ctrl+C / 親 cli 経由)**
   - **Handling**: `tea.WithContext(ctx)` を Program に渡し、Bubble Tea が
     自動で `tea.Quit` を発行。進行中 cmd は ctx を捕捉済みのため次の HTTP
     ラウンドトリップで中断される (provider.HTTPDoer は ctx を尊重する設計)。
   - **User Impact**: 1 秒以内に TUI が閉じ、stdout/stderr が通常状態に戻る。

## Testing Strategy

### Unit Testing

- **Pure 関数 (純粋テスト)**:
  - `parseInput` (`command_parser_test.go`): 全 12 種のコマンド形式 + 異常系
  - `flattenTree` / `toProviderTree` (`tree_view_test.go`): 浅い/深い/単一/複数子
  - `computeLayout` (`layout_test.go`): 小・中・大ターミナル + 最小未満
  - `renderHelp` (`help_test.go`): 文字列の長さと固定文言の存在 (snapshot 風)

- **Model.Update (state 遷移)**:
  - `update_test.go`:
    - tab で focus 巡回
    - `j`/`k` で treeCursor 移動
    - `/dive 線形回帰` Enter で `Session.Dive` が呼ばれた効果を session 経由で検証
    - `/delete` Enter で mode = deleteConfirm に遷移、`y` で削除実行、`n` で
      キャンセル
    - `chatReplyMsg` で session に assistant message 追加
    - `chatErrorMsg` で flash にエラー設定 + pending クリア

- **tea.Cmd ラッパー**:
  - 各 cmd は内部関数を pure 関数化して呼び、Cmd の戻り値メッセージを assert
  - `chatCmd_test.go`: stub provider が ChatResponse を返す → chatReplyMsg
  - `summary_cmd_test.go`: stub provider → summaryDoneMsg
  - `save_cmd_test.go`: memfs Repository → saveDoneMsg

### Integration Testing

- `runner_test.go`:
  - `tui.NewRunner` の必須オプション欠落で error
  - `Runner.Run(ctx, cli.RunOpts{IsNew: true})` を `tea.WithInput` (bytes.Buffer)
    にキー列を流し、`tea.WithOutput` (bytes.Buffer) で View 出力を検証
  - 1 ターン目で stub provider が `[TITLE: 機械学習]` 付き応答 → セッション
    タイトルが「機械学習」に更新されたことを `repo.LoadSession(id)` で確認

### End-to-End Testing

- `e2e_test.go` (`internal/tui` パッケージ内):
  - 実 OS リソース (ファイル / キーチェーン / HTTP) はゼロ
  - `httptest.NewServer` を Claude エンドポイントに見立て、registry を介して
    Runner.Run で本物の HTTP 通信を 1 ターン回す
  - キャンセル経路の検証 (`ctx.Cancel` → 1 秒以内に Run が return)

### カバレッジ目標

- 純粋関数 (parser / tree_view / layout / command_parser / help): 95%+
- Update: 80%+
- Cmd / Runner: 70%+
- 全体: 70% 以上

### テストヘルパ

- `testProvider` (provider-abstraction の test 流用): 任意の応答 / エラーを
  返せる stub
- `testFlash` でフラッシュメッセージの内容を assert
- bubbles の textinput / textarea を初期化する helper (`makeTestModel`)
