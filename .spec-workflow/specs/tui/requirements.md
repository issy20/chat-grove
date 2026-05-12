# Requirements Document — tui

## Introduction

Veer の **TUI (Terminal User Interface) 層** を定義する。`internal/tui` パッケージとして
Bubble Tea (Elm Architecture) ベースのフルスクリーン TUI を実装し、`cli.TUIRunner`
interface を満たして `cmd/veer/main.go` から `cli.WithTUIRunner(...)` 経由で
注入される。`veer new` / `veer open [<id>]` の実体は本 spec で完成する。

`SPECIFICATION.md` の以下のセクションを実現する:

- 「コンセプト：知識ツリーの構築」(ツリー操作の振る舞い)
- 「セッションの開始」(1 ターン目のタイトル自動生成)
- 「ノード操作 / テキストコマンド / TUI キーバインド」
- 「ノード削除の挙動」(繰り上げ / 再帰 / ルート保護 / 確認ダイアログ)
- 「TUI レイアウト」(4 ペイン + ステータスバー)
- 「要約 (summary) の生成タイミング」(自動 / 手動 / OFF 設定対応)
- 「AI へ送る情報の設計」(BuildSystemPrompt の利用)

**スコープ外** (別 spec で扱う):

- `veer update` (GitHub API でバージョン取得) → `distribution`
- ビルド / クロスコンパイル / リリース → `distribution`
- 起動時のアップデート通知バナー → `distribution`
- セッション CRUD のロジック自体 → 既に `persistence` spec で完成
- AI プロバイダーへの HTTP リクエスト → 既に `provider` spec で完成
- 設定の読み書き / キーチェーン → 既に `config-management` spec で完成

設計上の重要ポイント:

- **Bubble Tea (Elm Architecture)** を採用: 単一 `Model` + `Update(msg)` + `View()` の
  関数型風 MVU パターン
- **Lip Gloss** でレイアウトとスタイリング (ボーダー / 配色)
- **Bubbles** の `textinput` / `textarea` / `viewport` / `list` を可能な範囲で再利用
- **依存はすべて Functional Options で注入**: `provider.Provider` を解決する
  `Resolver` / `persistence.Repository` / `config.Manager` (Snapshot / GetProvider /
  SetSummaryAuto などの読み取りで利用) / `domain.Clock` / `domain.IDGenerator` /
  入出力デバイス (TTY) を差し替え可能
- **AI 通信は非同期 cmd**: `tea.Cmd` でラップし、Bubble Tea の Update に
  `chatReplyMsg` / `chatErrorMsg` / `summaryDoneMsg` / `titleResolvedMsg` を返す
- **永続化は副作用 cmd**: ターン完了時に `Repository.SaveSession(id, s)` を呼ぶ
  `tea.Cmd` を発火 (Model 自体は同期保存しない)
- **キャンセル可能**: `ctx` のキャンセルで進行中の HTTP リクエストを中断し、
  Bubble Tea を `tea.Quit` で終了する
- **state machine**: フォーカス位置 (tree / chat / input / memo) と入力モード
  (通常チャット / `/memo` 編集 / 削除確認 / リネーム入力) を明示的に表現

## Alignment with Product Vision

`SPECIFICATION.md` の「セッションの開始」フローを完成させる:

```
$ veer new
→ TUI 起動 (タイトル「無題」、ルートノードのみ)

you> 機械学習について体系的に学びたい
→ AI が返答、同時にセッションタイトル「機械学習」を自動命名
→ タイトルバーが「無題」→「機械学習」に更新
→ ノード「機械学習」内で会話継続

you> /dive 教師あり学習
→ バックグラウンドで現在ノードの要約を生成・保存
→ 子ノード「教師あり学習」を作成し移動
→ tree ペインに新ノードが即座に反映
```

完成すると `veer new` / `veer open` が `SPECIFICATION.md` の TUI レイアウト通り
動作する。

## Requirements

### Requirement 1: TUIRunner interface の実装

**User Story:** Veer のメイン (`cmd/veer/main.go`) から `cli.WithTUIRunner(...)` で
注入できる型を `internal/tui` パッケージで提供したい。`veer new` / `veer open` の
コマンドが TUI を起動できることを最優先で保証する。

#### Acceptance Criteria

1. WHEN `tui.NewRunner(opts...)` を呼ぶ THEN system SHALL `cli.TUIRunner` interface
   (`Run(ctx context.Context, opts cli.RunOpts) error`) を満たす型を返す
