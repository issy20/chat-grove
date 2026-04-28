# Tasks Document — domain-model

> **TDD 実施方針 (t_wada 流)**
> 各タスクは以下のサイクルで進める:
> 1. テストリスト（タスク内の "Test cases" 欄）から1つを選び、失敗するテストを書く（Red）
> 2. テストを通す最小限の実装を書く（Green）
> 3. リファクタリング（Refactor）。テストが全て通ることを確認
> 4. テストリストの全項目を消化したらタスク完了
> 5. 気づいた追加テスト観点はリストに追記してから消化
>
> **共通の前提**:
> - 実装は `internal/domain/` パッケージ内に閉じる（外部依存は標準ライブラリ + `testify` のみ）
> - すべてのテストは `go test ./internal/domain/...` で実行可能
> - 各タスク完了時に `go test -cover ./internal/domain/...` でカバレッジを確認

---

- [x] 1. プロジェクト依存追加とドメインパッケージスケルトン作成
  - File: `go.mod`, `go.sum`, `internal/domain/doc.go`
  - `go get github.com/stretchr/testify` を実行し依存を追加する
  - `internal/domain/doc.go` を作成し、パッケージ概要コメントを記述する（package domain）
  - Purpose: 後続全タスクの土台となるパッケージとテスト基盤を整える
  - _Leverage: `go.mod`（既存）_
  - _Requirements: 全要件の前提_
  - _Prompt: Implement the task for spec domain-model, first run spec-workflow-guide to get the workflow guide then implement the task: Role: Goプロジェクトの基盤整備担当 | Task: testify ライブラリを依存に追加し、`internal/domain/` ディレクトリと `doc.go` を作成する。`doc.go` はパッケージ宣言とパッケージレベルのコメント（このパッケージが Veer の知識ツリーのドメインモデルである旨）のみ含む。`go build ./...` と `go test ./...`（テスト0件でPASS）が成功することを確認 | Restrictions: 機能コードはまだ書かない。`internal/domain/` 配下に他のファイルは作らない。go.sum を手で編集しない | _Leverage: 既存の `go.mod` と `main.go` の構造_ | _Requirements: 全要件の前提_ | Success: `go build ./...` 成功、`go test ./...` で no test files でも失敗しない、`go.mod` の require ブロックに testify が記載されている。完了後 log-implementation で記録し、tasks.md の `[ ]` を `[x]` に更新_

- [x] 2. Role 型と Message 値オブジェクトの実装
  - File: `internal/domain/message.go`, `internal/domain/message_test.go`
  - `Role` 型（string ベース）と定数 `RoleUser`, `RoleAssistant`, `Role.Valid()` メソッドを実装
  - `Message` 構造体と `NewMessage(role, content)` コンストラクタを実装（不正 role でエラー返却）
  - Purpose: ノードに格納される会話メッセージの型安全な表現を確立する
  - _Leverage: なし（純粋な値オブジェクト）_
  - _Requirements: 4.5, 4.6_
  - _Test cases:_
    - `Role.Valid()` で `RoleUser` / `RoleAssistant` が true、それ以外（`""`, `"system"`, `"User"` 等）が false
    - `NewMessage(RoleUser, "hi")` が成功、Role と Content が正しくセットされる
    - `NewMessage(Role("invalid"), "hi")` が `ErrInvalidRole` を返す（このタスクではエラーは未定義のため、最初は `errors.New` で仮実装し、タスク3で sentinel に差し替え）
    - `NewMessage(RoleUser, "")` は成功する（空文字列は許容、要件にバリデーションなし）
  - _Prompt: Implement the task for spec domain-model, first run spec-workflow-guide to get the workflow guide then implement the task: Role: Goでの値オブジェクト設計に長けたドメイン開発者 | Task: t_wada 流 TDD で Role 型と Message 構造体を実装する。Test cases に列挙された各テストを Red→Green→Refactor で1件ずつ消化する。Role は string 型エイリアス、定数2つと Valid() メソッドを持つ。Message は Role と Content を持つ構造体で、NewMessage コンストラクタは Role が無効なら error を返す。エラーの sentinel は次タスクで定義するため、本タスクでは `errors.New("invalid role")` で仮実装してよい | Restrictions: テストを先に書いて失敗を確認してから実装する。Role を int 等に変えない（design.md 準拠）。Message のフィールドは公開 (Role, Content)。バリデーションは NewMessage のみが担当し、構造体直接構築は避ける慣習を docコメントで示す | _Leverage: 標準 `errors` パッケージ_ | _Requirements: 4.5, 4.6_ | Success: `go test ./internal/domain/...` 全 PASS、テストカバレッジ 100%、Test cases の全項目が `[x]` 相当に消化済み。完了後 log-implementation で記録、tasks.md を `[x]` に更新_

