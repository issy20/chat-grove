# Tasks Document — tui

> **TDD 実施方針 (t_wada 流)**
> 各タスクは Red → Green → Refactor で進行。Test cases 欄に列挙したシナリオを 1 件ずつ消化する。
>
> **共通の前提**:
> - 実 OS リソース (実 TTY / ファイルシステム / キーチェーン / HTTP) は使わず、`memfs` + `memkc` + `httptest` + `bytes.Buffer` (`tea.WithInput` / `tea.WithOutput`) で完結
> - 純粋関数 (parseInput / flattenTree / computeLayout / renderHelp 等) は table-driven テスト
> - `Model.Update` は値型遷移なので old/new Model を直接比較する unit test
> - tea.Cmd 群は内部関数を pure 化して呼び、戻り値メッセージを assert
> - Bubble Tea / Lip Gloss / Bubbles のバージョンは `go.mod` で明示固定
> - 各タスク完了時に `go test -race -cover ./internal/tui/...` でカバレッジ確認 (パッケージ目標 70%、純粋関数のファイルは 95%+)

---

## Phase 1: 基盤 (依存追加 + パッケージスケルトン + Options + Runner 雛形)

- [x] 1. Bubble Tea / Lip Gloss / Bubbles 依存追加 + パッケージ skeleton
  - File: `internal/tui/doc.go`, `go.mod`, `go.sum`
  - `go get github.com/charmbracelet/bubbletea`
  - `go get github.com/charmbracelet/lipgloss`
  - `go get github.com/charmbracelet/bubbles`
  - `internal/tui/doc.go` にパッケージ概要 (本 spec の役割 / 公開 API / 依存方向 / テスト方法) を godoc 形式で記述
  - Purpose: 後続タスクの土台
  - _Leverage: charmbracelet/bubbletea, charmbracelet/lipgloss, charmbracelet/bubbles_
  - _Requirements: 1.1, 10.1_
  - _Test cases:_
    - `go build ./...` が通る
    - `go vet ./internal/tui/...` がクリーン
    - `go doc github.com/issy20/veer/internal/tui` で doc.go の概要が表示される
  - _Prompt: Implement the task for spec tui, first run spec-workflow-guide to get the workflow guide then implement the task: Role: Go パッケージ基盤を整える開発者 | Task: Bubble Tea / Lip Gloss / Bubbles 依存追加と doc.go 作成。doc.go は他 spec (cli/config/persistence/provider) と同じ書式 (パッケージ概要 + 主要型 + 利用パターン + テスト方法 + エラー処理セクション) で書く | Restrictions: コードはまだ書かない。go.mod の indirect deps は go mod tidy に任せる | _Leverage: charmbracelet/bubbletea_ | _Requirements: 1.1, 10.1_ | Success: ビルド + vet クリーン、doc.go が godoc で読める。完了後 log-implementation 記録、tasks.md `[x]` 更新_

- [x] 2. Options + 必須依存検証
  - File: `internal/tui/options.go`, `internal/tui/options_test.go`
  - `Option func(*runnerConfig)` 型定義
  - `runnerConfig` 構造体 (resolver / repo / cfgMgr / clock / idGen / input / output)
  - Functional Options: `WithResolver / WithRepository / WithConfigManager / WithClock / WithIDGenerator / WithInput / WithOutput`
  - `defaultRunnerConfig()` で `clock=time.Now().UTC` / `idGen=domain.NewSequentialIDGenerator` / `input=os.Stdin` / `output=os.Stdout` を設定
  - Purpose: 注入可能な依存セットを定義
  - _Leverage: domain.NewSequentialIDGenerator (既存), config.Manager, persistence.Repository, registry.Resolver_
  - _Requirements: 10.1, 10.2_
  - _Test cases (table-driven):_
    - `WithResolver(r)(&cfg)` → cfg.resolver が r
    - 各 With* オプションが対応フィールドを更新する (7 関数)
    - `defaultRunnerConfig()` の clock を呼ぶと UTC が返る
    - `defaultRunnerConfig()` の idGen を 2 回呼ぶと連番 (1, 2, ...)
  - _Prompt: Implement the task for spec tui, first run spec-workflow-guide to get the workflow guide then implement the task: Role: Functional Options を実装する Go 開発者 | Task: 7 つの Option と defaultRunnerConfig を Test cases に従って TDD で実装 | Restrictions: NewRunner / Runner はまだ作らない (次タスク)。各オプションは pure な代入のみ | _Leverage: domain, config, persistence, registry_ | _Requirements: 10.1, 10.2_ | Success: 全テスト PASS、カバレッジ 100%。完了後 log-implementation 記録、tasks.md 更新_

- [x] 3. Runner skeleton + NewRunner 必須依存検証 + cli.TUIRunner 実装確認
  - File: `internal/tui/runner.go`, `internal/tui/runner_test.go`
  - `Runner struct{ cfg runnerConfig }` を定義
  - `NewRunner(opts ...Option) (*Runner, error)` を実装: defaults → opts 適用 → 必須 (resolver/repo/cfgMgr) チェック
  - `Run(ctx context.Context, runOpts cli.RunOpts) error` のスタブを実装 (まだ Bubble Tea は起動せず `errors.New("not implemented")` 等で OK)
  - `var _ cli.TUIRunner = (*Runner)(nil)` のコンパイル時 interface 充足チェック
  - Purpose: 公開 API の骨組み確立
  - _Leverage: cli.TUIRunner, cli.RunOpts_
  - _Requirements: 1.1, 10.1, 10.2_
  - _Test cases:_
    - `NewRunner()` (オプションなし) → error (resolver / repo / cfgMgr 全て nil)
    - `NewRunner(WithResolver(r))` → error (repo / cfgMgr 不足)
    - `NewRunner(WithResolver(r), WithRepository(repo), WithConfigManager(mgr))` → success
    - 戻り値 `*Runner` が `cli.TUIRunner` を満たす (compile time)
    - `Runner.Run(...)` がスタブのエラーを返す
  - _Prompt: Implement the task for spec tui, first run spec-workflow-guide to get the workflow guide then implement the task: Role: 公開 API の骨組みを設計する Go 開発者 | Task: Runner / NewRunner / Run スタブを Test cases に従って TDD で実装。cli.TUIRunner interface を確実に満たす | Restrictions: Run の中身は次フェーズ以降で実装。スタブはエラーを返すだけで OK | _Leverage: cli.TUIRunner_ | _Requirements: 1.1, 10.1, 10.2_ | Success: 全テスト PASS、interface 充足を compile で保証。完了後 log-implementation 記録、tasks.md 更新_