2. WHEN `Runner.Run(ctx, cli.RunOpts{IsNew: true})` を呼ぶ THEN system SHALL 新規
   セッション (タイトル「無題」、ルートノードのみ) を作って Bubble Tea プログラムを
   起動し、終了するまでブロックする
3. WHEN `Runner.Run(ctx, cli.RunOpts{IsNew: false, SessionID: "..."}) ` を呼ぶ THEN
   system SHALL `Repository.LoadSession(SessionID)` で復元したセッションで Bubble Tea
   を起動する
4. WHEN セッション復元に失敗する THEN system SHALL `*persistence.NotFoundError` を
   そのまま返し、TUI を起動しない
5. WHEN `ctx.Done()` がトリガーされる THEN system SHALL Bubble Tea を `tea.Quit` で
   終了し、進行中の HTTP リクエストを中断する
6. WHEN Bubble Tea プログラムが正常終了する THEN system SHALL `nil` を返す
7. WHEN Bubble Tea プログラム自体がエラーで終了する THEN system SHALL そのエラーを
   wrap して返す

### Requirement 2: モデル構造とレイアウト

**User Story:** 利用者として、`SPECIFICATION.md` の TUI レイアウト通り 4 ペイン構成
(knowledge tree / memo / chat / input + ステータスバー) で会話したい。フォーカスが
今どこにあるか視覚的にわかり、tab キーで巡回できると操作しやすい。

#### Acceptance Criteria

1. WHEN TUI が起動する THEN system SHALL 端末を Alt-Screen (フルスクリーン) モードに
   切り替え、5 領域 (タイトルバー / tree / memo / chat / input + ステータスバー) を
   `SPECIFICATION.md` のレイアウト通りに配置する
2. WHEN ターミナルがリサイズされる (`tea.WindowSizeMsg`) THEN system SHALL 各ペイン
   の幅・高さを再計算して再描画する。最小サイズ (例: 80x24 未満) ではメッセージを
   表示する
3. WHEN フォーカスペインを切り替える (tab キー) THEN system SHALL `tree` → `chat` →
   `input` → `memo` → `tree` の順で巡回し、フォーカス中のペインのボーダーを
   ハイライト表示する
4. WHEN タイトルバーが描画される THEN system SHALL `veer — <セッションタイトル> · <プロバイダー>:<モデル>` 形式で表示する。タイトル未設定時は「無題」、モデル未設定時は省略
5. WHEN ステータスバーが描画される THEN system SHALL 現在ノードのタイトル / ターン数 /
   主要キーバインドガイド (`tab: フォーカス · /dive /branch /up · ?: ヘルプ`) を表示する

### Requirement 3: チャットフロー (1 ターン目)

**User Story:** 利用者として、`veer new` 直後の最初のメッセージで AI に質問すると、
返答と同時にセッションタイトル (= ルートノードタイトル) が自動命名されてほしい。
そのまま会話を続けられること。

#### Acceptance Criteria

1. WHEN 利用者が入力欄にテキストを入力して Enter を押す AND `/` で始まらない THEN
   system SHALL 入力をユーザメッセージとして現在ノードに追加し、Provider.Chat を
   非同期で呼ぶ
2. WHEN 1 ターン目 (= まだセッションタイトルが「無題」) THEN system SHALL
   `ChatRequest.GenerateTitle = true` でリクエストを送信し、応答に含まれる
   `SessionTitle` で `Session.SetTitle(title)` を呼ぶ
3. WHEN 1 ターン目に SessionTitle が抽出できなかった THEN system SHALL タイトルは
   「無題」のまま維持し、エラーは表示しない (SPECIFICATION の `ExtractTitle` 仕様)
4. WHEN AI のレスポンスが届く THEN system SHALL assistant メッセージを現在ノードに
   追加し、chat ペインに表示する。続いて Repository.SaveSession を非同期で呼ぶ
5. WHEN レスポンス受信中 THEN system SHALL chat ペイン下部に「考え中...」スピナーを
   表示し、入力欄を一時的に disabled にする (連投防止)
6. WHEN AI 通信中に Esc を押す THEN system SHALL ctx を cancel して進行中の通信を
   中断し、入力欄を再度有効化する。中断したターンのユーザメッセージは保存しない
7. WHEN Provider.Chat がエラーを返す THEN system SHALL chat ペイン下部にエラー
   メッセージを表示 (`✗ <error>`) し、ユーザメッセージを取り消す (rollback)

### Requirement 4: テキストコマンド

**User Story:** 入力欄から `/` で始まるテキストコマンドでツリー操作を実行したい。
`SPECIFICATION.md` の表に列挙されたコマンドを全て使えること。