- [x] 3. ドメインエラーの sentinel 定義とラップ型
  - File: `internal/domain/errors.go`, `internal/domain/errors_test.go`, `internal/domain/message.go`（仮実装の差し替え）
  - sentinel エラー（`ErrInvalidTitle`, `ErrInvalidRole`, `ErrNotFound`, `ErrAmbiguous`, `ErrRootForbidden`, `ErrAlreadyAtRoot`）を定義
  - ラップ型 `NotFoundError`（Query, Suggestions）と `AmbiguousError`（Title, CandidateIDs）を定義し、それぞれ `Error()` と `Unwrap()` を実装
  - `message.go` の `errors.New` を `ErrInvalidRole` に差し替え
  - Purpose: 上位レイヤが `errors.Is` で型判定できる統一エラー設計を確立する
  - _Leverage: 標準 `errors`, `fmt` パッケージ_
  - _Requirements: Non-Functional / Usability_
  - _Test cases:_
    - 各 sentinel エラーが nil でない、メッセージが "domain: ..." で始まる
    - `errors.Is(NotFoundError{...}, ErrNotFound)` が true
    - `errors.Is(AmbiguousError{...}, ErrAmbiguous)` が true
    - `NotFoundError.Error()` に Query と Suggestions が含まれる
    - `AmbiguousError.Error()` に Title と CandidateIDs が含まれる
    - `message_test.go` の不正 role テストが `errors.Is(err, ErrInvalidRole)` で true になる
  - _Prompt: Implement the task for spec domain-model, first run spec-workflow-guide to get the workflow guide then implement the task: Role: Go のエラー設計に詳しいドメイン開発者 | Task: design.md の errors.go 設計通りに sentinel 群とラップ型2つを実装し、Test cases を Red→Green→Refactor で消化する。message.go の仮 error も sentinel に差し替え、message_test.go のアサーションを `errors.Is` ベースに更新する | Restrictions: ラップ型は必ず `Unwrap()` を持ち sentinel を返す。エラーメッセージは "domain: " プレフィックス統一。pkg/errors 等の外部ライブラリは使わない（標準 errors のみ） | _Leverage: design.md の Error Handling 節, タスク2の message.go_ | _Requirements: Non-Functional / Usability, 4.6_ | Success: 全テスト PASS、`errors.Is` 判定が全 sentinel で動作、message_test も新シグネチャで PASS。log-implementation で記録、tasks.md 更新_

- [x] 4. Functional Options（Clock / IDGenerator）の実装
  - File: `internal/domain/options.go`, `internal/domain/options_test.go`
  - `Clock`, `IDGenerator` 関数型と `Option` 関数型を定義
  - `WithClock(c Clock) Option`, `WithIDGenerator(g IDGenerator) Option` を実装
  - 内部用 `sessionConfig` 構造体と、デフォルト値（`time.Now().UTC` と単調増加カウンタ）を返す `defaultConfig()` を実装
  - Purpose: テスト時に時刻と ID を決定的に注入可能にする
  - _Leverage: 標準 `time` パッケージ_
  - _Requirements: Non-Functional / Testability_
  - _Test cases:_
    - `defaultConfig()` の `clock()` を呼ぶと UTC の現在時刻に近い値が返る（±1秒以内）
    - `defaultConfig()` の `idGen()` を連続2回呼ぶと連続した整数が返る（1, 2 など）
    - `WithClock(fixedClock)` を適用すると config.clock が差し替わる
    - `WithIDGenerator(seqGen)` を適用すると config.idGen が差し替わる
    - 複数 Option を順番適用しても各設定が反映される
  - _Prompt: Implement the task for spec domain-model, first run spec-workflow-guide to get the workflow guide then implement the task: Role: Go の Functional Options パターンに精通したドメイン開発者 | Task: design.md の Component 4 仕様通りに Option / Clock / IDGenerator を実装する。Test cases を Red→Green→Refactor で消化。sessionConfig はパッケージ内部のみ可視（小文字始まり）にする | Restrictions: NewSession 自体はまだ実装しない（次タスク）。Option パターン以外（構造体直接渡し等）は採用しない。`time.Now()` の直接呼び出しはデフォルト Clock 内部のみに限定 | _Leverage: design.md の Components / Options_ | _Requirements: Non-Functional / Testability_ | Success: 全テスト PASS。decoupling 確認: タスク2,3 のコードは options.go に依存しないこと。log-implementation で記録、tasks.md 更新_