## Phase 2: 純粋関数の積み上げ (parser / tree_view / layout / styles / keymap / messages)

- [x] 4. command_parser (`/dive`, `/branch`, `/up`, `/root`, `/goto`, `/summarize`, `/memo`, `/rename`, `/delete`, `/delete --recursive`)
  - File: `internal/tui/command_parser.go`, `internal/tui/command_parser_test.go`
  - `cmdKind` enum (12 種) + `parsedCmd{Kind, Arg}`
  - `parseInput(s string) parsedCmd`: trim → `/` で始まらなければ `cmdNone` (Arg=trim 後の入力)
  - `/dive 線形回帰` → `cmdDive, Arg="線形回帰"` (前後の空白は trim)
  - `/delete --recursive` → `cmdDeleteRecursive` (Arg="")
  - `/delete` → `cmdDelete`
  - 引数必須コマンド (dive/branch/goto/rename) で Arg が空 → `cmdUnknown` ではなく該当 Kind + Arg=""。判定は呼び出し側に委ねる
  - 知らない `/foo` → `cmdUnknown`
  - Purpose: 入力欄の文字列をコマンド構造に変換
  - _Leverage: strings_
  - _Requirements: 4.1, 4.2, 4.3, 4.4, 4.5, 4.6, 4.7, 4.8, 4.9, 4.10, 4.12_
  - _Test cases (table-driven, 20 件以上):_
    - `parseInput("こんにちは")` → `{cmdNone, "こんにちは"}`
    - `parseInput("  ")` → `{cmdNone, ""}` (空入力)
    - `parseInput("/dive 線形回帰")` → `{cmdDive, "線形回帰"}`
    - `parseInput("/dive   foo  bar  ")` → `{cmdDive, "foo  bar"}` (中央の空白は保持)
    - `parseInput("/branch")` → `{cmdBranch, ""}` (引数なし、呼び側でエラー化)
    - `parseInput("/up")` → `{cmdUp, ""}`
    - `parseInput("/root")` → `{cmdRoot, ""}`
    - `parseInput("/goto 機械学習")` → `{cmdGoto, "機械学習"}`
    - `parseInput("/summarize")` → `{cmdSummarize, ""}`
    - `parseInput("/memo")` → `{cmdMemo, ""}`
    - `parseInput("/rename 新タイトル")` → `{cmdRename, "新タイトル"}`
    - `parseInput("/delete")` → `{cmdDelete, ""}`
    - `parseInput("/delete --recursive")` → `{cmdDeleteRecursive, ""}`
    - `parseInput("/delete   --recursive  ")` → `{cmdDeleteRecursive, ""}`
    - `parseInput("/foo")` → `{cmdUnknown, "foo"}`
    - `parseInput("/")` → `{cmdUnknown, ""}` (スラッシュのみ)
  - _Prompt: Implement the task for spec tui, first run spec-workflow-guide to get the workflow guide then implement the task: Role: テキストコマンドパーサを書く Go 開発者 | Task: parseInput を Test cases (20+ 件) に従って TDD で実装。pure 関数 + table-driven | Restrictions: 副作用なし。引数のバリデーション (空・タイプ違い) は Update 層に委譲 | _Leverage: strings_ | _Requirements: 4.1-4.12_ | Success: 全テスト PASS、カバレッジ 100%。完了後 log-implementation 記録、tasks.md 更新_

- [x] 5. tree_view (Session → flat list / provider.TreeView 変換)
  - File: `internal/tui/tree_view.go`, `internal/tui/tree_view_test.go`
  - `flatRow{ID, Depth, Title, IsCurrent, IsCursor}` 構造体
  - `flattenTree(s *domain.Session, current, cursor domain.NodeID) []flatRow`: 深さ優先、ルートを Depth=0 で先頭、子は ChildrenIDs の順
  - `toProviderTree(s *domain.Session) provider.TreeView`: 同じ走査で `provider.TreeNode` ツリーを構築 (ID は int 変換)
  - Purpose: ツリー描画と AI への提示用ビューを純粋関数化
  - _Leverage: domain.Session.Walk または domain.Session.Children, provider.TreeView_
  - _Requirements: 2.1, 5.1, 5.2, (system prompt 構築は 3.1 経由)_
  - _Test cases:_
    - 1 ノードのみ (ルート) → flat 1 行、Depth=0、IsCurrent / IsCursor は引数による
    - ルート + 子 2 個 → 3 行、Depth は [0,1,1]
    - ルート + 子 + 孫 (深さ 3) → 3 行、Depth は [0,1,2]
    - 兄弟順序が ChildrenIDs の挿入順
    - cursor が中間ノード → IsCursor が該当行のみ true
    - current=cursor=同じノード → IsCurrent + IsCursor 両方 true
    - `toProviderTree` で provider.TreeView の構造が flatten と等価 (同じ ID 集合)
    - Summary 付きノードは TreeNode.Summary に転写される
  - _Prompt: Implement the task for spec tui, first run spec-workflow-guide to get the workflow guide then implement the task: Role: 純粋関数で tree 表示を構築する Go 開発者 | Task: flattenTree + toProviderTree を Test cases に従って TDD で実装 | Restrictions: 副作用なし。Session への書き込みは行わない (read-only) | _Leverage: domain.Session, provider.TreeView_ | _Requirements: 2.1, 5.1, 5.2_ | Success: 全テスト PASS、カバレッジ 100%。完了後 log-implementation 記録、tasks.md 更新_

- [x] 6. layout (ペイン幅/高さ計算 + 最小サイズ判定)
  - File: `internal/tui/layout.go`, `internal/tui/layout_test.go`
  - `paneSizes{Tree, Memo, Chat, Input rect}` (rect = {X, Y, Width, Height})
  - `computeLayout(width, height int) (paneSizes, error)`:
    - 80x24 未満は `errTooSmall` を返す
    - タイトルバー 1 行、ステータスバー 1 行、残りを左右に分割
    - 左右比率: 38% / 62% (整数切り捨て、最低各 30 cols / 40 cols)
    - 左: 上下 7:3 (tree / memo)
    - 右: 上下 7:3 (chat / input)
  - Purpose: 描画レイアウトを純粋関数で計算
  - _Leverage: なし (内部のみ)_
  - _Requirements: 2.1, 2.2_
  - _Test cases (table-driven):_
    - 80x24: errTooSmall でない、各ペインの幅・高さの合計 ≤ 端末
    - 79x24 / 80x23: errTooSmall
    - 120x40 (典型サイズ): 左 width ≈ 45, 右 width ≈ 75, tree height ≈ 26, input height ≈ 12
    - 200x60: 各値が比率通りに拡大
    - tree.X=0, memo.X=0 (左カラム)、chat.X=tree.Width, input.X=tree.Width
  - _Prompt: Implement the task for spec tui, first run spec-workflow-guide to get the workflow guide then implement the task: Role: レイアウト計算を pure 関数で実装する Go 開発者 | Task: computeLayout を Test cases に従って TDD で実装 | Restrictions: Lip Gloss は呼ばない (このフェーズはサイズ計算のみ)。errTooSmall はパッケージ内 sentinel | _Leverage: none_ | _Requirements: 2.1, 2.2_ | Success: 全テスト PASS、カバレッジ 100%。完了後 log-implementation 記録、tasks.md 更新_