#### Acceptance Criteria

1. WHEN 入力欄で `/dive <title>` Enter THEN system SHALL `Session.Dive(title)` を呼び
   現在ノードを子ノードに移動。失敗 (空タイトル等) は `✗ <error>` を chat 下部に表示
2. WHEN `/branch <title>` Enter THEN system SHALL `Session.Branch(title)` を呼ぶ。
   ルート上で実行した場合は `ErrRootForbidden` を表示
3. WHEN `/up` Enter THEN system SHALL `Session.Up()` を呼ぶ。ルートで実行した場合は
   `ErrAlreadyAtRoot` を表示
4. WHEN `/root` Enter THEN system SHALL `Session.GoToRoot()` を呼ぶ (冪等)
5. WHEN `/goto <title or ID>` Enter THEN system SHALL ID パースを試行→失敗時 title
   検索。`NotFoundError.Suggestions` がある場合は `候補: a, b, c` を表示
6. WHEN `/summarize` Enter THEN system SHALL `provider.Summarize(ctx, p, current.Messages())` を
   非同期で呼び、戻った要約を現在ノードの `SetSummary` で書き込む
7. WHEN `/memo` Enter THEN system SHALL memo 編集モードに入る (memo ペインに
   フォーカス + textarea 有効化)。Esc で破棄、Ctrl+S または `:w` で保存
8. WHEN `/rename <new title>` Enter THEN system SHALL `Session.CurrentNode().Rename(new)` を呼ぶ
9. WHEN `/delete` Enter THEN system SHALL 確認ダイアログを表示
   (`「<title>」を削除しますか？子ノード N 件は親ノードに繰り上がります。[y/N]`)。
   y で削除、N (デフォルト) でキャンセル。Session.DeletePromote を呼ぶ
10. WHEN `/delete --recursive` Enter THEN system SHALL 確認ダイアログを表示
    (`「<title>」を削除しますか？子ノード N 件も削除されます。この操作は取り消せません。[y/N]`)。
    y で `Session.DeleteRecursive` を呼ぶ
11. WHEN ルートに対して `/delete` または `/delete --recursive` THEN system SHALL
    `✗ ルートノードは削除できません` を表示 (`Session.Delete*` の `ErrRootForbidden`)
12. WHEN 認識できない `/xxx` を入力する THEN system SHALL `✗ unknown command: /xxx` を
    表示し、入力欄は維持

### Requirement 5: tree ペインのキーバインド

**User Story:** マウス無しのターミナルでも素早くノード移動・編集できるよう、
ツリーペインにフォーカス中はワンキーで主要操作したい。

#### Acceptance Criteria

1. WHEN tree ペインフォーカス中 AND `j` / `k` THEN system SHALL 選択ノードを次/前の
   表示行に移動 (深さ優先順)
2. WHEN tree ペインフォーカス中 AND `Enter` THEN system SHALL 選択ノードを現在ノードに
   切り替え (`Session.GoToID`)
3. WHEN tree ペインフォーカス中 AND `d` THEN system SHALL 入力モードを `dive` に切り
   替え、ステータスバーに「dive: 子ノードのタイトルを入力」を表示。Enter で `Session.Dive`
4. WHEN tree ペインフォーカス中 AND `b` THEN system SHALL 入力モードを `branch` に
   切り替え、Enter で `Session.Branch`
5. WHEN tree ペインフォーカス中 AND `u` THEN system SHALL `Session.Up()` を呼ぶ
6. WHEN tree ペインフォーカス中 AND `e` THEN system SHALL 入力モードを `rename` に
   切り替え (現タイトルを初期値)、Enter で `Node.Rename`
7. WHEN tree ペインフォーカス中 AND `m` THEN system SHALL memo 編集モードに入る
   (要件 4.7 と同じ)
8. WHEN tree ペインフォーカス中 AND `r` THEN system SHALL 入力モードを `reparent` に
   切り替え、Enter で新親ノードのタイトル/ID を解決して `Session.Reparent`
9. WHEN tree ペインフォーカス中 AND `x` THEN system SHALL 確認ダイアログ
   (繰り上げ削除) を表示 (要件 4.9 と同じ)
10. WHEN tree ペインフォーカス中 AND `X` THEN system SHALL 確認ダイアログ
    (再帰削除) を表示 (要件 4.10 と同じ)
11. WHEN tree ペインの選択ノードがルートで `x` / `X` が押される THEN system SHALL
    `✗ ルートノードは削除できません` を chat 下部に表示

### Requirement 6: 自動要約