- [x] 5. Node 型の生成と読み取り API
  - File: `internal/domain/node.go`, `internal/domain/node_test.go`
  - `NodeID` 型（int ベース）と `Node` 構造体（全フィールド非公開）を定義
  - パッケージ内部用コンストラクタ `newNode(id, parentID, title, createdAt) (*Node, error)` を実装（title 空ならエラー、空白 trim も空ならエラー）
  - 全 getter メソッド（`ID/Title/Summary/Memo/Messages/ParentID/ChildrenIDs/CreatedAt/IsRoot`）を実装。スライス系は **コピーを返す**
  - Purpose: ツリーの構成要素である Node の不変な側面と読み取り API を確立する
  - _Leverage: タスク2,3 の Message / errors_
  - _Requirements: 1.1, 1.2, 1.3, 1.4, 1.5_
  - _Test cases:_
    - `newNode(1, 0, "root", t)` 成功 → ID=1, ParentID=0, Title="root", CreatedAt=t, Messages/ChildrenIDs は空スライス, Summary/Memo は空文字列
    - `newNode(1, 0, "", t)` → `errors.Is(err, ErrInvalidTitle)`
    - `newNode(1, 0, "   ", t)` → `errors.Is(err, ErrInvalidTitle)`
    - `IsRoot()` は `parentID == 0` の時 true、それ以外 false
    - `Messages()` の戻り値を変更しても元の Node の messages に影響しない（コピー保証）
    - `ChildrenIDs()` の戻り値を変更しても元の Node に影響しない（コピー保証）
    - getter は全フィールドに対応している（`ID/Title/Summary/Memo/Messages/ParentID/ChildrenIDs/CreatedAt/IsRoot` の9個）
  - _Prompt: Implement the task for spec domain-model, first run spec-workflow-guide to get the workflow guide then implement the task: Role: Go でカプセル化を重視するドメイン設計者 | Task: design.md の Node 仕様通りに NodeID 型と Node 構造体を実装し、Test cases を Red→Green→Refactor で消化。フィールドは全て小文字始まり（非公開）、getter のみで読み取り可能。スライス getter はコピーを返してエイリアシング防止 | Restrictions: Node の編集メソッド（Rename 等）はまだ実装しない（次タスク以降）。childrenIDs / messages を nil で初期化せず空スライスで初期化（getter が常に非nilを返すように）。Node は Session を import しない | _Leverage: タスク2の Message, タスク3の errors.go_ | _Requirements: 1.1, 1.2, 1.3, 1.4, 1.5_ | Success: 全テスト PASS、コピー保証テストでエイリアシングが検出されないこと。log-implementation で記録、tasks.md 更新_

- [x] 6. Node の編集 API: Rename
  - File: `internal/domain/node.go`（追記）, `internal/domain/node_test.go`（追記）
  - `Node.Rename(newTitle string) error` を実装。空・空白のみは `ErrInvalidTitle` を返し title を変更しない
  - Purpose: ノードのタイトル変更を安全に行えるようにする
  - _Leverage: タスク5の Node, タスク3の errors.go_
  - _Requirements: 4.1, 4.2_
  - _Test cases:_
    - `Rename("new")` → title が "new" に更新、戻り値 nil
    - `Rename("")` → `errors.Is(err, ErrInvalidTitle)` かつ title 不変
    - `Rename("   ")` → `errors.Is(err, ErrInvalidTitle)` かつ title 不変
    - `Rename("  trimmed  ")` → 仕様確認: trim するか? **採用方針: trim せずそのまま保存**（trim は表示層の責務）。空白を含む有効な文字列はそのまま受け入れる
  - _Prompt: Implement the task for spec domain-model, first run spec-workflow-guide to get the workflow guide then implement the task: Role: ドメイン編集APIを設計する Go 開発者 | Task: Test cases を Red→Green→Refactor で消化し Node.Rename を実装。バリデーションは「trim 後の長さが 0 ならエラー」、保存する title 自体は trim しない（表示層の責務） | Restrictions: タスク5で確立した不変性ルール（フィールドは非公開、getter コピー）を破らない。Rename は失敗時に必ず元の値を保つ | _Leverage: タスク5の Node, タスク3の ErrInvalidTitle_ | _Requirements: 4.1, 4.2_ | Success: 全テスト PASS、Rename 失敗時の状態不変性が確認される。log-implementation で記録、tasks.md 更新_

- [x] 7. Node の編集 API: SetMemo / SetSummary
  - File: `internal/domain/node.go`（追記）, `internal/domain/node_test.go`（追記）
  - `Node.SetMemo(text string)`, `Node.SetSummary(text string)` を実装。バリデーションなし、空文字列も許可
  - Purpose: ユーザーメモと AI 要約を上書きできるようにする
  - _Leverage: タスク5の Node_
  - _Requirements: 4.3, 4.4_
  - _Test cases:_
    - `SetMemo("優先")` → Memo() が "優先"
    - `SetMemo("")` → Memo() が ""（既存値を空でクリア可能）
    - `SetSummary("要約")` → Summary() が "要約"
    - `SetSummary("")` → Summary() が ""
    - 改行や Unicode を含む文字列もそのまま保存される
  - _Prompt: Implement the task for spec domain-model, first run spec-workflow-guide to get the workflow guide then implement the task: Role: ドメイン編集APIを設計する Go 開発者 | Task: Test cases を Red→Green→Refactor で消化し SetMemo / SetSummary を実装。両者ともシグネチャは `func (n *Node) SetXxx(text string)`（戻り値なし、バリデーションなし） | Restrictions: バリデーションを入れない（要件 4.3, 4.4 に従う）。これらは将来的に長文を保持する可能性があるが、長さ制限などはドメインの責務にしない | _Leverage: タスク5の Node_ | _Requirements: 4.3, 4.4_ | Success: 全テスト PASS。log-implementation で記録、tasks.md 更新_