- [x] 7. styles (Lip Gloss スタイル定義) + keymap
  - File: `internal/tui/styles.go`, `internal/tui/keymap.go`, `internal/tui/keymap_test.go`
  - `styles.go`: ボーダー (focused / blurred) / タイトルバー / ステータスバー / flash (warn / error) / カーソル行 ハイライトを Lip Gloss で定義 (パッケージレベル var)
  - `keymap.go`:
    - `keymap` 構造体に `bubbles/key.Binding` を 20 個程度 (tab / quit / help / treeJ / treeK / treeEnter / treeD / treeB / treeU / treeE / treeM / treeR / treeX / treeXRecursive / inputSubmit / inputCancel / memoSave / memoCancel / confirmYes / confirmNo)
    - `defaultKeymap() keymap` でデフォルトバインドを返す
  - Purpose: 描画と入力のレジストリ
  - _Leverage: lipgloss, bubbles/key_
  - _Requirements: 2.3, 5.1-5.11, 9.1, 9.2_
  - _Test cases (keymap):_
    - `defaultKeymap().TreeJ.Keys()` に "j" が含まれる
    - `defaultKeymap().Quit.Keys()` に "ctrl+c" が含まれる
    - `defaultKeymap().Help.Keys()` に "?" が含まれる
    - 全 binding が non-empty (`reflect` で構造体走査)
  - _Prompt: Implement the task for spec tui, first run spec-workflow-guide to get the workflow guide then implement the task: Role: TUI スタイル / キーバインドレジストリを書く Go 開発者 | Task: styles.go と keymap.go を Test cases に従って TDD で実装。styles は実行時テストせず (見た目は view layer で snapshot)、keymap のみテスト | Restrictions: ヘルプ表示用に Help() メソッドが必要 (bubbles/key 規約) | _Leverage: lipgloss, bubbles/key_ | _Requirements: 2.3, 5.1-5.11, 9.1, 9.2_ | Success: keymap テスト PASS、styles はビルドのみ確認。完了後 log-implementation 記録、tasks.md 更新_

- [x] 8. messages (tea.Msg 全種定義)
  - File: `internal/tui/messages.go`, `internal/tui/messages_test.go`
  - `chatReplyMsg{Token, Resp}` / `chatErrorMsg{Token, Err}` / `summaryDoneMsg{Token, Target, Text}` / `summaryErrorMsg{Token, Target, Err}` / `saveDoneMsg{Token}` / `saveErrorMsg{Token, Err}` / `flashExpireMsg{}` を定義
  - すべて value type (ポインタなし)
  - Purpose: Update が分岐する型一覧
  - _Leverage: provider.ChatResponse, domain.NodeID_
  - _Requirements: 3.4, 3.7, 6.5, 7.4_
  - _Test cases:_
    - 各メッセージ型のゼロ値が宣言通り (`reflect`)
    - `chatReplyMsg.Token` が uint64
    - `summaryDoneMsg.Target` が `domain.NodeID`
  - _Prompt: Implement the task for spec tui, first run spec-workflow-guide to get the workflow guide then implement the task: Role: 型定義を整理する Go 開発者 | Task: tea.Msg 7 種類を Test cases に従って TDD で定義 | Restrictions: 各 Msg はメソッドを持たない (純粋データ)。tea.Msg interface は空なので impl チェック不要 | _Leverage: provider, domain_ | _Requirements: 3.4, 3.7, 6.5, 7.4_ | Success: ビルド + reflect 検証 PASS。完了後 log-implementation 記録、tasks.md 更新_

## Phase 3: Model + Update

- [x] 9. Model 構造体 + 初期化 (Init / 入力モード state machine)
  - File: `internal/tui/model.go`, `internal/tui/input_modes.go`, `internal/tui/model_test.go`
  - `focusPane` enum (tree / chat / input / memo)
  - `inputMode` enum (normal / dive / branch / rename / reparent / memoEdit / deleteConfirm / deleteRecursiveConfirm / help)
  - `pendingState{ChatToken uint64, SummaryTokens map[domain.NodeID]uint64}`
  - `flashMessage{Text, Level, Until}`
  - `Model` 構造体 (設計書通り): provider / repo / cfgMgr / clock / idGen / session / sessionID / modelName / width / height / focus / mode / treeCursor / chatScroll / input / memoArea / pending / flash / saveTokenSeq
  - `newModel(provider, repo, cfgMgr, clock, idGen, session, sessionID, modelName) Model`
  - `(Model) Init() tea.Cmd`: 初期 SaveSession (新規セッションの場合) を返す
  - Purpose: 単一状態源
  - _Leverage: bubbles/textinput, bubbles/textarea, domain.Session_
  - _Requirements: 2.1, 2.3, 7.1_
  - _Test cases:_
    - `newModel(...)` で focus=focusInput, mode=normal, treeCursor=session.Root().ID
    - `Init()` が non-nil cmd を返す (新規時)
    - `pendingState.SummaryTokens` が non-nil map
    - `Model.View()` が空文字でない (スタブで OK、本実装は Phase 5)
  - _Prompt: Implement the task for spec tui, first run spec-workflow-guide to get the workflow guide then implement the task: Role: 単一状態モデルを設計する Go 開発者 | Task: Model 構造体 + 初期化 + Init() を Test cases に従って TDD で実装。View() は仮実装 (`return "stub"`) で OK | Restrictions: Update はまだ実装しない | _Leverage: bubbles, domain_ | _Requirements: 2.1, 2.3, 7.1_ | Success: 全テスト PASS、カバレッジ 90% 以上。完了後 log-implementation 記録、tasks.md 更新_

