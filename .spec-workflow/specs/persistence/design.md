# Design Document — persistence

## Overview

`domain.Session` を JSON 形式でファイルシステムに保存・復元する **Repository** を `internal/persistence` パッケージとして実装する。
すべての I/O は注入可能な `FS` インターフェース経由で行い、テストでは in-memory 実装で完結させる。
本 spec では、`domain` パッケージに **`Restore` API**（保存済みデータから `Session` を再構築するための新しい公開関数）を追加する小さな拡張を含める。これは persistence のためだけに必要な拡張であり、domain-model spec が `JSONシリアライズタグは本 spec では付与しない（persistence spec のスコープ）` と書いていた延長線上の作業として位置づける。

## Steering Document Alignment

### Technical Standards (tech.md)

steering ドキュメント未作成。`SPECIFICATION.md` および Go コミュニティ標準に準拠:

- `encoding/json` を使った JSON シリアライズ（タグで camelCase / snake_case を統一）
- `path/filepath` で OS 間のパス区切り差異を吸収
- アトミック書き込みパターン: 一時ファイル + `os.Rename`
- `testify/assert` + `testify/require` でテーブル駆動テスト

### Project Structure (structure.md)

steering ドキュメント未作成。`SPECIFICATION.md` の Clean Architecture に準拠:

```
veer/
└── internal/
    ├── domain/                    # 既存
    │   └── (既存ファイル + restore.go を追加)
    └── persistence/               # 本 spec のスコープ
        ├── doc.go
        ├── errors.go              # 型付きエラー
        ├── options.go             # Functional Options
        ├── paths.go               # パス組み立てヘルパ
        ├── id.go                  # SessionID 生成・検証
        ├── dto.go                 # JSON DTO + 変換
        ├── repository.go          # Repository インターフェース + 公開型
        ├── file_repository.go     # fileRepository 実装
        ├── cleanup.go             # Cleanup 戦略
        ├── *_test.go              # 各単体テスト
        └── fs/
            ├── fs.go              # FS インターフェース
            ├── os_fs.go           # 本番用 OS 実装
            ├── mem_fs.go          # テスト用 in-memory 実装
            └── *_test.go
```

## Code Reuse Analysis

### Existing Components to Leverage

- **`domain.Session` / `domain.Node`**: 永続化対象。getter API（`ID/Title/Summary/Memo/Messages/ParentID/ChildrenIDs/CreatedAt`）でメタデータと内部状態を抽出
- **`domain.WithClock` / `domain.WithIDGenerator`**: 復元時の Session 再構築で利用
- **`domain.RoleUser` / `domain.RoleAssistant`**: メッセージのロール判定
- **`domain.NodeID`**: 識別子型として再利用
- **標準ライブラリ**: `encoding/json`, `path/filepath`, `os`, `crypto/rand`, `time`, `errors`, `fmt`

### Integration Points

- **後続 spec `cli-commands`**: `Repository` インターフェース経由でセッションの保存・読み込み・削除を行う。本 spec では Repository を提供するのみ
- **後続 spec `tui`**: チャット入力ターン毎に `Repository.SaveSession` を呼んで突然終了に備える
- **後続 spec `provider-abstraction`**: 直接の依存はないが、AI 要約結果が `Node.SetSummary` 経由で更新された後の保存に Repository が使われる

### Domain Package Extension

本 spec で `internal/domain/restore.go` を追加する:

```go
// NodeSnapshot は永続化レイヤから Node を再構築するためのデータ。
type NodeSnapshot struct {
    ID          NodeID
    Title       string
    Summary     string
    Memo        string
    Messages    []Message
    ParentID    NodeID
    ChildrenIDs []NodeID
    CreatedAt   time.Time
}

// SessionSnapshot は永続化レイヤから Session を再構築するためのデータ。
type SessionSnapshot struct {
    Title     string
    RootID    NodeID
    CurrentID NodeID
    Nodes     []NodeSnapshot
}

// Restore はスナップショットから Session を再構築する。
// 双方向整合性チェックを行い、不整合があればエラーを返す。
// IDGenerator は「保存済み最大 NodeID + 1」から始まる単調増加カウンタとなる。
func Restore(snap SessionSnapshot, opts ...Option) (*Session, error)
```

**理由**: persistence は domain の内部状態にアクセスする必要があるが、フィールドは非公開。スナップショット型を介してデータを受け渡し、整合性検証を `domain` 側で行うのが最もカプセル化を破らない設計。

## Architecture

`Repository` は **インターフェース** として公開し、本番実装 `fileRepository` は非公開。`FS` 抽象により実 I/O / in-memory を切り替え可能。