- [x] 8. Node の編集 API: AppendMessage
  - File: `internal/domain/node.go`（追記）, `internal/domain/node_test.go`（追記）
  - `Node.AppendMessage(role Role, content string) error` を実装。role 不正なら `ErrInvalidRole` を返し messages 不変
  - Purpose: 会話ターンをノードに追記できるようにする
  - _Leverage: タスク2の Role/NewMessage, タスク5の Node_
  - _Requirements: 4.5, 4.6_
  - _Test cases:_
    - `AppendMessage(RoleUser, "hi")` 成功 → Messages() の長さ 1、内容一致
    - `AppendMessage(RoleAssistant, "hello")` を続けて呼ぶ → 長さ 2、順序保持
    - `AppendMessage(Role("system"), "x")` → `errors.Is(err, ErrInvalidRole)` かつ messages 不変
    - 100 件追加しても順序が保持される（軽量な順序保証テスト）
    - 空 content (`""`) は成功する
  - _Prompt: Implement the task for spec domain-model, first run spec-workflow-guide to get the workflow guide then implement the task: Role: ドメイン編集APIを設計する Go 開発者 | Task: Test cases を Red→Green→Refactor で消化し AppendMessage を実装。内部で NewMessage を使ってバリデーションを委譲する | Restrictions: 失敗時に messages を変更しない（事前バリデーション）。NewMessage を再実装せず再利用する | _Leverage: タスク2の NewMessage, タスク3の ErrInvalidRole_ | _Requirements: 4.5, 4.6_ | Success: 全テスト PASS、失敗時の messages 不変性が確認される。log-implementation で記録、tasks.md 更新_

- [x] 9. Session の生成と基本 API: NewSession / Title / SetTitle / Root / CurrentNode
  - File: `internal/domain/session.go`, `internal/domain/session_test.go`
  - `Session` 構造体（全フィールド非公開）を定義
  - `NewSession(rootTitle string, opts ...Option) (*Session, error)` を実装。デフォルトIDジェネレータでルートノード（ID=1, parentID=0）を1つ生成し、currentID をルートに設定
  - `Title()`, `SetTitle(newTitle) error`, `Root() *Node`, `CurrentNode() *Node` を実装。SetTitle はルートノードのタイトルも同期更新
  - Purpose: 集約ルートとしての Session の最低限のライフサイクルを確立する
  - _Leverage: タスク4の Options, タスク5-8の Node_
  - _Requirements: 6.1, 6.3, 6.5_
  - _Test cases:_
    - `NewSession("test")` 成功 → Title() == "test", Root().ID() == 1, Root().ParentID() == 0, CurrentNode() == Root()
    - `NewSession("")` → `errors.Is(err, ErrInvalidTitle)` （ルートノード生成時のエラーが伝播）
    - `WithClock` / `WithIDGenerator` の Option がルートノードに反映される（CreatedAt と ID が制御可能）
    - `SetTitle("new")` → Title() と Root().Title() が両方 "new" に
    - `SetTitle("")` → `errors.Is(err, ErrInvalidTitle)`、両者の Title 不変
    - 同一 Session に対して NewSession を複数回呼ばずに利用できる（独立性）
  - _Prompt: Implement the task for spec domain-model, first run spec-workflow-guide to get the workflow guide then implement the task: Role: Go の集約ルート設計に長けたドメイン開発者 | Task: Test cases を Red→Green→Refactor で消化し Session の生成・基本 API を実装。design.md の Session 内部表現に従い nodes map で Node を所有する | Restrictions: ツリー操作（Dive/Branch等）はまだ実装しない。SetTitle はアトミック（バリデーション失敗時に Session.title も Root のタイトルも変えない）。currentID と rootID は NodeID 型で保持 | _Leverage: タスク4の Options, タスク5-8の Node, design.md の Session 仕様_ | _Requirements: 6.1, 6.3, 6.5_ | Success: 全テスト PASS、Title 同期と SetTitle のアトミック性が確認される。log-implementation で記録、tasks.md 更新_