- [x] 10. Update — リサイズ / フォーカス巡回 / グローバルキー (Ctrl+C / ?)
  - File: `internal/tui/update.go`, `internal/tui/update_test.go`
  - `(Model) Update(msg tea.Msg) (tea.Model, tea.Cmd)`
  - `tea.WindowSizeMsg` → width / height 更新
  - `tea.KeyMsg` で `ctrl+c` → tea.Quit
  - `?` キー (mode==normal) → mode=help、`?`/`q`/`Esc` (mode==help) → mode=normal
  - `tab` (mode==normal) → focus 巡回 (tree → chat → input → memo → tree)
  - 認識しないメッセージは Model 不変で nil cmd
  - Purpose: 基本的な状態遷移
  - _Leverage: tea.WindowSizeMsg, tea.KeyMsg, tea.Quit_
  - _Requirements: 2.2, 2.3, 9.1, 9.2_
  - _Test cases:_
    - `WindowSizeMsg{Width:120, Height:40}` → `m.width=120, m.height=40`
    - `KeyMsg(Ctrl+C)` → cmd は `tea.Quit`
    - `KeyMsg("?")` (normal) → `m.mode==help`
    - `KeyMsg("?")` (help) → `m.mode==normal`
    - `KeyMsg("Esc")` (help) → `m.mode==normal`
    - `KeyMsg(Tab)` を 4 回連続で focusTree → ... → focusTree に戻る
    - tab は help モードでは focus を変えない
    - `ctrl+c` は help モードでも `tea.Quit`
  - _Prompt: Implement the task for spec tui, first run spec-workflow-guide to get the workflow guide then implement the task: Role: 状態遷移を TDD で書く Go 開発者 | Task: Update の基本ルート (Resize / Quit / Help / Tab) を Test cases に従って実装 | Restrictions: テキストコマンド処理 / tree キー / 入力モード遷移 は次タスクで | _Leverage: tea.WindowSizeMsg_ | _Requirements: 2.2, 2.3, 9.1, 9.2_ | Success: 全テスト PASS、カバレッジ 90% 以上。完了後 log-implementation 記録、tasks.md 更新_

- [x] 11. Update — input フォーカスでのテキストコマンド (`/dive`, `/branch`, `/up`, `/root`, `/goto`, `/summarize`, `/rename`)
  - File: `internal/tui/update.go` (追記), `internal/tui/update_input_test.go`
  - input フォーカス + mode=normal + Enter:
    - `parseInput(input.Value())` で分岐
    - `cmdNone, Arg!=""` → 通常チャット (chat_cmd は次タスクの token のみ確保し、cmd を返す。本タスクではスタブ cmd で代用)
    - `cmdDive, Arg!=""` → `Session.Dive(arg)`、treeCursor 更新
    - `cmdBranch, Arg!=""` → `Session.Branch(arg)`、エラー時 flash
    - `cmdUp` → `Session.Up()`、エラー時 flash
    - `cmdRoot` → `Session.GoToRoot()` (冪等)
    - `cmdGoto, Arg!=""` → ID パース失敗 → `Session.GoToTitle`、`*domain.NotFoundError` を flash 「候補: ...」
    - `cmdSummarize` → 次タスクで完成 (本タスクは spy で呼出確認)
    - `cmdRename, Arg!=""` → `currentNode.Rename(arg)`、エラー時 flash
    - `cmdUnknown` → flash `✗ unknown command: /<...>`
    - すべての操作後に input.SetValue("")
  - 引数空のコマンド (`/dive` のみ等) → flash `✗ <kind> requires an argument`
  - Purpose: テキストコマンドルート
  - _Leverage: parseInput (task 4), domain.Session, flash_
  - _Requirements: 4.1, 4.2, 4.3, 4.4, 4.5, 4.8, 4.12_
  - _Test cases:_
    - input="/dive 線形回帰" + Enter → m.session.CurrentNode().Title()=="線形回帰"
    - input="/branch foo" (ルートで実行) → flash.Level=flashError + flash.Text に「ルート」が含まれる
    - input="/up" (ルートで) → flash に「すでにルート」相当
    - input="/root" → m.session.CurrentNode()==Root
    - input="/goto 存在しない" → flash に「候補:」を含む
    - input="/rename 新" → CurrentNode.Title()=="新"
    - input="/dive" (引数なし) → flash に「argument」相当
    - input="/foo" → flash に "/foo" が含まれる
    - 各操作後に input.Value()=="" であること
  - _Prompt: Implement the task for spec tui, first run spec-workflow-guide to get the workflow guide then implement the task: Role: コマンドルーティングを TDD で書く Go 開発者 | Task: テキストコマンド処理 (/summarize 以外) を Test cases に従って実装。chat 送信は次タスク、summarize / memo / delete は別タスク | Restrictions: tea.Cmd を返す処理は本タスクでは省略可 (Model 状態のみ assert) | _Leverage: parseInput, domain.Session_ | _Requirements: 4.1-4.5, 4.8, 4.12_ | Success: 全テスト PASS、カバレッジ 85% 以上。完了後 log-implementation 記録、tasks.md 更新_

- [x] 12. Update — `/delete` / `/delete --recursive` 確認ダイアログ (mode 遷移 + y/N)
  - File: `internal/tui/update.go` (追記), `internal/tui/update_delete_test.go`
  - input + mode=normal + Enter + parsedCmd=cmdDelete:
    - 現在ノードがルート → flash `✗ ルートノードは削除できません`
    - 非ルート → mode=deleteConfirm に遷移、削除対象 ID を pending に保持
  - mode=deleteConfirm:
    - `y` → `Session.DeletePromote(targetID)` (要 [persistence] と整合する method 名) → mode=normal、treeCursor を親へ移動
    - `n` / `Esc` / その他 → mode=normal、何もしない
  - cmdDeleteRecursive も同様だが mode=deleteRecursiveConfirm + `Session.DeleteRecursive(targetID)`
  - Purpose: 不可逆操作の安全装置
  - _Leverage: domain.Session, flash_
  - _Requirements: 4.9, 4.10, 4.11, 5.11_
  - _Test cases:_
    - ルートで /delete → flash 「ルート」、mode は normal のまま
    - 子ノードで /delete + Enter → mode==deleteConfirm
    - mode=deleteConfirm + "y" → 削除実行、mode=normal、treeCursor=元の親
    - mode=deleteConfirm + "n" → mode=normal、削除されない
    - mode=deleteConfirm + Esc → mode=normal、削除されない
    - /delete --recursive + Enter → mode==deleteRecursiveConfirm
    - DeleteRecursive 実行で子も消える (Session 経由で確認)
  - _Prompt: Implement the task for spec tui, first run spec-workflow-guide to get the workflow guide then implement the task: Role: 確認ダイアログ state machine を TDD で書く Go 開発者 | Task: /delete / /delete --recursive のフローを Test cases に従って実装 | Restrictions: ダイアログ表示自体は View で行う (本タスクは状態遷移のみ確認) | _Leverage: domain.Session DeletePromote/DeleteRecursive_ | _Requirements: 4.9-4.11, 5.11_ | Success: 全テスト PASS、カバレッジ 90% 以上。完了後 log-implementation 記録、tasks.md 更新_

