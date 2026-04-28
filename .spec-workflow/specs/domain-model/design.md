# Design Document — domain-model

## Overview

Veer CLI の中核データモデルである **知識ツリー** を、Goの内部パッケージ `internal/domain` として実装する。本パッケージは標準ライブラリ以外への依存を持たず、ファイルI/O・HTTP・TUI から完全に独立する。集約ルートとなる `Session` 型がツリー全体の整合性（ID一意性・親子双方向整合）を保証し、`Node` 型は自身の属性管理に責任を持つ。

外部依存（時刻取得・ID採番）は **Functional Options パターン** で注入可能とし、TDD で決定的にテストできる構造とする。すべての公開APIは型付きエラー（`errors.Is` 判定可能）を返す。

## Steering Document Alignment

### Technical Standards (tech.md)

steering ドキュメント未作成のため、`SPECIFICATION.md` および Go コミュニティ標準に準拠する:

- **Effective Go / Go Code Review Comments** に従う命名・パッケージング
- **標準 `testing` パッケージ + `testify/assert`** によるテーブル駆動テスト（`SPECIFICATION.md` の Testing 節準拠）
- エラーは `errors.New` / `fmt.Errorf("...: %w", err)` でラップし `errors.Is` 判定を可能にする

### Project Structure (structure.md)

steering ドキュメント未作成のため、`SPECIFICATION.md` の「Go Projects Architecture」節（Clean Architecture）に準拠:

```
veer/
├── main.go                      # CLI エントリポイント（既存）
├── go.mod                       # モジュール定義（既存）
└── internal/
    └── domain/                  # 本 spec のスコープ
        ├── doc.go               # パッケージドキュメント
        ├── errors.go            # 型付きエラー
        ├── message.go           # Message / Role
        ├── node.go              # Node 型とそのメソッド
        ├── session.go           # Session 型とそのメソッド
        ├── options.go           # Functional Options（Clock / IDGen）
        ├── errors_test.go
        ├── message_test.go
        ├── node_test.go
        └── session_test.go
```

## Code Reuse Analysis

### Existing Components to Leverage

- **Go 標準ライブラリ `time`**: `time.Time` を `Node.CreatedAt` に使用、`time.Now().UTC()` をデフォルトの Clock 実装とする
- **Go 標準ライブラリ `errors`**: sentinel エラー定義と `errors.Is` 判定に使用
- **`SPECIFICATION.md` の「ノードの情報構造」JSON 例**: `Node` 型のフィールド設計の正準とする（id/title/createdAt/summary/memo/messages/parentId/children）

### Integration Points

- **後続 spec `persistence`**: `Session` および `Node` の状態を JSON シリアライズ可能にする（タグ付け）。本 spec ではタグのみ定義し、I/O は実装しない
- **後続 spec `provider-abstraction`**: AI 側へ送る system prompt 構築のため、`Session.Walk`・`Session.Path`・`Node.Summary` を読み取り API として提供
- **後続 spec `tui` / `cli-commands`**: ユーザー操作を Session のメソッド呼び出しに翻訳する。本 spec のメソッド名は SPECIFICATION.md のテキストコマンドと1対1対応させる

## Architecture

集約ルート `Session` が全ノードを所有し、親子関係はノードに格納された `parentID` と `children []NodeID` の双方向参照で表現する。ポインタ循環を避けるため、ノード間参照は **ID 経由** とし、`Session.nodes map[NodeID]*Node` で一元管理する。

### Modular Design Principles

- **Single File Responsibility**:
  - `node.go` — `Node` 構造体とその属性編集メソッド（Rename / SetMemo / SetSummary / AppendMessage）
  - `session.go` — `Session` 構造体とツリー操作（Dive / Branch / Up / Root / Goto / Delete / Walk 等）
  - `message.go` — `Message` 構造体と `Role` 型およびそのバリデーション
  - `errors.go` — sentinel エラー定義
  - `options.go` — `Option` 関数型と `WithClock` / `WithIDGenerator` 等