- [x] 10. Session 検索 API: FindByID / FindByTitle
  - File: `internal/domain/session.go`（追記）, `internal/domain/session_test.go`（追記）
  - `FindByID(id NodeID) (*Node, error)` を実装。未発見時は `&NotFoundError{Query: fmt.Sprintf("id=%d", id)}` を返す
  - `FindByTitle(title string) []*Node` を実装。一致なしは空スライス、複数一致もそのまま返す（呼び出し側で判定）
  - Purpose: ID とタイトルでの検索 API を確立し、後続の移動・削除タスクの基礎にする
  - _Leverage: タスク9の Session, タスク3の NotFoundError_
  - _Requirements: 6.6_
  - _Test cases:_
    - `FindByID(1)` → ルートノードが返る（NewSession 後）
    - `FindByID(99)` → `errors.Is(err, ErrNotFound)`、Suggestions は空でよい
    - `FindByTitle("root")` → ルートノードを含む長さ1のスライス
    - `FindByTitle("nonexistent")` → 空スライス、エラーなし
    - （ノードが2件以上ある状況の検証は Dive/Branch 実装後の追加テストで行う）
  - _Prompt: Implement the task for spec domain-model, first run spec-workflow-guide to get the workflow guide then implement the task: Role: Go の検索 API 設計者 | Task: Test cases を Red→Green→Refactor で消化し FindByID / FindByTitle を実装。FindByID は nodes map から O(1) で取得、FindByTitle は線形走査で O(N) | Restrictions: FindByTitle はエラーを返さない（戻り値は []*Node のみ）。NotFoundError の Suggestions はこのタスクでは空でよく、GoToTitle 実装時に補完する | _Leverage: タスク9の Session.nodes, タスク3の NotFoundError_ | _Requirements: 6.6_ | Success: 全テスト PASS。log-implementation で記録、tasks.md 更新_

- [x] 11. ツリー構築 API: Session.Dive
  - File: `internal/domain/session.go`（追記）, `internal/domain/session_test.go`（追記）
  - `Dive(title string) (*Node, error)` を実装: 現在ノードを親とする子を生成し、親の childrenIDs に末尾追加、currentID を子に更新
  - 失敗時（title 不正）は何も変更しない
  - Purpose: 知識ツリーを掘り下げる中核操作を提供する
  - _Leverage: タスク9-10の Session, タスク5-8の Node_
  - _Requirements: 2.1, 2.4, 2.5, 6.2, 6.4_
  - _Test cases:_
    - ルートで `Dive("子1")` 成功 → CurrentNode().Title() == "子1", Parent.ChildrenIDs() の末尾に新ID
    - 連続 `Dive("孫1")` → "子1" の子として作成、currentNode が孫
    - `Dive("")` → `ErrInvalidTitle`、現在ノード・ツリー不変
    - 同じ親に複数 Dive → ChildrenIDs の順序が呼び出し順と一致
    - 新 Node の ID が Session 内で一意
    - 双方向整合性: 子の ParentID == 親の ID、親の ChildrenIDs に子の ID が含まれる
  - _Prompt: Implement the task for spec domain-model, first run spec-workflow-guide to get the workflow guide then implement the task: Role: ドメインのツリー操作を設計する Go 開発者 | Task: Test cases を Red→Green→Refactor で消化し Session.Dive を実装。新ノード生成 → 親の childrenIDs 追加 → currentID 更新 の順序で行い、各ステップ前にバリデーション完了 | Restrictions: タイトル不正時は newNode 段階でエラーになるため、その時点でリターンし Session 状態は不変。childrenIDs への追加は親 Node の内部メソッド経由（Node に append 用の小さな内部メソッドを追加してよい）か、Session が直接 Node の内部フィールドを操作する設計のどちらか選択。**採用方針**: Node に `appendChild(NodeID)` package-private メソッドを追加し、テストでも検証 | _Leverage: タスク5-8の Node, タスク9-10の Session_ | _Requirements: 2.1, 2.4, 2.5, 6.2, 6.4_ | Success: 全テスト PASS、双方向整合性確認テストが PASS。log-implementation で記録、tasks.md 更新_

- [x] 12. ツリー構築 API: Session.Branch
  - File: `internal/domain/session.go`（追記）, `internal/domain/session_test.go`（追記）
  - `Branch(title string) (*Node, error)` を実装: 現在ノードと同じ親を持つ兄弟を生成し、親の childrenIDs に末尾追加、currentID を新兄弟に更新。ルートで呼ぶと `ErrRootForbidden`
  - Purpose: 同階層への横展開操作を提供する
  - _Leverage: タスク11の Dive 実装, タスク3の ErrRootForbidden_
  - _Requirements: 2.2, 2.3, 2.4, 2.5_
  - _Test cases:_
    - ルートで `Branch("x")` → `errors.Is(err, ErrRootForbidden)`、ツリー不変
    - `Dive("子1")` 後 `Branch("子2")` → "子2" がルートの2番目の子、currentNode == "子2"
    - 連続 Branch で兄弟が順序通り並ぶ
    - `Branch("")` → `ErrInvalidTitle`、ツリー不変
    - 双方向整合性: 兄弟の ParentID == 元親の ID、元親の ChildrenIDs に新兄弟の ID
  - _Prompt: Implement the task for spec domain-model, first run spec-workflow-guide to get the workflow guide then implement the task: Role: ドメインのツリー操作を設計する Go 開発者 | Task: Test cases を Red→Green→Refactor で消化し Session.Branch を実装。Dive と内部処理が似るため、共通の内部ヘルパー `addNode(parentID, title) (*Node, error)` を抽出してよい（Refactor フェーズで実施） | Restrictions: ルート判定は currentNode.IsRoot() を使う。失敗時の状態不変性を厳守 | _Leverage: タスク11の Dive, タスク3の ErrRootForbidden_ | _Requirements: 2.2, 2.3, 2.4, 2.5_ | Success: 全テスト PASS、Dive との重複が抽出されコードが整理されている。log-implementation で記録、tasks.md 更新_