- [x] 13. Update — `/memo` / `/rename` 入力モード + tree フォーカスのキーバインド (j/k/Enter/d/b/u/e/m/r/x/X)
  - File: `internal/tui/update.go` (追記), `internal/tui/update_tree_test.go`, `internal/tui/update_memo_test.go`
  - tree フォーカス + mode=normal:
    - `j`/`k` → flattenTree の順序で treeCursor 移動 (端で停止)
    - `Enter` → `Session.GoToID(treeCursor)`、focus=focusInput
    - `d` → mode=dive (input にプロンプト「dive: ...」表示は View)
    - `b` → mode=branch
    - `u` → `Session.Up()`、エラー時 flash
    - `e` → mode=rename (input.SetValue(currentTitle))
    - `m` → mode=memoEdit (memoArea にフォーカス)
    - `r` → mode=reparent (本 spec では入力受付のみ。実行は task 14)
    - `x` → /delete と同じ (deleteConfirm へ)
    - `X` → /delete --recursive と同じ
  - mode=dive/branch/rename + Enter → 該当 Session メソッドを呼んで mode=normal
  - mode=memoEdit:
    - `Ctrl+S` → `currentNode.SetMemo(memoArea.Value())`、mode=normal
    - `Esc` → 破棄、mode=normal
    - その他 → memoArea にデリゲート
  - Purpose: tree ペインのワンキー操作完成
  - _Leverage: flattenTree, domain.Session, bubbles textarea_
  - _Requirements: 4.6, 4.7, 4.8, 5.1-5.10, 5.11_
  - _Test cases:_
    - tree フォーカス + j → treeCursor が次の flatRow に進む
    - tree フォーカス + j を端で押す → treeCursor が変わらない
    - tree フォーカス + Enter → m.session.CurrentNode().ID()==treeCursor、focus==focusInput
    - tree + d + 文字列 + Enter → Session.Dive 呼ばれた効果あり
    - tree + e + 編集 + Enter → CurrentNode.Title が変わる
    - tree + m → mode==memoEdit
    - mode=memoEdit + Ctrl+S → CurrentNode.Memo()==memoArea.Value()
    - mode=memoEdit + Esc → memo 不変、mode=normal
    - tree + x (子ノード上) → mode==deleteConfirm
    - tree + X (子ノード上) → mode==deleteRecursiveConfirm
    - tree + x (ルート上) → flash 「ルート」、mode=normal
  - _Prompt: Implement the task for spec tui, first run spec-workflow-guide to get the workflow guide then implement the task: Role: ワンキー操作と編集モードを TDD で書く Go 開発者 | Task: tree フォーカス時のキーバインド + memo / rename / dive / branch 入力モードを Test cases に従って実装 | Restrictions: reparent は task 14 で。AI / save 連動は次フェーズ | _Leverage: flattenTree, domain.Session, bubbles_ | _Requirements: 4.6-4.8, 5.1-5.11_ | Success: 全テスト PASS、カバレッジ 85% 以上。完了後 log-implementation 記録、tasks.md 更新_

- [x] 14. Update — `/reparent` (mode=reparent) + 既存メソッド組合せの最終調整
  - File: `internal/tui/update.go` (追記), `internal/tui/update_reparent_test.go`
  - mode=reparent:
    - input.Value() を ID パース → 失敗時 title で `Session.FindByTitle` → 1 件なら `Session.Reparent(currentID, newParentID)`
    - 0 件 → flash「候補: ...」
    - 複数 → flash「曖昧: 候補 ID ...」
    - サイクル / 自分自身 → Session のエラーを flash
  - 入力 → mode=normal に戻す
  - Purpose: ノード親変更操作
  - _Leverage: domain.Session.Reparent, FindByTitle_
  - _Requirements: 5.8 (および将来の `/reparent` テキストコマンドと一貫)_
  - _Test cases:_
    - tree + r + 既存ノード ID + Enter → 親が変わる
    - tree + r + 存在しないタイトル + Enter → flash「候補:」
    - tree + r + サイクル発生する ID + Enter → flash にエラー
    - tree + r + Esc → mode=normal、親不変
  - _Prompt: Implement the task for spec tui, first run spec-workflow-guide to get the workflow guide then implement the task: Role: 親変更操作を TDD で書く Go 開発者 | Task: mode=reparent の入力ハンドリングを Test cases に従って実装 | Restrictions: Session.Reparent のエラー (循環など) を flash 化するメッセージは existing error を wrap して表示 | _Leverage: domain.Session.Reparent_ | _Requirements: 5.8_ | Success: 全テスト PASS、カバレッジ 85% 以上。完了後 log-implementation 記録、tasks.md 更新_

## Phase 4: tea.Cmd 群 (chat / summary / save) と Update 統合

- [x] 15. chat_cmd (Provider.Chat 非同期 + Token + キャンセル経路)
  - File: `internal/tui/chat_cmd.go`, `internal/tui/chat_cmd_test.go`
  - `chatCmd(ctx, p provider.Provider, req provider.ChatRequest, token uint64) tea.Cmd`
  - 内部: 関数を返す → Bubble Tea が実行時に呼び、`p.Chat(ctx, req)` の結果を `chatReplyMsg{Token, Resp}` か `chatErrorMsg{Token, Err}` に変換
  - 1 ターン目 (req.GenerateTitle=true) のとき response の SessionTitle が含まれる前提
  - Purpose: AI 通信を tea.Cmd に閉じ込める
  - _Leverage: provider.Provider, provider.ChatRequest, provider.ChatResponse_
  - _Requirements: 3.1, 3.2, 3.3, 3.4, 3.7, 8.4_
  - _Test cases:_
    - stub provider が `{Reply:"hello", SessionTitle:""}` → chatCmd の戻り cmd を実行 → `chatReplyMsg{Token, Resp.Reply=="hello"}`
    - stub provider がエラー → `chatErrorMsg{Token, Err}`
    - Token がそのまま msg に伝搬する
    - ctx を pre-cancel した状態で実行 → `chatErrorMsg` (provider が ctx.Err を返す前提)
  - _Prompt: Implement the task for spec tui, first run spec-workflow-guide to get the workflow guide then implement the task: Role: 副作用を tea.Cmd でラップする Go 開発者 | Task: chatCmd を Test cases に従って TDD で実装 | Restrictions: goroutine spawn は不要 (Bubble Tea が cmd 関数を別 goroutine で実行する規約)。実行はテストでは cmd() を直接呼ぶ | _Leverage: provider_ | _Requirements: 3.1-3.7, 8.4_ | Success: 全テスト PASS、カバレッジ 100%。完了後 log-implementation 記録、tasks.md 更新_