### Modular Design Principles

- **Single File Responsibility**:
  - `dto.go` — JSON 構造体と Domain ↔ DTO 変換
  - `paths.go` — `<base>/sessions/<id>/session.json` 等のパス組み立て
  - `id.go` — SessionID 生成と妥当性検証
  - `file_repository.go` — Repository 公開メソッドの実装本体
  - `cleanup.go` — Cleanup ポリシー適用
- **Component Isolation**: `fs/` パッケージは domain にも persistence メイン層にも依存しない（標準ライブラリのみ）
- **Service Layer Separation**: 抽象 (`Repository`, `FS`) と実装 (`fileRepository`, `osFS`, `memFS`) を明確に分ける

### 依存関係図

```mermaid
graph TD
    Domain[internal/domain]
    Restore[domain/restore.go: Snapshot + Restore]
    Repo[persistence/repository.go: Repository interface]
    FileRepo[persistence/file_repository.go: fileRepository]
    DTO[persistence/dto.go: sessionDoc/nodeDoc + 変換]
    Cleanup[persistence/cleanup.go: Cleanup]
    Paths[persistence/paths.go]
    ID[persistence/id.go]
    Errors[persistence/errors.go]
    Options[persistence/options.go]
    FS[persistence/fs/fs.go: FS interface]
    OSFS[persistence/fs/os_fs.go]
    MemFS[persistence/fs/mem_fs.go]

    Domain --> Restore
    FileRepo --> Repo
    FileRepo --> DTO
    FileRepo --> Cleanup
    FileRepo --> Paths
    FileRepo --> ID
    FileRepo --> Errors
    FileRepo --> Options
    FileRepo --> FS
    DTO --> Domain
    DTO --> Restore
    OSFS --> FS
    MemFS --> FS

    CLI["[future] cli-commands"] -.->|uses| Repo
    TUI["[future] tui"] -.->|uses| Repo

    style Domain fill:#e8f5e8
    style Restore fill:#fff3e0
    style Repo fill:#e3f2fd
    style FileRepo fill:#e3f2fd
    style FS fill:#e3f2fd
    style CLI fill:#f5f5f5,stroke-dasharray: 5 5
    style TUI fill:#f5f5f5,stroke-dasharray: 5 5
```

## Components and Interfaces

### Component 1: `FS` インターフェース

- **Purpose**: ファイルシステム操作を抽象化し、本番 (`osFS`) とテスト (`memFS`) を差し替え可能にする
- **Interfaces**:
  ```go
  // パッケージ: internal/persistence/fs
  type FS interface {
      ReadFile(path string) ([]byte, error)
      WriteFile(path string, data []byte, perm os.FileMode) error
      Mkdir(path string, perm os.FileMode) error
      MkdirAll(path string, perm os.FileMode) error
      Remove(path string) error
      RemoveAll(path string) error
      ReadDir(path string) ([]DirEntry, error)
      Rename(oldpath, newpath string) error
      Stat(path string) (FileInfo, error)
  }

  type DirEntry interface {
      Name() string
      IsDir() bool
  }

  type FileInfo interface {
      Name() string
      Size() int64
      ModTime() time.Time
      IsDir() bool
  }
  ```
- **Dependencies**: 標準 `os` のみ（型互換のため `os.FileMode`, `time.Time` を借用）
- **Reuses**: 標準ライブラリ

### Component 2: `osFS` / `memFS` 実装

- **`osFS`**: 標準 `os` パッケージへの薄いラッパ。各メソッドは対応する `os.*` 関数を呼ぶ
- **`memFS`**: スレッドセーフな `map[string]*memFile` で in-memory ストレージを提供。本番コードからは使われず、テスト用
  - パス正規化（`filepath.Clean`）でディレクトリ判定
  - ディレクトリは「子要素を持つパス」で暗黙的に表現するシンプルな実装
  - `MkdirAll` は冪等

### Component 3: `Repository` インターフェース

- **Purpose**: 永続化操作の公開 API
- **Interfaces**:
  ```go
  type Repository interface {
      // セッションID
      NewSessionID() string

      // CRUD
      SaveSession(sessionID string, s *domain.Session) error
      LoadSession(sessionID string) (*domain.Session, error)
      DeleteSession(sessionID string) error

      // 列挙
      ListSessions() ([]SessionSummary, error)

      // ストレージ管理
      Cleanup(policy CleanupPolicy) ([]string, error)
  }

  type SessionSummary struct {
      ID        string
      Title     string
      CreatedAt time.Time
      UpdatedAt time.Time
      NodeCount int
  }

  type CleanupPolicy struct {
      MaxSessions int           // 0 = 制限なし
      MaxAge      time.Duration // 0 = age による削除をスキップ
  }
  ```