- [x] 13. 移動 API: Session.Up / GoToRoot
  - File: `internal/domain/session.go`（追記）, `internal/domain/session_test.go`（追記）
  - `Up() error` を実装: currentID を親に変更。ルートでの呼び出しは `ErrAlreadyAtRoot`
  - `GoToRoot()` を実装（戻り値なし）: currentID をルートに変更
  - Purpose: 直前の階層と最上位への素早い移動を提供する
  - _Leverage: タスク9-12の Session_
  - _Requirements: 3.1, 3.2, 3.3_
  - _Test cases:_
    - ルートで `Up()` → `errors.Is(err, ErrAlreadyAtRoot)`、currentID 不変
    - Dive 後 `Up()` → currentNode がルートに
    - 2階層 Dive 後 `Up()` 1回 → 親（中間）に、もう1回 `Up()` でルート
    - 任意位置から `GoToRoot()` → currentNode == Root()
    - ルートで `GoToRoot()` → 何も変わらず動作する（冪等）
  - _Prompt: Implement the task for spec domain-model, first run spec-workflow-guide to get the workflow guide then implement the task: Role: Go のドメイン移動 API 設計者 | Task: Test cases を Red→Green→Refactor で消化し Up と GoToRoot を実装。Up はルート判定、GoToRoot は単純代入 | Restrictions: GoToRoot は戻り値なし（要件 3.3 に従う）。Up はルート時に状態を変えない | _Leverage: タスク9の Session, タスク3の ErrAlreadyAtRoot_ | _Requirements: 3.1, 3.2, 3.3_ | Success: 全テスト PASS。log-implementation で記録、tasks.md 更新_

- [x] 14. 移動 API: Session.GoToID
  - File: `internal/domain/session.go`（追記）, `internal/domain/session_test.go`（追記）
  - `GoToID(id NodeID) error` を実装: ID 厳密一致のみ、未発見は `&NotFoundError{Query: "id=N"}`
  - Purpose: 一意な ID による確定移動を提供する
  - _Leverage: タスク10の FindByID_
  - _Requirements: 3.4, 3.7_
  - _Test cases:_
    - `GoToID(1)` でルートに移動成功
    - Dive 後 `GoToID(2)` で子に移動成功
    - `GoToID(99)` → `errors.Is(err, ErrNotFound)`、currentID 不変
    - `GoToID(0)` → `errors.Is(err, ErrNotFound)`（0 は sentinel で実ノードに使わない）
  - _Prompt: Implement the task for spec domain-model, first run spec-workflow-guide to get the workflow guide then implement the task: Role: Go のドメイン移動 API 設計者 | Task: Test cases を Red→Green→Refactor で消化し GoToID を実装。FindByID を内部で利用 | Restrictions: タイトル検索は一切行わない（GoToTitle と分離）。失敗時に currentID 不変 | _Leverage: タスク10の FindByID_ | _Requirements: 3.4, 3.7_ | Success: 全テスト PASS。log-implementation で記録、tasks.md 更新_

- [x] 15. 移動 API: Session.GoToTitle（NotFound / Ambiguous 含む）
  - File: `internal/domain/session.go`（追記）, `internal/domain/session_test.go`（追記）
  - `GoToTitle(title string) error` を実装:
    - 一致1件 → 移動成功
    - 一致0件 → `&NotFoundError{Query: title, Suggestions: 候補3件以内}`（候補は全ノードのタイトルから抽出）
    - 一致2件以上 → `&AmbiguousError{Title: title, CandidateIDs: [...]}`
  - Purpose: ユーザーがタイトル文字列で直感的に移動できるようにする
  - _Leverage: タスク10の FindByTitle, タスク3の NotFoundError / AmbiguousError_
  - _Requirements: 3.4, 3.5, 3.6_
  - _Test cases:_
    - 単一一致で移動成功
    - 0件 → `errors.Is(err, ErrNotFound)`、Suggestions が最大3件入っている（あれば）、currentID 不変
    - 2件 → `errors.Is(err, ErrAmbiguous)`、CandidateIDs に2つの ID が含まれる
    - Suggestions の選定アルゴリズムは「全タイトルの先頭3件」で OK（高度な類似度マッチは別タスク化候補）
    - currentID 不変が全エラーケースで保証される
  - _Prompt: Implement the task for spec domain-model, first run spec-workflow-guide to get the workflow guide then implement the task: Role: Go のドメイン移動 API 設計者 | Task: Test cases を Red→Green→Refactor で消化し GoToTitle を実装。Suggestions は単純に Walk で集めた最初3件で十分（将来 Levenshtein 等への置換を想定し関数を切り出す） | Restrictions: タイトル一致判定は完全一致（部分一致や case-insensitive はサポートしない）。失敗時 currentID 不変 | _Leverage: タスク10の FindByTitle, タスク3のラップエラー_ | _Requirements: 3.4, 3.5, 3.6_ | Success: 全テスト PASS、Suggestions / CandidateIDs が期待通り。log-implementation で記録、tasks.md 更新_