- [x] 16. summary_cmd (provider.Summarize 非同期) + save_cmd (Repository.SaveSession 非同期)
  - File: `internal/tui/summary_cmd.go`, `internal/tui/save_cmd.go`, `internal/tui/summary_cmd_test.go`, `internal/tui/save_cmd_test.go`
  - `summaryCmd(ctx, p, msgs []provider.Message, target domain.NodeID, token uint64) tea.Cmd`: provider.Summarize → summaryDoneMsg / summaryErrorMsg
  - `saveCmd(repo, sessionID, snapshot *domain.Session, token uint64) tea.Cmd`: repo.SaveSession → saveDoneMsg / saveErrorMsg
  - Purpose: 要約 / 保存を tea.Cmd 化
  - _Leverage: provider.Summarize, persistence.Repository, domain.Session_
  - _Requirements: 6.1, 6.2, 6.5, 7.2, 7.3, 7.4_
  - _Test cases:_
    - stub provider が `"要約テキスト"` → `summaryDoneMsg{Token, Target, Text="要約テキスト"}`
    - stub provider error → `summaryErrorMsg{Token, Target, Err}`
    - empty messages → `summaryDoneMsg{Text:""}` (provider.Summarize の仕様)
    - memfs Repository → `saveDoneMsg{Token}`
    - Repository が error → `saveErrorMsg{Token, Err}`
  - _Prompt: Implement the task for spec tui, first run spec-workflow-guide to get the workflow guide then implement the task: Role: 副作用 cmd を 2 種実装する Go 開発者 | Task: summaryCmd / saveCmd を Test cases に従って TDD で実装 | Restrictions: snapshot の deep copy は本 spec では行わない (同 goroutine から並行 mutation はない設計のため) | _Leverage: provider, persistence_ | _Requirements: 6.1-6.5, 7.2-7.4_ | Success: 全テスト PASS、カバレッジ 100%。完了後 log-implementation 記録、tasks.md 更新_

- [x] 17. Update — chat 送信 / chatReplyMsg / chatErrorMsg / saveDoneMsg / saveErrorMsg / 自動要約フック / `/summarize` / flashExpire
  - File: `internal/tui/update.go` (追記), `internal/tui/update_chat_test.go`, `internal/tui/update_summary_test.go`
  - input フォーカス + mode=normal + Enter + parsedCmd=cmdNone (Arg!=""):
    - `currentNode.AppendMessage(RoleUser, arg)` (失敗時 flash で rollback 不要、append 自体に失敗)
    - 1 ターン目 (session.title=="無題") なら `req.GenerateTitle=true`
    - `pending.ChatToken = ++saveTokenSeq` をセット
    - `chatCmd(ctx, provider, buildChatRequest(model), token)` を返す
    - input.SetValue("")
  - chatReplyMsg ハンドラ:
    - Token が pending.ChatToken と一致しない → 無視
    - 一致 → `currentNode.AppendMessage(RoleAssistant, resp.Reply)`、SessionTitle 非空なら `Session.SetTitle(...)`、saveCmd を返す、pending.ChatToken=0
  - chatErrorMsg ハンドラ:
    - 一致 → 直前の user message を rollback (currentNode の messages から末尾 1 件削除)、flash に provider error を分類してセット、pending.ChatToken=0
  - saveDoneMsg → 何もしない (success は無音)
  - saveErrorMsg → flash `⚠ 自動保存失敗: <err>`
  - flashExpireMsg → flash クリア
  - 自動要約フック: ノード移動操作 (Dive / Branch / Up / GoToRoot / GoToTitle / GoToID / tree Enter / 削除) の前に、元ノードに messages があり `cfgMgr.Snapshot().Summary.Auto==true` なら `summaryCmd(...)` を batch cmd として返す
  - `/summarize` (mode=normal + cmdSummarize) → `Summary.Auto` に関わらず summaryCmd を返す
  - summaryDoneMsg ハンドラ → 対象ノードに `SetSummary(text)`、saveCmd を返す
  - summaryErrorMsg → flash `⚠ 要約失敗`
  - Esc (mode=normal + pending.ChatToken!=0) → ctx をキャンセル → tea.Cmd で goroutine 中断、pending.ChatToken=0 (UI 即時復帰)
  - Purpose: AI / 保存 / 要約のフルフロー
  - _Leverage: chatCmd, summaryCmd, saveCmd, provider.BuildSystemPrompt, provider.AppendTitleInstruction_
  - _Requirements: 3.1-3.7, 6.1-6.5, 7.2-7.4_
  - _Test cases:_
    - chat 送信 → cmd が non-nil、input がクリア、user message が session に追加
    - `chatReplyMsg{Token=正しい}` → assistant message 追加、saveCmd 発火
    - `chatReplyMsg{Token=古い}` → 無視
    - `chatErrorMsg{Token=正しい}` → flash error、user message が rollback されている
    - 1 ターン目 + `chatReplyMsg{SessionTitle:"機械学習"}` → `session.Title()=="機械学習"`
    - cfg.Summary.Auto=true + ノード移動 → summaryCmd が batch cmd に含まれる
    - cfg.Summary.Auto=false + ノード移動 → summaryCmd は呼ばれない
    - /summarize → Auto に関わらず summaryCmd 発火
    - summaryDoneMsg → 対象ノードの summary 更新 + saveCmd
    - summaryErrorMsg → flash warn
    - saveErrorMsg → flash warn 「自動保存失敗」
    - flashExpireMsg → flash.Text=""
    - Esc (chat 進行中) → pending.ChatToken=0
  - _Prompt: Implement the task for spec tui, first run spec-workflow-guide to get the workflow guide then implement the task: Role: 非同期メッセージフローを TDD で書く Go 開発者 | Task: chat / summary / save の全フロー + 自動要約フック + Esc キャンセルを Test cases に従って実装。Token 管理を厳密に | Restrictions: rollback は currentNode の messages 末尾を削除する private helper を Node に追加するのではなく、Node 側で「未送信状態」を別管理する設計回避が望ましい。本 spec ではシンプルに `node.messages` への append を遅延 (chat reply 受信時に同時に追加) する案も検討 | _Leverage: chatCmd, summaryCmd, saveCmd_ | _Requirements: 3.1-3.7, 6.1-6.5, 7.2-7.4_ | Success: 全テスト PASS、カバレッジ 80% 以上。完了後 log-implementation 記録、tasks.md 更新_