**User Story:** ノードを離れるたびに、そのノードでの会話が自動で要約されると、
あとで読み返したときに全体像を掴みやすい。コスト重視ユーザは設定で OFF にできること。

#### Acceptance Criteria

1. WHEN ノード移動操作 (`/dive` / `/branch` / `/up` / `/root` / `/goto` / tree `Enter`)
   が実行される AND 元ノードに 1 つ以上 messages がある AND `config.Manager.Snapshot().Summary.Auto == true`
   THEN system SHALL バックグラウンドで `provider.Summarize(ctx, p, oldNode.Messages())` を
   呼び、結果を `oldNode.SetSummary(text)` で書き込む
2. WHEN 自動要約のリクエスト中にユーザが既にノード移動を完了している THEN system SHALL
   UI のブロックなしに完了させ、終わった時点で `SaveSession` を呼ぶ
3. WHEN `Summary.Auto == false` THEN system SHALL 自動要約 cmd は発火しない
4. WHEN `/summarize` を明示的に呼ぶ THEN system SHALL `Summary.Auto` の値に関わらず
   現在ノードの要約を生成・保存する (手動オーバーライド)
5. WHEN 自動要約がエラーで失敗する THEN system SHALL UI には何も表示せず、ステータス
   バーに小さく `⚠ 要約失敗` を 3 秒表示する程度に留める (ユーザ操作をブロックしない)

### Requirement 7: 永続化

**User Story:** ターンごとに自動保存され、TUI を Ctrl+C で強制終了しても
直前のターンまで復元できる安心感がほしい。

#### Acceptance Criteria

1. WHEN 新規セッションが TUI 起動時に作られる THEN system SHALL `Repository.NewSessionID()`
   で ID を採番し、即座に空セッションを `SaveSession` で保存する
2. WHEN ユーザメッセージ + AI レスポンスのターンが完了する THEN system SHALL
   `SaveSession(id, session)` を非同期 cmd で呼ぶ
3. WHEN ノードのタイトル/メモ/要約が変更される THEN system SHALL `SaveSession` を非同期
   cmd で呼ぶ
4. WHEN `Repository.SaveSession` がエラーを返す THEN system SHALL chat 下部に
   `⚠ 自動保存失敗: <error>` を表示 (UI 操作はブロックしない)
5. WHEN TUI が `tea.Quit` で終了する THEN system SHALL 最終 SaveSession の完了を待って
   から Run() を return する (`Program.Wait()` 相当)

### Requirement 8: プロバイダー解決

**User Story:** TUI 起動中に `config.Provider` を切り替えるユースケースは今は無いが、
起動時には選択中プロバイダーで Chat を呼べないとならない。プロバイダー未設定や
API キー未設定の場合は明確にエラー表示したい。

#### Acceptance Criteria

1. WHEN TUI が起動するとき THEN system SHALL `config.Manager.GetProvider()` で
   プロバイダー名を取得し、`Resolver.Get(name)` で Provider インスタンスを取得する
2. WHEN プロバイダー未設定 (空文字) THEN system SHALL TUI 起動を中止し、Runner.Run は
   `provider が設定されていません。veer config set provider <name> を実行してください`
   というエラーを返す (TUI を開かない)
3. WHEN API キー未設定 (Provider 解決時に `ErrKeyNotSet`) THEN system SHALL 同様に
   Runner.Run は `apikey.<provider> が設定されていません。veer config set apikey.<provider> <key> を実行してください` を返す
4. WHEN TUI 起動後にプロバイダーが Chat エラー (401 / network 等) を返す THEN system SHALL
   `*provider.ProviderError` の Code を見て chat 下部に分類された日本語メッセージを
   表示する (`config verify` の renderVerifyError 流用想定)

### Requirement 9: ヘルプ画面

**User Story:** 操作に迷ったときに `?` キーでヘルプを開きたい。コマンド一覧と
キーバインド一覧を見られること。

#### Acceptance Criteria

1. WHEN 任意のペインフォーカス中 AND `?` が押される (入力モード中を除く) THEN system SHALL
   オーバーレイ表示のヘルプ画面を開き、テキストコマンド表 + キーバインド表を表示
2. WHEN ヘルプ画面表示中 AND `?` または `q` または `Esc` THEN system SHALL ヘルプを
   閉じて元の表示に戻る
3. WHEN ヘルプ画面が表示されている AND ターミナルがリサイズされる THEN system SHALL
   ヘルプを再描画する

### Requirement 10: 依存注入と純粋関数化