- [x] 16. 削除 API: Session.Delete（子の繰り上げ）
  - File: `internal/domain/session.go`（追記）, `internal/domain/session_test.go`（追記）
  - `Delete(id NodeID) error` を実装:
    - 対象が存在しない → `ErrNotFound`
    - 対象がルート → `ErrRootForbidden`
    - 対象に子があれば、子の parentID を「対象の親」に書き換え、対象の親の childrenIDs から対象を除外しつつ末尾に子IDを追加
    - 対象を `nodes` から削除
    - currentID が削除対象ID なら親に移動
  - Purpose: 子を保持しつつ親に繰り上げる安全な削除を提供する
  - _Leverage: タスク9-15の Session, タスク3の ErrNotFound / ErrRootForbidden_
  - _Requirements: 5.1, 5.2, 5.4, 5.5, 5.7, 6.4_
  - _Test cases:_
    - ルート削除 → `errors.Is(err, ErrRootForbidden)`、ツリー不変
    - 存在しないID削除 → `errors.Is(err, ErrNotFound)`
    - 子なしノード削除 → 親の childrenIDs から除外、nodes から消滅
    - 子ありノード削除 → 子の parentID が祖父に、祖父の childrenIDs に子が末尾追加、対象が nodes から消滅
    - 削除順序の検証: 親の元 childrenIDs が `[A, target, B]`、target に子 `[X, Y]` の場合、削除後の親 childrenIDs は `[A, B, X, Y]`
    - currentNode が削除対象 → currentID が親に移動
    - 双方向整合性: 削除後の全ノードで parentID と childrenIDs が一致
  - _Prompt: Implement the task for spec domain-model, first run spec-workflow-guide to get the workflow guide then implement the task: Role: ツリー削除アルゴリズムを慎重に設計する Go 開発者 | Task: Test cases を Red→Green→Refactor で消化し Delete を実装。**事前バリデーション完了 → 状態変更**の2段構成を厳守し、変更フェーズではエラーを返さない | Restrictions: 削除順序は要件 5.1 通り（対象を除外してから子を末尾追加）。current 移動はテスト全項目で検証。Node の内部メソッドが必要なら追加（appendChild と対になる removeChild など）し、これらも単体でテスト可能にする | _Leverage: タスク9-15の Session, タスク5-8の Node_ | _Requirements: 5.1, 5.2, 5.4, 5.5, 5.7, 6.4_ | Success: 全テスト PASS、双方向整合性が削除後も保たれる。log-implementation で記録、tasks.md 更新_

- [x] 17. 削除 API: Session.DeleteRecursive（サブツリー全削除）
  - File: `internal/domain/session.go`（追記）, `internal/domain/session_test.go`（追記）
  - `DeleteRecursive(id NodeID) error` を実装:
    - 対象が存在しない → `ErrNotFound`
    - 対象がルート → `ErrRootForbidden`
    - 対象とその全子孫を nodes から削除、対象の親の childrenIDs から対象を除外
    - currentID が削除されるサブツリーに含まれるなら、削除されない最も近い祖先に移動
  - Purpose: サブツリー一括削除を安全に提供する
  - _Leverage: タスク16の Delete, タスク3のエラー_
  - _Requirements: 5.3, 5.4, 5.6, 5.7_
  - _Test cases:_
    - ルートで → `errors.Is(err, ErrRootForbidden)`
    - 存在しないID → `errors.Is(err, ErrNotFound)`
    - 単一ノード（子なし）で実行 → Delete と同じ結果
    - 深さ3のサブツリーを全削除 → サブツリー内のノード全てが nodes から消える、親の childrenIDs から対象が除外される
    - currentNode が削除サブツリー内（深い位置） → currentID が削除サブツリーの親に移動
    - currentNode が削除サブツリー外 → currentID 不変
    - 双方向整合性が削除後も保たれる
  - _Prompt: Implement the task for spec domain-model, first run spec-workflow-guide to get the workflow guide then implement the task: Role: ツリーアルゴリズムに精通した Go 開発者 | Task: Test cases を Red→Green→Refactor で消化し DeleteRecursive を実装。子孫収集はループ（BFS or DFS）で行い再帰スタックを避ける（Non-Functional / Performance 要件） | Restrictions: 事前に削除対象 ID 集合を確定させてから一括削除（変更フェーズでエラーを出さない）。current 移動ロジックは Delete と共通化可能なら抽出 | _Leverage: タスク16の Delete, design.md の Performance 要件_ | _Requirements: 5.3, 5.4, 5.6, 5.7_ | Success: 全テスト PASS、深いツリーでもスタックオーバーフローなし。log-implementation で記録、tasks.md 更新_