## Phase 5: View 描画

- [x] 18. View — タイトルバー / ステータスバー / 各ペイン枠 / Lip Gloss 統合
  - File: `internal/tui/view.go`, `internal/tui/view_test.go`
  - `(Model) View() string`:
    - `width / height < 最小値` → 専用メッセージ
    - `mode == help` → renderHelp オーバーレイ (task 19)
    - 通常: `lipgloss.JoinVertical(titleBar, JoinHorizontal(left, right), statusBar)`
  - `titleBar(m)` → `veer — <title> · <provider>:<model>`
  - `statusBar(m)` → `node: <currentTitle>  turn: <N>  · tab: フォーカス · /dive /branch /up · ?: ヘルプ`
  - 各ペイン: ボーダー (focus 中はハイライト)、内容領域に文字列を流し込む
    - tree: flattenTree(...) 各行を `<indent><cursor?> <title>` で表示
    - chat: messages を `you: ...` / `ai: ...` で表示、chatScroll 反映
    - input: textinput.View() + 入力モードに応じた prompt 切替 (`> _` / `dive: _` / `delete? [y/N]` 等)
    - memo: textarea.View() (memoEdit 中) または currentNode.Memo() の static 表示
    - flash があれば chat ペイン下部に `✗ ...` / `⚠ ...` を着色
  - Purpose: 全画面構成
  - _Leverage: layout (task 6), styles (task 7), flattenTree, lipgloss_
  - _Requirements: 2.1, 2.2, 2.4, 2.5_
  - _Test cases:_
    - 80x24 未満 → 出力に「ウィンドウが小さすぎます」を含む
    - 通常サイズ → 出力にセッションタイトル / ノードタイトル / プロバイダー名 / "tab:" を含む
    - focus=focusTree → tree ペインのボーダーがハイライトスタイル (lipgloss を view から呼ばずスタイル文字列の一部を grep)
    - chat ペインに最後の user message と assistant message が両方含まれる
    - mode=deleteConfirm → status / chat / input 領域のいずれかに "[y/N]" を含む
    - flash がある → 出力に `✗` か `⚠` を含む
  - _Prompt: Implement the task for spec tui, first run spec-workflow-guide to get the workflow guide then implement the task: Role: TUI レイアウトを Lip Gloss で組み立てる Go 開発者 | Task: View() を Test cases に従って TDD で実装。レイアウト計算は task 6 を使い、スタイルは task 7 を使う | Restrictions: snapshot test (golden file) は本 spec ではしない (Lip Gloss の文字列差分が壊れやすいため、部分一致でアサート) | _Leverage: lipgloss, layout, styles, flattenTree_ | _Requirements: 2.1, 2.2, 2.4, 2.5_ | Success: 全テスト PASS、カバレッジ 70% 以上。完了後 log-implementation 記録、tasks.md 更新_

- [x] 19. Help オーバーレイ
  - File: `internal/tui/help.go`, `internal/tui/help_test.go`
  - `renderHelp(width, height int, km keymap) string`: Lip Gloss でテキストコマンド一覧 + キーバインド一覧を 2 カラムで表示、`lipgloss.Place(Center, Center)` で中央配置
  - Purpose: `?` キーオーバーレイ
  - _Leverage: lipgloss, keymap_
  - _Requirements: 9.1, 9.2, 9.3_
  - _Test cases:_
    - 出力に `/dive` / `/branch` / `/up` / `/root` / `/goto` / `/summarize` / `/memo` / `/rename` / `/delete` の文字列が全て含まれる
    - 出力に `tab` / `?` / `Ctrl+C` のキー名が含まれる
    - 80x24 で枠が画面内に収まる (各行の visible width ≤ 80)
    - View() で `mode==help` のときに renderHelp の出力が含まれる (中央配置)
  - _Prompt: Implement the task for spec tui, first run spec-workflow-guide to get the workflow guide then implement the task: Role: ヘルプオーバーレイを実装する Go 開発者 | Task: renderHelp を Test cases に従って TDD で実装 | Restrictions: ANSI シーケンスを除去した「visible width」を別 helper で計算してテストする | _Leverage: lipgloss, keymap_ | _Requirements: 9.1-9.3_ | Success: 全テスト PASS、カバレッジ 95% 以上。完了後 log-implementation 記録、tasks.md 更新_

## Phase 6: Runner 統合 (セッションロード / プロバイダー解決 / Bubble Tea 起動 / ctx 連動)

- [x] 20. Runner.Run — プロバイダー解決 / セッションロードまたは新規生成 / モデル名取得
  - File: `internal/tui/runner.go` (追記), `internal/tui/runner_test.go` (追記)
  - 流れ:
    1. `provider := r.cfg.cfgMgr.GetProvider()` → 空なら error 「provider が設定されていません」
    2. `p, err := r.cfg.resolver.Get(provider)` → `*provider.ProviderError{Code: ErrKeyNotSet}` なら「`apikey.<provider>` が設定されていません」、その他は wrap
    3. `modelName := r.cfg.cfgMgr.Snapshot().Providers[provider].Model`
    4. runOpts.IsNew=true なら:
       - `id := r.cfg.repo.NewSessionID()`
       - `s := domain.NewSession("無題", domain.WithClock(r.cfg.clock), domain.WithIDGenerator(r.cfg.idGen))`
       - 即 `r.cfg.repo.SaveSession(id, s)`
    5. runOpts.IsNew=false なら `r.cfg.repo.LoadSession(runOpts.SessionID)`
    6. `m := newModel(p, repo, cfgMgr, clock, idGen, s, id, modelName)`
    7. (Bubble Tea 起動は次タスク。本タスクでは m を返すヘルパ `setupModel(ctx, runOpts) (Model, error)` を export せずに切り出してテスト)
  - Purpose: 初期化フローの確立
  - _Leverage: registry.Resolver, persistence.Repository, config.Manager, domain.NewSession_
  - _Requirements: 1.2, 1.3, 1.4, 8.1, 8.2, 8.3_
  - _Test cases:_
    - cfgMgr.GetProvider()=="" → setupModel が error 「provider が設定されていません」
    - resolver が ErrKeyNotSet → error 「apikey」
    - resolver が他のエラー → wrap して伝播
    - IsNew=true → 新規セッション + repo.SaveSession 呼ばれた、Model.session.Title()=="無題"
    - IsNew=false + 存在 ID → セッション復元、Model.session=復元結果
    - IsNew=false + 存在しない ID → `*persistence.NotFoundError` 伝播
  - _Prompt: Implement the task for spec tui, first run spec-workflow-guide to get the workflow guide then implement the task: Role: TUI 初期化フローを TDD で書く Go 開発者 | Task: setupModel ヘルパを実装し、Run() の冒頭で呼ぶ。Bubble Tea 起動は次タスク | Restrictions: setupModel は package-private 関数 (テスト同パッケージ内で呼ぶ) | _Leverage: registry.Resolver, persistence.Repository, config.Manager_ | _Requirements: 1.2-1.4, 8.1-8.3_ | Success: 全テスト PASS、カバレッジ 90% 以上。完了後 log-implementation 記録、tasks.md 更新_