- **Dependencies**: `domain`, `time`
- **Reuses**: 既存ドメイン型

### Component 4: `fileRepository` 実装

- **Purpose**: `Repository` インターフェースの本番実装
- **Interfaces** (内部構造):
  ```go
  type fileRepository struct {
      baseDir string
      fs      fs.FS
      clock   func() time.Time
      rand    io.Reader  // crypto/rand.Reader 互換
  }
  ```
- **Dependencies**: `fs.FS`, `domain`, `dto`, `paths`, `id`, `errors`
- **Reuses**: `Restore` (domain 側), DTO 層

### Component 5: DTO レイヤ (`dto.go`)

- **Purpose**: JSON 表現と domain 表現の相互変換。serialization 詳細を1ファイルに閉じる
- **構造**:
  ```go
  type sessionDoc struct {
      Version   int       `json:"version"`     // 常に 1
      ID        string    `json:"id"`
      Title     string    `json:"title"`
      RootID    int       `json:"rootId"`
      CurrentID int       `json:"currentId"`
      CreatedAt time.Time `json:"createdAt"`
      UpdatedAt time.Time `json:"updatedAt"`
  }

  type nodeDoc struct {
      Version     int          `json:"version"`
      ID          int          `json:"id"`
      Title       string       `json:"title"`
      Summary     string       `json:"summary,omitempty"`
      Memo        string       `json:"memo,omitempty"`
      Messages    []messageDoc `json:"messages,omitempty"`
      ParentID    int          `json:"parentId"`
      ChildrenIDs []int        `json:"childrenIds,omitempty"`
      CreatedAt   time.Time    `json:"createdAt"`
  }

  type messageDoc struct {
      Role    string `json:"role"`
      Content string `json:"content"`
  }
  ```
- **変換関数**:
  ```go
  func toSessionDoc(s *domain.Session, id string, createdAt, updatedAt time.Time) sessionDoc
  func toNodeDoc(n *domain.Node) nodeDoc
  func fromSessionDoc(sd sessionDoc, nodes []domain.NodeSnapshot, opts ...domain.Option) (*domain.Session, error)
  func fromNodeDoc(nd nodeDoc) (domain.NodeSnapshot, error)
  ```

### Component 6: エラー型 (`errors.go`)

```go
var (
    ErrNotFound  = errors.New("persistence: session not found")
    ErrCorrupted = errors.New("persistence: session data corrupted")
    ErrInvalidID = errors.New("persistence: invalid session ID")
    ErrIO        = errors.New("persistence: io error")
)

type NotFoundError struct {
    SessionID string
}
func (e *NotFoundError) Error() string
func (e *NotFoundError) Unwrap() error  // → ErrNotFound

type CorruptedError struct {
    SessionID string
    Reason    string
}
func (e *CorruptedError) Error() string
func (e *CorruptedError) Unwrap() error  // → ErrCorrupted

type InvalidIDError struct {
    ID string
}
func (e *InvalidIDError) Error() string
func (e *InvalidIDError) Unwrap() error  // → ErrInvalidID
```

### Component 7: パスとIDヘルパ

- `paths.go`: `sessionDir`, `sessionJSONPath`, `nodesDir`, `nodeJSONPath` を切り出し（`filepath.Join` で OS 互換）
- `id.go`:
  - `generateID(clock, rand) (string, error)` — `2026-05-05_a3f9b2c1` 形式
  - `validateID(id) error` — 英数・ハイフン・アンダースコアのみ、`..` 拒否

### Component 8: Functional Options (`options.go`)

```go
type Option func(*config)

type config struct {
    baseDir string
    fs      fs.FS
    clock   func() time.Time
    rand    io.Reader
}

func WithBaseDir(path string) Option
func WithFS(f fs.FS) Option
func WithClock(c func() time.Time) Option
func WithRandomSource(r io.Reader) Option

func NewFileRepository(opts ...Option) (Repository, error)
```

`NewFileRepository` のロジック:
1. `defaultConfig()` を生成
2. opts を適用
3. `baseDir` が未指定なら `resolveDefaultBaseDir(env)` で解決（`VEER_HOME` → `XDG_CONFIG_HOME` → `os.UserConfigDir()`）
4. `MkdirAll(baseDir, 0700)` と `MkdirAll(baseDir/sessions, 0700)`
5. `fileRepository` を返す

## Data Models

### `session.json` 例