- **Component Isolation**: Node は Session を知らない（依存方向は Session → Node の片方向）
- **Service Layer Separation**: 本パッケージは「ドメイン層」のみ。Repository / Provider 等のインフラ層インターフェース定義も本 spec ではしない（後続 spec で隣接パッケージに置く）
- **Utility Modularity**: 走査ロジック（Walk / Path / Children）は Session メソッドとして提供し、外部ユーティリティ化しない

### 依存関係図

```mermaid
graph TD
    Session[Session 集約ルート]
    Node[Node]
    Message[Message]
    Errors[errors.go: 型付きエラー]
    Options[options.go: Clock/IDGen]

    Session -->|owns map| Node
    Node -->|contains| Message
    Session -.->|returns| Errors
    Node -.->|returns| Errors
    Message -.->|returns| Errors
    Session -->|injected via Option| Options

    Persistence["[future] persistence"] -.->|reads/writes| Session
    Provider["[future] provider"] -.->|reads tree| Session
    CLI["[future] cli/tui"] -->|invokes methods| Session

    style Session fill:#e3f2fd
    style Node fill:#e3f2fd
    style Message fill:#e3f2fd
    style Errors fill:#e3f2fd
    style Options fill:#e3f2fd
    style Persistence fill:#f5f5f5,stroke-dasharray: 5 5
    style Provider fill:#f5f5f5,stroke-dasharray: 5 5
    style CLI fill:#f5f5f5,stroke-dasharray: 5 5
```

## Components and Interfaces

### Component 1: `Session`

- **Purpose**: 知識ツリーの集約ルート。全ノードを所有し、ID一意性・双方向整合性・現在ノード位置を管理する
- **Interfaces** (公開メソッド):
  ```go
  // 生成
  func NewSession(rootTitle string, opts ...Option) (*Session, error)

  // メタデータ
  func (s *Session) Title() string
  func (s *Session) SetTitle(newTitle string) error
  func (s *Session) Root() *Node
  func (s *Session) CurrentNode() *Node

  // ツリー構築
  func (s *Session) Dive(title string) (*Node, error)
  func (s *Session) Branch(title string) (*Node, error)

  // 移動
  func (s *Session) Up() error
  func (s *Session) GoToRoot()
  func (s *Session) GoToID(id NodeID) error
  func (s *Session) GoToTitle(title string) error

  // 検索
  func (s *Session) FindByID(id NodeID) (*Node, error)
  func (s *Session) FindByTitle(title string) []*Node

  // 削除
  func (s *Session) Delete(id NodeID) error           // 子を親に繰り上げ
  func (s *Session) DeleteRecursive(id NodeID) error  // サブツリーごと削除

  // 走査
  func (s *Session) Walk(visit func(n *Node) error) error
  func (s *Session) Children(id NodeID) ([]*Node, error)
  func (s *Session) Path(id NodeID) ([]*Node, error)
  ```
- **Dependencies**: `Node`, `Option`, `errors.go` の sentinel エラー
- **Reuses**: 標準 `time` パッケージ（注入される Clock 経由）

### Component 2: `Node`

- **Purpose**: ツリーの構成要素。自身の属性（タイトル・要約・メモ・会話ログ）の管理に責任を持つ。親子関係は ID で表現し、参照解決は Session 経由
- **Interfaces** (公開メソッド):
  ```go
  // 読み取り
  func (n *Node) ID() NodeID
  func (n *Node) Title() string
  func (n *Node) Summary() string
  func (n *Node) Memo() string
  func (n *Node) Messages() []Message       // コピーを返す（破壊防止）
  func (n *Node) ParentID() NodeID
  func (n *Node) ChildrenIDs() []NodeID     // コピーを返す
  func (n *Node) CreatedAt() time.Time
  func (n *Node) IsRoot() bool

  // 属性編集
  func (n *Node) Rename(newTitle string) error
  func (n *Node) SetMemo(text string)
  func (n *Node) SetSummary(text string)
  func (n *Node) AppendMessage(role Role, content string) error
  ```
- **Dependencies**: `Message`, `Role`, `errors.go`
- **Reuses**: 標準 `time` パッケージ

### Component 3: `Message` / `Role`