**User Story:** Veer 本体 (`cmd/veer/main.go`) は最小限の wiring で TUI を起動でき、
テストでは AI / 永続化 / 時刻をすべて差し替えてヘッドレス検証したい。

#### Acceptance Criteria

1. WHEN `tui.NewRunner(opts...)` を呼ぶ THEN system SHALL 以下の Functional Options を
   受け付ける:
   - `WithResolver(registry.Resolver)` (必須)
   - `WithRepository(persistence.Repository)` (必須)
   - `WithConfigManager(*config.Manager)` (必須)
   - `WithClock(func() time.Time)` (省略時 `time.Now().UTC()`)
   - `WithIDGenerator(domain.IDGenerator)` (省略時単調増加カウンタ)
   - `WithInput(io.Reader)` / `WithOutput(io.Writer)` (省略時 stdin/stdout、テスト用)
2. WHEN 必須オプションが欠ける THEN system SHALL `tui.NewRunner` が non-nil error を
   返し、Runner は生成されない
3. WHEN テストで `bytes.Buffer` を Output、メモリパイプを Input に注入する THEN system SHALL
   実 TTY を必要とせず TUI の `Model.Update` / `Model.View` を直接呼べる構造とする
   (Bubble Tea の `tea.WithInput` / `tea.WithOutput` を利用)
4. WHEN Update / View / コマンドハンドラが純粋関数として書ける範囲では THEN system SHALL
   メソッドではなく package-level の関数として実装し、Model の状態遷移を単体テスト可能にする

## Non-Functional Requirements

### Code Architecture and Modularity

- **Single Responsibility**: 1 ファイル 1 担当 (model.go / update.go / view.go /
  layout.go / chat_cmd.go / save_cmd.go / summary_cmd.go / keymap.go / help.go / runner.go)
- **Modular Design**: tea.Cmd は副作用ごとに独立した関数で実装し、Update から呼ぶ
- **Dependency Management**: tui パッケージは domain / persistence / provider / config /
  cli (TUIRunner interface 参照のみ) に依存するが、逆方向の依存はゼロ
- **Clear Interfaces**: 公開 API は `NewRunner`, `Option`, `Runner` の 3 つだけ

### Performance

- 起動時間: cold start で 200ms 以内に初期画面表示 (Bubble Tea 初期化 + Repository
  読み込み + Provider 初期化)
- 1 ターンあたりの内部処理: AI 通信時間を除き 50ms 以内 (描画 + state 更新)
- 大量ノード (~100 ノード) のセッションでも tree ペインのスクロールが快適に動作する

### Security

- API キー本体を画面に出力しない (Provider 解決は registry に委譲)
- メモ・要約・会話ログは平文で保存される (BYOK の前提)
- クラッシュレポートは出さない (panic は recover してエラー画面に切り替え、ログは
  `~/.config/veer/crash.log` などには **書かない**)

### Reliability

- 想定外の Bubble Tea メッセージや nil pointer で panic しない。recover で
  画面をエラー状態に切り替え、`tea.Quit` で正常終了する
- ファイル I/O / HTTP / Provider 解決の失敗はすべて UI に伝え、強制終了しない
- Ctrl+C → ctx.Cancel → 進行中 cmd 中断 → tea.Quit → Run 戻り のフローが
  どの状態からでも 1 秒以内に完了する

### Testability

- カバレッジ目標: 70% 以上 (TUI は Bubble Tea / TTY 依存部があるため CLI 層より低め)
- `Model.Update` / `Model.View` は単体テスト可能 (純粋関数化された state 遷移)
- `tea.Program` を起動するレベルの統合テストは headless mode (`tea.WithInput`/
  `tea.WithOutput` に bytes.Buffer 注入) で記述
- AI 通信は `stubProvider` (provider-abstraction spec の testProvider 流用) で差し替え

### Compatibility

- Go 1.25 以上
- ターミナル: Alt-Screen / 色 / UTF-8 をサポート (macOS Terminal / iTerm2 / Alacritty /
  Windows Terminal で動作)
- 環境変数 `NO_COLOR` を尊重 (色付けをスキップ)
- 環境変数 `VEER_NO_TUI=1` (本 spec ではテスト用) で TUI 起動をエラーで拒否
  (将来的に CI で TUI バイナリ実行時の安全装置として利用想定)

### Maintainability

- Bubble Tea / Lip Gloss / Bubbles のバージョンは `go.mod` で明示固定
- 主要 state はすべて Model のフィールドに集約し、global state を持たない
- 1 操作 = 1 Update メッセージの規約を守る (1 つの key 入力で複数 cmd を返すのは可)