- [x] 21. Runner.Run — Bubble Tea プログラム起動 + ctx 連動 + I/O 注入
  - File: `internal/tui/runner.go` (追記), `internal/tui/runner_e2e_test.go`
  - `Run(ctx, runOpts)`:
    1. setupModel
    2. `prog := tea.NewProgram(m, tea.WithContext(ctx), tea.WithInput(r.cfg.input), tea.WithOutput(r.cfg.output), tea.WithAltScreen())`
    3. `_, err := prog.Run()` をブロック呼び出し
    4. err がある → wrap して return
    5. ctx.Err() で終了したなら ctx.Err() を return (キャンセル経路)
  - Purpose: TUI 本体起動 + 終了処理
  - _Leverage: tea.NewProgram, tea.WithContext_
  - _Requirements: 1.5, 1.6, 1.7, 8.1-8.4, 10.3_
  - _Test cases (headless):_
    - bytes.Buffer を input/output に注入、stub Provider/Repo/cfgMgr で Run を起動
    - 入力: "hello\n" 1 ターン → AI 応答後に "ctrl+c" でキャンセル
    - Run の戻り値が nil または ctx.Canceled
    - output buffer に "veer" / "無題" or 応答後タイトルを含む
    - ctx を pre-cancel した状態で Run → tea.Program の Run が即終了、err=ctx.Canceled (or nil)
  - _Prompt: Implement the task for spec tui, first run spec-workflow-guide to get the workflow guide then implement the task: Role: Bubble Tea プログラムをラップする Go 開発者 | Task: Run() を Test cases に従って TDD で実装 (headless 統合テスト含む) | Restrictions: tea.WithAltScreen は本実装では入れる (TTY 検証はしない)。Headless テストは tea.WithoutSignalHandler や tea.WithInput を使い実 TTY を要求しない | _Leverage: tea.NewProgram_ | _Requirements: 1.5-1.7, 8.1-8.4, 10.3_ | Success: 全テスト PASS、カバレッジ 70% 以上。完了後 log-implementation 記録、tasks.md 更新_

## Phase 7: cmd/veer/main.go 統合 + 仕上げ

- [x] 22. main.go から TUI を起動できるよう wiring 追加 (cli.WithTUIRunner で注入)
  - File: `cmd/veer/main.go` (追記), 必要なら `cmd/veer/main_test.go`
  - 既存の `run()` 関数の `cli.NewRootCmd(...)` 呼出に `cli.WithTUIRunner(tui.NewRunner(...))` を追加
  - tui.NewRunner には resolver / repo / cfgMgr を渡す
  - 既存テストが壊れないこと (cli パッケージは tui を import しないので循環なし)
  - Purpose: 本番バイナリで `veer new` / `veer open` が動く
  - _Leverage: cli.WithTUIRunner, tui.NewRunner_
  - _Requirements: 1.1, 8.1, 10.1, 10.2_
  - _Test cases:_
    - `go build ./cmd/veer/...` 成功
    - `./veer --help` で new / open がリストされる (既存)
    - 手動: `./veer new` を起動して TUI が立ち上がる (E2E 動作確認はマニュアル、本タスクでは smoke test)
  - _Prompt: Implement the task for spec tui, first run spec-workflow-guide to get the workflow guide then implement the task: Role: main の wiring を更新する Go 開発者 | Task: cli.WithTUIRunner で tui.NewRunner を注入。既存 main の構造を最小限の変更で更新 | Restrictions: configAdapter / verifier 等の既存 wiring は壊さない | _Leverage: cli, tui_ | _Requirements: 1.1, 8.1, 10.1, 10.2_ | Success: build + 既存 cli テスト PASS、./veer --help で new/open が表示される。完了後 log-implementation 記録、tasks.md 更新_

- [x] 23. E2E 統合 + 仕上げ (race / vet / cover / 手動 smoke)
  - File: `internal/tui/e2e_test.go` (httptest 経由で実 HTTP 1 ターン)
  - httptest サーバを Claude エンドポイントに見立て、registry.Default 経由で Resolver を構築
  - bytes.Buffer 入力に「機械学習について教えて\n」+ Ctrl+C を流す
  - Run の戻り値 nil、output buffer にタイトル「機械学習」が含まれる、repo に保存されたセッションを LoadSession で読んで Title="機械学習"
  - 仕上げ:
    - `go test -race -cover ./internal/tui/...` でカバレッジ 70% 以上を確認
    - `go vet ./...` クリーン
    - `go build ./...` 成功
    - 手動 smoke: `./veer new` で TUI が起動し、文字入力で AI 応答が返る (本物の API キー使用、ローカル環境でのみ)
  - Purpose: 実 HTTP 経路の確認 + 全体品質チェック
  - _Leverage: httptest, claude.New, registry.Default_
  - _Requirements: 全件 (E2E)_
  - _Test cases:_
    - httptest が `[TITLE: 機械学習]` 付き応答を返す → セッションタイトルが「機械学習」
    - httptest が 401 → flash に「APIキーが無効」
    - httptest がタイムアウト → flash に「ネットワーク」
    - tui パッケージ全体カバレッジ 70%+
  - _Prompt: Implement the task for spec tui, first run spec-workflow-guide to get the workflow guide then implement the task: Role: E2E と品質確認を行う Go 開発者 | Task: httptest 経由の E2E テスト + 全体の race/vet/cover チェック | Restrictions: 手動 smoke は本実装の対象外、ドキュメント記載のみ。E2E は CI で再現可能であること | _Leverage: httptest, claude, registry_ | _Requirements: 全件_ | Success: カバレッジ 70%+、race/vet/build クリーン、E2E PASS。完了後 log-implementation 記録、tasks.md 更新_