- **Purpose**: 会話ログの1ターンを表現する値オブジェクト
- **Interfaces**:
  ```go
  type Role string

  const (
      RoleUser      Role = "user"
      RoleAssistant Role = "assistant"
  )

  func (r Role) Valid() bool

  type Message struct {
      Role    Role
      Content string
  }

  func NewMessage(role Role, content string) (Message, error)
  ```
- **Dependencies**: `errors.go`
- **Reuses**: なし

### Component 4: `Option` (Functional Options)

- **Purpose**: テスト時に時刻と ID 生成を決定的に制御するための注入機構
- **Interfaces**:
  ```go
  type Option func(*sessionConfig)

  type Clock func() time.Time
  type IDGenerator func() NodeID

  func WithClock(c Clock) Option
  func WithIDGenerator(g IDGenerator) Option
  ```
- **Dependencies**: 標準 `time`
- **Reuses**: なし

### Component 5: `errors.go`

- **Purpose**: ドメイン層が返すエラーの sentinel 定義。`errors.Is` で型判定可能にする
- **Interfaces**:
  ```go
  var (
      ErrInvalidTitle    = errors.New("domain: title must not be empty")
      ErrInvalidRole     = errors.New("domain: invalid message role")
      ErrNotFound        = errors.New("domain: node not found")
      ErrAmbiguous       = errors.New("domain: title is ambiguous")
      ErrRootForbidden   = errors.New("domain: operation not allowed on root")
      ErrAlreadyAtRoot   = errors.New("domain: already at root")
  )

  // 詳細情報を持つラップ型（候補リスト等）
  type NotFoundError struct {
      Query       string    // 検索文字列（タイトル or ID）
      Suggestions []string  // 近いタイトル候補
  }
  func (e *NotFoundError) Error() string
  func (e *NotFoundError) Unwrap() error  // → ErrNotFound

  type AmbiguousError struct {
      Title       string
      CandidateIDs []NodeID
  }
  func (e *AmbiguousError) Error() string
  func (e *AmbiguousError) Unwrap() error  // → ErrAmbiguous
  ```

## Data Models

### NodeID

```go
type NodeID int  // 0 = parent of root (sentinel)、1 以上が有効な ID
```

ルートノードは ID = 1、`parentID = 0` を予約値として使う。`0` は「親なし」の意味を持つ sentinel。

### Node (内部表現)

```go
type Node struct {
    id         NodeID
    title      string
    summary    string
    memo       string
    messages   []Message
    parentID   NodeID
    childrenIDs []NodeID
    createdAt  time.Time
}
```

JSON シリアライズタグは本 spec では付与しない（`persistence` spec のスコープ）。フィールドはすべて非公開とし、公開メソッド経由でのみアクセス。

### Session (内部表現)

```go
type Session struct {
    title    string                // root.title と同期される
    rootID   NodeID
    currentID NodeID
    nodes    map[NodeID]*Node
    config   sessionConfig
}

type sessionConfig struct {
    clock Clock
    idGen IDGenerator
}
```

`nodes` マップで O(1) ID 検索を実現。デフォルトの `idGen` は `1` から始まる単調増加カウンタを返すクロージャ。

### Message

```go
type Message struct {
    Role    Role
    Content string
}
```

## Error Handling

### Error Scenarios

1. **空タイトルでのノード生成 / リネーム**
   - **Handling**: `ErrInvalidTitle` を即座に返し、状態を変更しない（trim 後の長さ 0 もエラー）
   - **User Impact**: CLI 層が「タイトルを入力してください」と表示

2. **存在しない ID への `GoToID` / `Delete` / `FindByID`**
   - **Handling**: `&NotFoundError{Query: "id=5"}` を返す（`errors.Is(err, ErrNotFound)` で判定可能）
   - **User Impact**: CLI 層が「指定された ID は見つかりませんでした」と表示

3. **存在しないタイトルへの `GoToTitle`**
   - **Handling**: `&NotFoundError{Query: title, Suggestions: 候補3件}` を返す
   - **User Impact**: SPECIFICATION.md の例通り「候補: 線形回帰・決定木・クラスタリング」