```json
{
  "version": 1,
  "id": "2026-05-05_a3f9b2c1",
  "title": "機械学習",
  "rootId": 1,
  "currentId": 4,
  "createdAt": "2026-05-05T10:00:00Z",
  "updatedAt": "2026-05-05T10:42:00Z"
}
```

### `node_1.json` 例

```json
{
  "version": 1,
  "id": 1,
  "title": "機械学習",
  "summary": "ML全般...",
  "memo": "深掘り中",
  "messages": [
    {"role": "user", "content": "教えて"},
    {"role": "assistant", "content": "..."}
  ],
  "parentId": 0,
  "childrenIds": [2, 3],
  "createdAt": "2026-05-05T10:00:00Z"
}
```

### ディレクトリレイアウト

```
~/.config/veer/
└── sessions/
    └── 2026-05-05_a3f9b2c1/
        ├── session.json
        └── nodes/
            ├── node_1.json
            ├── node_2.json
            └── node_3.json
```

## Error Handling

### Error Scenarios

1. **存在しないセッションへの Load / Delete**
   - **Handling**: `&NotFoundError{SessionID}` を返す
   - **User Impact**: CLI 層が「セッションが見つかりません」と表示

2. **`session.json` の JSON パース失敗**
   - **Handling**: `&CorruptedError{SessionID, Reason: "session.json: " + err}` を返す
   - **User Impact**: 「セッションデータが破損しています」と表示。`ListSessions` ではスキップ

3. **双方向整合性違反（ロード時）**
   - **Handling**: `&CorruptedError{SessionID, Reason}` を返す（`Restore` から伝播）
   - **User Impact**: 同上

4. **不正な SessionID（`..` やパス区切り）**
   - **Handling**: `&InvalidIDError{ID}` を返し、I/O 操作は一切行わない
   - **User Impact**: セキュリティ的に重要。サニタイズ済みエラーを返却

5. **書き込み失敗（権限・ディスクフル）**
   - **Handling**: `fmt.Errorf("...: %w", err)` でラップして返す。既に書いた `*.tmp` は best-effort で削除
   - **User Impact**: 「保存に失敗しました」と表示

6. **`MkdirAll(baseDir)` 失敗**
   - **Handling**: `NewFileRepository` 自体が失敗してエラーを返す
   - **User Impact**: アプリ起動時に検知できる

### アトミック性の保証

`writeAtomic(fs, finalPath, data, perm)`:
1. `tmpPath = finalPath + ".tmp"` に書き込む
2. `fs.Rename(tmpPath, finalPath)`
3. リネーム失敗時は tmp を削除

`SaveSession` の流れ:
1. すべての node ファイルと session.json を **メモリ上で生成**
2. ディスク書き込みは「session.json → node ファイル群 → 不要 node ファイル削除」の順
3. 各書き込みは `writeAtomic`

## Testing Strategy

### 開発手法: t_wada 流 TDD

各タスクで先にテストリストを作り、Red → Green → Refactor で1件ずつ消化。

### Unit Testing

すべて in-memory FS で完結し、実 I/O ゼロ。

- **テスト対象**:
  - `fs.MemFS` 自体（基本的な FS API の動作）
  - `paths.go` ヘルパ
  - `id.go` の生成・検証
  - DTO 変換
  - `Restore` (domain 側)
  - `fileRepository` の各メソッド（保存/ロード/列挙/削除/Cleanup）
  - エラー伝播・整合性違反

- **テストヘルパ**:
  ```go
  func newTestRepo(t *testing.T) (Repository, *fs.MemFS) {
      memfs := fs.NewMem()
      clock := func() time.Time { return fixedTime }
      rand := bytes.NewReader([]byte{0xa3, 0xf9, 0xb2, 0xc1, 0x00, 0x00, 0x00, 0x00})
      r, err := NewFileRepository(
          WithBaseDir("/test/veer"),
          WithFS(memfs),
          WithClock(clock),
          WithRandomSource(rand),
      )
      require.NoError(t, err)
      return r, memfs
  }
  ```

### Integration Testing

本 spec の範囲では、in-memory FS で round-trip テストを行う:
- domain.Session を作成 → SaveSession → LoadSession → 元と同じ構造
- ノード追加 → 再保存 → 不要 node ファイルが削除される

実 OS I/O のテストは別途 `internal/persistence/fs/os_fs_test.go` で限定的に行う（`t.TempDir()` を使用、CI でも安全）。

### End-to-End Testing

本 spec のスコープ外（CLI / TUI 統合は後続 spec で）。

### カバレッジ目標

- `internal/persistence/...` 全体で 95% 以上（OS FS 実装は除外可、`//go:build` か別パッケージで分離）
- `internal/domain/restore.go` は 100%