- [x] 18. 走査 API: Session.Walk / Children / Path
  - File: `internal/domain/session.go`（追記）, `internal/domain/session_test.go`（追記）
  - `Walk(visit func(*Node) error) error` を実装: ルートから DFS pre-order、visit がエラー返したら即時中断
  - `Children(id NodeID) ([]*Node, error)` を実装: childrenIDs を解決して順序保持で返す
  - `Path(id NodeID) ([]*Node, error)` を実装: ルート→対象ノードの祖先列を順序通り返す
  - Purpose: 上位レイヤがツリーを読み取り走査するための API を提供する
  - _Leverage: タスク9-17の Session_
  - _Requirements: 7.1, 7.2, 7.3, 7.4_
  - _Test cases:_
    - 1ノード（ルートのみ）で Walk → 1回呼ばれる
    - 深さ2、幅2のツリーで Walk → pre-order で7ノード訪問、順序検証
    - Walk で visit がエラー返却 → 即座に伝播、以降の visit は呼ばれない
    - `Children(rootID)` → 直接の子のみ、順序保持
    - `Children(99)` → `errors.Is(err, ErrNotFound)`
    - `Children(leafID)` → 空スライス、エラーなし
    - `Path(rootID)` → ルート1件のみ
    - `Path(deepNodeID)` → ルートから対象まで順序通り
    - `Path(99)` → `errors.Is(err, ErrNotFound)`
    - 走査はループ実装（再帰なし）でスタック安全
  - _Prompt: Implement the task for spec domain-model, first run spec-workflow-guide to get the workflow guide then implement the task: Role: Go のツリー走査アルゴリズム設計者 | Task: Test cases を Red→Green→Refactor で消化し Walk / Children / Path を実装。Walk は明示的なスタック（slice）で DFS pre-order を実装、再帰禁止 | Restrictions: 戻り値のスライスは外部から変更されても Session 内部に影響しないようコピーを返す。Walk のエラー伝播はテストで明示確認 | _Leverage: タスク9-17の Session, design.md の Performance 要件_ | _Requirements: 7.1, 7.2, 7.3, 7.4_ | Success: 全テスト PASS、走査順序が pre-order で正しい。log-implementation で記録、tasks.md 更新_

- [x] 19. 整合性プロパティテストとカバレッジ仕上げ
  - File: `internal/domain/integrity_test.go`, `internal/domain/doc.go`（追記）
  - クロスカッティングな整合性プロパティを検証するテストを追加:
    - 任意の Dive/Branch/Delete/DeleteRecursive 操作列の後、`Walk` で訪問するノード数 == `len(internalNodes)`
    - 全ノード（ルート除く）について、親の childrenIDs に自身の ID が含まれる
    - 全ノードについて、childrenIDs に列挙されている ID は実在し、かつ親IDが自身を指す
  - `doc.go` を拡充し、パッケージの利用例（NewSession → Dive → SetMemo → Walk）を godoc コメントに記述
  - `go test -cover ./internal/domain/...` でラインカバレッジ 90% 以上を確認、未到達なら追加テスト
  - Purpose: 仕様全体のクロスカッティング保証と、後続の隣接 spec 開発者が読みやすい状態を整える
  - _Leverage: 全タスク 1-18 の実装_
  - _Requirements: 6.4, Non-Functional 全般_
  - _Test cases:_
    - 整合性テスト1: 100回の Dive/Branch ランダム操作後、双方向整合性チェッカーが PASS
    - 整合性テスト2: 50回の Delete/DeleteRecursive 操作後、双方向整合性が PASS
    - カバレッジ確認: `go test -cover` で domain パッケージが 90% 以上
    - godoc 例が `go doc github.com/issy20/veer/internal/domain` で表示される
  - _Prompt: Implement the task for spec domain-model, first run spec-workflow-guide to get the workflow guide then implement the task: Role: Go パッケージの品質保証担当 | Task: 整合性プロパティテストを追加し、godoc を整備し、カバレッジ目標 90% を達成する。整合性チェッカーは内部用ヘルパー関数として `integrity_test.go` に書き、Session の状態を検証する | Restrictions: テスト中で `Session` の非公開フィールドに直接触る必要がある場合、`internal/domain` パッケージ内で書くため触れる。プロパティテストはランダムシードを固定（決定的に再現可能）にする。godoc に外部依存（fmt 以外の標準ライブラリ）を増やさない | _Leverage: タスク 1-18 の全実装_ | _Requirements: 6.4, Non-Functional 全般_ | Success: 整合性テスト PASS、カバレッジ 90% 以上、`go doc` で利用例が確認できる。log-implementation で記録、tasks.md を `[x]` に更新（最終タスク）_