4. **同名ノード複数存在時の `GoToTitle`**
   - **Handling**: `&AmbiguousError{Title: title, CandidateIDs: [...]}` を返す
   - **User Impact**: CLI 層が「複数候補あり: ID指定してください」と表示

5. **ルートでの `Up()` 実行**
   - **Handling**: `ErrAlreadyAtRoot` を返し、状態を変更しない
   - **User Impact**: CLI 層が「すでにルートです」と表示

6. **ルートでの `Branch` / `Delete` / `DeleteRecursive`**
   - **Handling**: `ErrRootForbidden` を返す
   - **User Impact**: SPECIFICATION.md 通り「ルートノードは削除できません」

7. **不正な Role での `AppendMessage`**
   - **Handling**: `ErrInvalidRole` を返し、メッセージを追加しない
   - **User Impact**: 内部バグの兆候。上位レイヤでログ出力

### アトミック性の保証

すべての状態変更メソッドは「事前バリデーション → 状態変更」の2段構成とし、変更途中で失敗するケースを排除する。複数フィールドの更新が必要な場合（例: `Delete` で親の `children` 更新と子の `parentID` 更新）は、変更前にバリデーションを完了させ、変更フェーズではエラーを返さない。

## Testing Strategy

### 開発手法: t_wada 流 TDD

実装前に **テストリスト** を作成し、リストから1つ選んで Red → Green → Refactor のサイクルを回す。テストリストは `tasks.md` の各タスクに紐付ける。

### Unit Testing

すべてのテストは外部依存ゼロ（ファイルI/O・ネットワーク・time.Now の直接利用なし）。

- **アプローチ**: テーブル駆動テスト + `testify/assert`
- **依存ライブラリ追加**:
  - `github.com/stretchr/testify` (v1.x)
- **決定的な ID / 時刻**:
  ```go
  // テストヘルパー
  func newTestSession(t *testing.T) *Session {
      t.Helper()
      var counter NodeID
      idGen := func() NodeID {
          counter++
          return counter
      }
      fixedTime := time.Date(2026, 1, 1, 0, 0, 0, 0, time.UTC)
      clock := func() time.Time { return fixedTime }
      s, err := NewSession("test", WithClock(clock), WithIDGenerator(idGen))
      require.NoError(t, err)
      return s
  }
  ```

### Key Test Cases (テストリストの種)

各 Requirement に対応する代表的なテスト観点を列挙（詳細は tasks.md で展開）:

- **Node**:
  - 空タイトルで生成 → `ErrInvalidTitle`
  - 空白のみ（`"   "`）で生成 → `ErrInvalidTitle`
  - 正常生成で全フィールド初期化済み
  - `AppendMessage` で role 不正 → `ErrInvalidRole` & messages 不変
- **Session**:
  - `NewSession` でルートが ID=1、currentNode=root、parentID=0
  - `Dive` 後、currentNode が新ノードに、親の childrenIDs に末尾追加
  - `Branch` をルートで実行 → `ErrRootForbidden`
  - `Up` をルートで実行 → `ErrAlreadyAtRoot`
  - `Delete` で子が親に繰り上がり、双方向整合性が保たれる
  - `DeleteRecursive` でサブツリー消滅 + 現在ノードが削除されたら最も近い祖先へ
  - `GoToTitle` で同名複数 → `AmbiguousError` & 候補 ID
  - `GoToTitle` で未発見 → `NotFoundError` & 候補
  - `Walk` が pre-order DFS で全ノード訪問
  - `Path` がルートから対象ノードまで順序通り
- **整合性プロパティテスト**（後続タスクで検討）:
  - 任意の操作列の後、`Walk` で訪問されるノード数 == `len(s.nodes)`
  - すべてのノード `n` について `s.nodes[n.parentID].childrenIDs` に `n.id` が含まれる（ルート除く）

### Integration Testing

本 spec では integration テストの対象なし（ドメイン層のみで完結。永続化との統合は `persistence` spec で実施）。

### End-to-End Testing

本 spec では E2E テスト対象なし（CLI / TUI が未実装のため）。

### カバレッジ目標

- ライン カバレッジ 90% 以上（`go test -cover ./internal/domain/...`）
- すべての公開メソッドの正常系・異常系を網羅
