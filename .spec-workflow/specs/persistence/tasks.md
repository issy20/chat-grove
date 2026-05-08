# Tasks Document — persistence

> **TDD 実施方針 (t_wada 流)**
> 各タスクは Red → Green → Refactor で進行。Test cases 欄に列挙したシナリオを1件ずつ消化する。
>
> **共通の前提**:
> - 実 OS I/O は `osFS` テスト（Task 2）以外では使わない。すべて `memFS` で完結
> - `go test ./internal/persistence/... ./internal/domain/...` で全テスト実行可能
> - 各タスク完了時に `go test -cover` でカバレッジを確認

---

- [x] 1. fs パッケージスケルトン + FS インターフェース + memFS 実装
  - File: `internal/persistence/fs/doc.go`, `internal/persistence/fs/fs.go`, `internal/persistence/fs/mem_fs.go`, `internal/persistence/fs/mem_fs_test.go`
  - `FS` インターフェース定義 (ReadFile/WriteFile/Mkdir/MkdirAll/Remove/RemoveAll/ReadDir/Rename/Stat) と補助型 `DirEntry` / `FileInfo` を定義
  - `memFS` を `map[string][]byte` ベースで実装 (NewMem コンストラクタを公開)
  - パスは `filepath.Clean` で正規化し、ディレクトリ管理は `map[string]bool` で別途追跡
  - スレッドセーフのため sync.RWMutex を内部に持つ
  - Purpose: 永続化レイヤのテストを実 I/O ゼロで完結させる土台を作る
  - _Leverage: 標準 `os`, `path/filepath`, `sync`, `time`, `io/fs`_
  - _Requirements: 8.1, 8.4_
  - _Test cases:_
    - `MkdirAll("/a/b/c", 0700)` 成功 → `/a`, `/a/b`, `/a/b/c` がそれぞれ Stat で IsDir=true を返す
    - `WriteFile("/a/b/x.txt", data, 0600)` 成功 → `ReadFile` で同じバイト列が返る
    - 存在しないファイルの `ReadFile` → `os.ErrNotExist` 系のエラー
    - `Rename("/a/x", "/a/y")` 成功 → /a/x が消え /a/y に移動
    - `Remove("/a/x")` でファイル削除、`RemoveAll("/a")` でサブツリー削除
    - `ReadDir("/a/b")` がそのディレクトリの直接の子のみ返す（再帰なし）
    - `Stat` がファイルとディレクトリの両方で正しい情報を返す
    - 存在しない親ディレクトリへの WriteFile → エラー
    - 並行 WriteFile / ReadFile が race detector でクリーン (`go test -race`)
  - _Prompt: Implement the task for spec persistence, first run spec-workflow-guide to get the workflow guide then implement the task: Role: Goでテスト用ファイルシステム抽象を設計する開発者 | Task: FS インターフェースと in-memory 実装 memFS を Test cases に従って TDD で実装する。memFS の内部状態は map[string][]byte でファイル内容を、map[string]bool でディレクトリ存在を管理。`/`をルートとして扱い、`filepath.Clean` でパス正規化 | Restrictions: 本番コードからは memFS を直接使わない（テスト専用）。osFS はこのタスクでは実装しない（Task 2）。エラーは標準 `os` の sentinel (os.ErrNotExist 等) と互換になるよう配慮 | _Leverage: 標準ライブラリのみ_ | _Requirements: 8.1, 8.4_ | Success: 全テスト PASS、`-race` でもクリーン、カバレッジ 100%。完了後 log-implementation で記録、tasks.md `[x]` 更新_

- [x] 2. osFS 実装 (本番用 OS ファイルシステムラッパ)
  - File: `internal/persistence/fs/os_fs.go`, `internal/persistence/fs/os_fs_test.go`
  - `osFS` 構造体を実装し、各メソッドを対応する `os.*` 関数に委譲
  - `NewOS()` コンストラクタを公開
  - テストは `t.TempDir()` を使い、CI で安全に実 I/O できる範囲に限定
  - Purpose: 本番環境で使用する OS ファイルシステム実装を提供
  - _Leverage: 標準 `os`, `io/fs`_
  - _Requirements: 8.3_
  - _Test cases:_
    - `NewOS()` がインターフェースを満たす（コンパイル時保証 + nil 比較）
    - `t.TempDir()` 配下に MkdirAll / WriteFile / ReadFile が round-trip で動く
    - Rename / Remove / RemoveAll / ReadDir / Stat の基本動作（各1テスト程度）
    - osFS と memFS が同じ抽象 FS インターフェースを実装していることを型アサーションで確認
  - _Prompt: Implement the task for spec persistence, first run spec-workflow-guide to get the workflow guide then implement the task: Role: Go の標準ライブラリを薄くラップする実装担当 | Task: osFS を Test cases に従って TDD で実装。各メソッドは対応する os.* / filepath.* を呼ぶだけのシンプルな委譲 | Restrictions: テストは t.TempDir() 配下のみで実I/O。グローバル状態を変更しない。エラーラップは行わず素のままを返す（呼び出し側で fmt.Errorf する） | _Leverage: 標準 os パッケージ, Task 1 の FS インターフェース_ | _Requirements: 8.3_ | Success: 全テスト PASS、osFS が fs.FS インターフェースを実装、簡潔な実装。完了後 log-implementation で記録、tasks.md 更新_

- [x] 3. persistence パッケージスケルトン + 型付きエラー定義
  - File: `internal/persistence/doc.go`, `internal/persistence/errors.go`, `internal/persistence/errors_test.go`
  - パッケージドキュメントとエラー sentinel 4種 (ErrNotFound, ErrCorrupted, ErrInvalidID, ErrIO) を定義
  - ラップ型 `NotFoundError`, `CorruptedError`, `InvalidIDError` を実装 (Error / Unwrap)
  - Purpose: 後続タスクが共通利用するエラー設計を確立
  - _Leverage: 標準 `errors`, `fmt`_
  - _Requirements: Non-Functional / Usability_
  - _Test cases:_
    - 各 sentinel が non-nil で、メッセージが "persistence: " で始まる
    - `errors.Is(NotFoundError{}, ErrNotFound)` が true、Error() に SessionID が含まれる
    - `errors.Is(CorruptedError{}, ErrCorrupted)` が true、Error() に SessionID と Reason が含まれる
    - `errors.Is(InvalidIDError{}, ErrInvalidID)` が true、Error() に ID が含まれる
  - _Prompt: Implement the task for spec persistence, first run spec-workflow-guide to get the workflow guide then implement the task: Role: Go のエラー設計担当 | Task: design.md の errors.go 仕様に従い sentinel と3つのラップ型を Red → Green → Refactor で実装 | Restrictions: 標準 errors のみ。pkg/errors 等の外部ライブラリ禁止。エラーメッセージは "persistence: " プレフィックス統一 | _Leverage: domain パッケージの errors.go を参考_ | _Requirements: Non-Functional / Usability_ | Success: 全テスト PASS、`errors.Is` 全 sentinel で動作。完了後 log-implementation で記録、tasks.md 更新_

- [x] 4. パスヘルパ paths.go
  - File: `internal/persistence/paths.go`, `internal/persistence/paths_test.go`
  - `sessionsDir(baseDir)`, `sessionDir(baseDir, id)`, `sessionJSONPath(baseDir, id)`, `nodesDir(baseDir, id)`, `nodeJSONPath(baseDir, id, nodeID)` を実装
  - すべて `filepath.Join` ベースで OS 互換
  - Purpose: パス組み立てロジックを1ファイルに集約しテスト容易にする
  - _Leverage: 標準 `path/filepath`, `strconv`, `domain.NodeID`_
  - _Requirements: 1.2, 2.1, 2.2_
  - _Test cases:_
    - `sessionsDir("/base")` → `/base/sessions`
    - `sessionDir("/base", "abc")` → `/base/sessions/abc`
    - `sessionJSONPath("/base", "abc")` → `/base/sessions/abc/session.json`
    - `nodesDir("/base", "abc")` → `/base/sessions/abc/nodes`
    - `nodeJSONPath("/base", "abc", 5)` → `/base/sessions/abc/nodes/node_5.json`
    - Windows でも区切り文字が `filepath.Separator` で正しい (table-driven で OS 別期待値)
  - _Prompt: Implement the task for spec persistence, first run spec-workflow-guide to get the workflow guide then implement the task: Role: 文字列処理ヘルパを実装する Go 開発者 | Task: パス組み立てヘルパを TDD で実装。NodeID は strconv.Itoa(int(id)) で文字列化 | Restrictions: ヘルパは pure function (副作用なし)。FS 操作は行わない。Windows 対応は filepath.Join に委譲（手動の "/" 結合禁止） | _Leverage: 標準 path/filepath, domain.NodeID_ | _Requirements: 1.2, 2.1, 2.2_ | Success: 全テスト PASS。完了後 log-implementation で記録、tasks.md 更新_

- [x] 5. SessionID 生成と検証 id.go
  - File: `internal/persistence/id.go`, `internal/persistence/id_test.go`
  - `generateID(clock, rand io.Reader) (string, error)` を実装。`YYYY-MM-DD_<random8hex>` 形式
  - `validateID(id string) error` を実装。英数・ハイフン・アンダースコアのみ、`..` 拒否
  - Purpose: パストラバーサル防止とID形式の一意性
  - _Leverage: 標準 `crypto/rand` 互換 io.Reader, `encoding/hex`, `time`_
  - _Requirements: 6.1, 6.2, 6.3, 6.4, 6.5_
  - _Test cases:_
    - `generateID` で固定 clock と固定 rand → 期待値 `2026-05-05_a3f9b2c1` が返る (8バイト hex)
    - `generateID` で rand が短すぎ → エラー
    - `validateID("2026-05-05_a3f9b2c1")` 成功
    - `validateID("../../../etc/passwd")` → `errors.Is(err, ErrInvalidID)`
    - `validateID("foo/bar")` → `ErrInvalidID` (slash 含む)
    - `validateID("foo\\bar")` → `ErrInvalidID` (backslash 含む)
    - `validateID("")` → `ErrInvalidID` (空)
    - `validateID("..")` → `ErrInvalidID`
    - `validateID(".")` → `ErrInvalidID` (相対パス component 拒否)
    - `validateID("name with space")` → `ErrInvalidID`
    - 多バイト文字 `validateID("テスト")` → `ErrInvalidID`
  - _Prompt: Implement the task for spec persistence, first run spec-workflow-guide to get the workflow guide then implement the task: Role: セキュアなID設計に詳しい Go 開発者 | Task: ID 生成と検証を TDD で実装。validateID は許可文字 (a-zA-Z0-9-_ のみ) のホワイトリスト方式。"." と ".." を明示的に拒否 | Restrictions: validateID はファイルアクセスを行わない。生成IDの長さは固定 (YYYY-MM-DD_xxxxxxxx = 19文字) | _Leverage: Task 3 の ErrInvalidID, InvalidIDError_ | _Requirements: 6.1, 6.2, 6.3, 6.4, 6.5_ | Success: 全テスト PASS、Suggestions: 攻撃パターンを網羅的にテスト。完了後 log-implementation で記録、tasks.md 更新_

- [x] 6. domain パッケージ拡張: NodeSnapshot/SessionSnapshot/Restore
  - File: `internal/domain/restore.go`, `internal/domain/restore_test.go`
  - `NodeSnapshot` と `SessionSnapshot` 構造体を定義（公開）
  - `Restore(snap SessionSnapshot, opts ...Option) (*Session, error)` を実装
  - 双方向整合性検証: 全 NodeSnapshot で parentID と childrenIDs の対応をチェック
  - IDGenerator は「保存済み最大 NodeID + 1」から始まる単調増加カウンタを **デフォルトで** 設定（ユーザー指定 Option があればそれを優先）
  - 検証失敗時は ErrCorrupted か新エラー（ErrInconsistentSnapshot 等）を返す
  - Purpose: persistence からセッションを再構築する公式 API を提供
  - _Leverage: 既存 domain.Session/Node/NodeID/Message/Role, options.go_
  - _Requirements: 3.6 (IDGen 連続性), Component 4 (Restore 仕様)_
  - _Test cases:_
    - 単一ノード snapshot から Restore → ルートのみの Session が復元、Title/CurrentID/createdAt 一致
    - 3ノード snapshot → 各ノードが nodes map に入り CurrentNode が指定通り
    - childrenIDs に存在しない ID が含まれる → エラー
    - parentID が存在しないノードを指す → エラー
    - parentID と親の childrenIDs が一致しない → エラー
    - currentID が nodes に存在しない → エラー
    - rootID が nodes に存在しない → エラー
    - rootID のノードの parentID が 0 でない → エラー
    - Restore 後に Dive すると新 ID は max+1 から始まる (例: max=5 なら次は 6)
    - WithIDGenerator Option を渡すとデフォルト IDGen より優先される
    - Title が空の SessionSnapshot → ErrInvalidTitle
  - _Prompt: Implement the task for spec persistence, first run spec-workflow-guide to get the workflow guide then implement the task: Role: domain パッケージのカプセル化を維持しながら復元 API を追加する Go 開発者 | Task: Snapshot 型と Restore 関数を TDD で実装。Restore 内部で newNode を直接呼び nodes map を構築。整合性検証は事前バリデーション → 状態構築の2段構成 | Restrictions: 既存の Node / Session の公開 API を変更しない。restore.go 以外の domain ファイルは触らない（テスト除く）。新エラーが必要なら errors.go に追加し、それも errors_test に追記 | _Leverage: domain パッケージの既存実装_ | _Requirements: persistence 3.6 + design Component 4_ | Success: 全テスト PASS、domain 全体のカバレッジ 100% 維持。完了後 log-implementation で記録、tasks.md 更新_

- [x] 7. DTO レイヤ dto.go (sessionDoc / nodeDoc + 変換)
  - File: `internal/persistence/dto.go`, `internal/persistence/dto_test.go`
  - `sessionDoc`, `nodeDoc`, `messageDoc` 構造体を JSON tag 付きで定義 (version=1)
  - `toSessionDoc(s *domain.Session, id string, createdAt, updatedAt time.Time) sessionDoc`
  - `toNodeDoc(n *domain.Node) nodeDoc`
  - `fromMessageDoc(md messageDoc) (domain.Message, error)` (Role バリデーション含む)
  - `fromNodeDoc(nd nodeDoc) (domain.NodeSnapshot, error)`
  - `fromSessionDoc(sd sessionDoc, snaps []domain.NodeSnapshot) domain.SessionSnapshot` (Restore に渡す素材を組み立てる)
  - Purpose: JSON 表現と domain 表現の相互変換を1ファイルに閉じる
  - _Leverage: encoding/json, domain.Snapshot 型, Task 6 の Restore_
  - _Requirements: 2.1, 2.2, 3.1, 3.2_
  - _Test cases:_
    - Session 1ノード → toSessionDoc + toNodeDoc → JSON marshal → 期待 JSON 文字列と一致
    - JSON unmarshal → fromNodeDoc + fromSessionDoc + Restore → 元の Session と等価 (Title/Nodes/CurrentID 比較)
    - role="invalid" の messageDoc → fromMessageDoc がエラー
    - 空 messages / 空 childrenIDs は JSON で `omitempty` により省略される
    - parentId=0 (ルート) は省略しない（数値0は明示的に保存）
    - createdAt は UTC で保存される（タイムゾーン情報含む）
    - JSON フィールド順は安定 (json.Marshal の決定性に依存)
    - 全フィールドの round-trip (生成→JSON→デコード→Restore→比較) で完全一致
  - _Prompt: Implement the task for spec persistence, first run spec-workflow-guide to get the workflow guide then implement the task: Role: JSON シリアライズに精通した Go 開発者 | Task: DTO と双方向変換を TDD で実装。Test cases の round-trip テストで等価性を厳密に検証 | Restrictions: domain の非公開フィールドへ直接アクセスしない（getter と Snapshot 型経由）。omitempty を適切に使う。time.Time は RFC3339 形式 (デフォルト) | _Leverage: Task 6 の Snapshot/Restore_ | _Requirements: 2.1, 2.2, 3.1, 3.2_ | Success: 全テスト PASS、round-trip 等価性確認。完了後 log-implementation で記録、tasks.md 更新_

- [x] 8. Functional Options + NewFileRepository + NewSessionID
  - File: `internal/persistence/options.go`, `internal/persistence/repository.go`, `internal/persistence/file_repository.go`, `internal/persistence/file_repository_test.go`
  - `Repository` インターフェース (NewSessionID/SaveSession/LoadSession/DeleteSession/ListSessions/Cleanup) と関連型 (`SessionSummary`, `CleanupPolicy`) を定義
  - `Option` / `config` / `WithBaseDir` / `WithFS` / `WithClock` / `WithRandomSource` を実装
  - `defaultConfig()` (osFS / time.Now UTC / crypto/rand.Reader) と `resolveDefaultBaseDir(env func(string) string) (string, error)` を実装
  - `NewFileRepository(opts ...Option) (Repository, error)`: config 構築 → MkdirAll(baseDir/sessions, 0700) → fileRepository を返す
  - `fileRepository.NewSessionID()` を実装 (id.go の generateID を呼ぶ)
  - Purpose: Repository のライフサイクルと注入機構を確立
  - _Leverage: Task 1-5_
  - _Requirements: 1.1, 1.2, 1.3, 1.4, 6.1, 8.1, 8.2, 8.3_
  - _Test cases:_
    - WithFS(memfs) + WithBaseDir("/test") で構築 → /test/sessions が memfs 上に作成される
    - resolveDefaultBaseDir で VEER_HOME が設定されていればそれが優先
    - VEER_HOME 未設定なら XDG_CONFIG_HOME/veer
    - XDG 未設定なら HOME/.config/veer (macOS/Linux)
    - Windows で APPDATA/veer (env のスタブで検証)
    - MkdirAll が失敗するモック FS で NewFileRepository がエラーを返す
    - 重複呼び出しでも sessions/ ディレクトリ作成は冪等 (MkdirAll の特性)
    - NewSessionID で固定 clock / 固定 rand → 期待値が返る
    - NewSessionID を連続呼び出しても rand から異なる値を読む (8バイトずつ消費)
  - _Prompt: Implement the task for spec persistence, first run spec-workflow-guide to get the workflow guide then implement the task: Role: 設定注入とライフサイクル設計に長けた Go 開発者 | Task: Repository インターフェース・Functional Options・コンストラクタを TDD で実装。resolveDefaultBaseDir は env 関数を引数で受けてテスト可能に | Restrictions: NewFileRepository は MkdirAll エラーを必ずラップ (ErrIO で wrap)。fileRepository は package-private (Repository インターフェース経由でのみ公開) | _Leverage: Task 1, 5_ | _Requirements: 1.1, 1.2, 1.3, 1.4, 6.1, 8.1, 8.2, 8.3_ | Success: 全テスト PASS、env 注入により実環境変数に依存しないテスト。完了後 log-implementation で記録、tasks.md 更新_

- [x] 9. SaveSession (アトミック書き込み + 不要ノード掃除)
  - File: `internal/persistence/file_repository.go` (追記), `internal/persistence/file_repository_test.go` (追記)
  - 内部ヘルパ `writeAtomic(fs, path, data, perm) error` を実装 (tmp + Rename)
  - `fileRepository.SaveSession(sessionID, *domain.Session) error`:
    1. validateID
    2. MkdirAll(sessionDir, nodesDir)
    3. 全ノードを toNodeDoc → JSON encode → writeAtomic
    4. session.json を書き込み (updatedAt は clock 経由)
    5. nodes/ に既存する node_*.json で session の nodes に含まれない ID のファイルを削除
  - Purpose: セッションの最新状態を破損なくディスクに同期
  - _Leverage: Task 1, 4, 5, 7, 8, 標準 encoding/json_
  - _Requirements: 2.1, 2.2, 2.3, 2.4, 2.5, 2.6_
  - _Test cases:_
    - 単一ノード Session を save → memfs に session.json と nodes/node_1.json が存在
    - JSON の中身が期待通り (DTO テストで担保済みなので最低限の存在確認)
    - 不正ID指定 → ErrInvalidID、ファイル変更なし
    - Save → ノード追加 → 再 Save で nodes/ にファイルが増える
    - Save → ノード削除 (Session.Delete) → 再 Save で削除されたノードの node_*.json が消える
    - writeAtomic の失敗 (Rename 失敗を memfs にスタブ) で session 状態がロールバックされる (tmp が残らない)
    - createdAt は最初の Save で設定、updatedAt は毎回 clock の値で更新される
    - 既存セッションの再 Save では createdAt は変えない (session.json から読み取り)
    - 双方向整合性: Session の状態と保存後の disk 状態が一致 (LoadSession テストで補強)
  - _Prompt: Implement the task for spec persistence, first run spec-workflow-guide to get the workflow guide then implement the task: Role: 信頼性重視のディスク I/O を設計する Go 開発者 | Task: writeAtomic と SaveSession を TDD で実装。事前バリデーション → 全ファイル書き込み → 不要ファイル削除 の3段。createdAt の保持は既存 session.json を先に読んで再利用 | Restrictions: 部分書き込み防止のため tmp + Rename を必ず通す。tmp 失敗時は best-effort 削除で残骸を残さない。ディスクフル等のエラーは ErrIO で wrap | _Leverage: Task 7 dto, Task 4 paths, 標準 encoding/json_ | _Requirements: 2.1-2.6_ | Success: 全テスト PASS、Save が冪等 (同じ Session を2回 Save しても結果同じ)。完了後 log-implementation で記録、tasks.md 更新_

- [x] 10. LoadSession (整合性検証込み)
  - File: `internal/persistence/file_repository.go` (追記), `internal/persistence/file_repository_test.go` (追記)
  - `fileRepository.LoadSession(sessionID) (*domain.Session, error)`:
    1. validateID
    2. session.json を読み・パース → sessionDoc
    3. nodes/*.json を ReadDir で列挙し全件読み込み → []nodeDoc
    4. fromSessionDoc + fromNodeDoc で SessionSnapshot を構築
    5. domain.Restore を呼び Session を取得
    6. clock を引き継いだ Session を返す
  - Purpose: ディスクから完全な Session を復元
  - _Leverage: Task 6 Restore, Task 7 DTO_
  - _Requirements: 3.1, 3.2, 3.3, 3.4, 3.5, 3.6_
  - _Test cases:_
    - Save → Load round-trip で Session.Title / Root.ID / CurrentNode.ID / 全 Node の属性が一致
    - 存在しない sessionID → `errors.Is(err, ErrNotFound)`
    - 不正ID → `errors.Is(err, ErrInvalidID)`
    - session.json が JSON として壊れている → `errors.Is(err, ErrCorrupted)`
    - 任意の node_*.json が壊れている → `errors.Is(err, ErrCorrupted)`
    - parentID が存在しない ID を指す → `ErrCorrupted` (Restore から伝播)
    - Load 後に Dive すると ID が連続採番 (max+1)
    - メッセージ複数 + summary + memo 付きノードも完全復元
    - 100ノード規模でも問題なく Load できる (パフォーマンス簡易確認)
  - _Prompt: Implement the task for spec persistence, first run spec-workflow-guide to get the workflow guide then implement the task: Role: ファイル読み込みと整合性検証を担当する Go 開発者 | Task: LoadSession を TDD で実装。Restore に整合性検証を委譲し、persistence 側はパースと組み立てに集中。エラーは ErrCorrupted / ErrNotFound / ErrInvalidID で適切に分類 | Restrictions: nodes/*.json の読み込み順序に依存しない (map で集約)。session.json 不在時は ErrNotFound (ErrCorrupted ではない) | _Leverage: Task 6, 7, 9_ | _Requirements: 3.1-3.6_ | Success: 全テスト PASS、Save→Load round-trip で完全一致。完了後 log-implementation で記録、tasks.md 更新_

- [x] 11. DeleteSession
  - File: `internal/persistence/file_repository.go` (追記), `internal/persistence/file_repository_test.go` (追記)
  - `fileRepository.DeleteSession(sessionID) error`:
    1. validateID
    2. sessionDir の Stat で存在確認 → なければ ErrNotFound
    3. RemoveAll(sessionDir)
  - Purpose: セッションを完全削除
  - _Leverage: Task 1, 4, 5_
  - _Requirements: 5.1, 5.2, 5.3, 5.4_
  - _Test cases:_
    - Save → Delete → ディレクトリが消える、Load すると ErrNotFound
    - 存在しない sessionID → ErrNotFound
    - 不正ID → ErrInvalidID
    - 削除中の RemoveAll エラー (memfs スタブ) → ErrIO ラップ
    - 同じ ID を2回 Delete → 2回目は ErrNotFound
  - _Prompt: Implement the task for spec persistence, first run spec-workflow-guide to get the workflow guide then implement the task: Role: ファイルシステム削除を扱う Go 開発者 | Task: DeleteSession を TDD で実装。RemoveAll は memfs / osFS のサブツリー削除に委譲 | Restrictions: validateID を最初に必ず通す（パストラバーサル対策）。RemoveAll の失敗は ErrIO で wrap | _Leverage: Task 1, 4_ | _Requirements: 5.1-5.4_ | Success: 全テスト PASS。完了後 log-implementation で記録、tasks.md 更新_

- [x] 12. ListSessions (updatedAt 降順 + 破損 skip)
  - File: `internal/persistence/file_repository.go` (追記), `internal/persistence/file_repository_test.go` (追記)
  - `fileRepository.ListSessions() ([]SessionSummary, error)`:
    1. ReadDir(sessionsDir)、無い/空なら空スライスを返す (エラーなし)
    2. 各サブディレクトリで session.json を読み・パース → sessionDoc
    3. nodeCount は nodes/*.json をカウント (file content は読まない)
    4. パース失敗の session.json はスキップ
    5. updatedAt 降順でソートして返す
  - Purpose: セッション一覧表示の元データ
  - _Leverage: Task 7 dto, Task 4 paths, sort_
  - _Requirements: 4.1, 4.2, 4.3, 4.4, 4.5_
  - _Test cases:_
    - 0セッション → 空スライス、エラーなし
    - 3セッション、updatedAt が違う → 降順で返る
    - 5セッション、1つの session.json が壊れている → 4件返る (壊れたものは skip)
    - SessionSummary の nodeCount が nodes/*.json のファイル数と一致
    - sessions/ 配下にファイル (ディレクトリでない) があっても無視される
  - _Prompt: Implement the task for spec persistence, first run spec-workflow-guide to get the workflow guide then implement the task: Role: 集計と並び替えを担当する Go 開発者 | Task: ListSessions を TDD で実装。nodes 数は ReadDir でファイル名を数えるだけ (open しない) | Restrictions: ノード本体を読まない（パフォーマンス）。1つの破損で全体が止まらない | _Leverage: Task 7, 4, sort.Slice_ | _Requirements: 4.1-4.5_ | Success: 全テスト PASS、ソート順が安定、破損 skip が動作。完了後 log-implementation で記録、tasks.md 更新_

- [x] 13. Cleanup (MaxSessions + MaxAge)
  - File: `internal/persistence/cleanup.go`, `internal/persistence/file_repository.go` (Cleanup メソッド追記), `internal/persistence/cleanup_test.go`
  - `fileRepository.Cleanup(policy CleanupPolicy) ([]string, error)`:
    1. ListSessions() で一覧取得
    2. MaxAge: clock 現在 - updatedAt > MaxAge を削除候補に追加 (MaxAge=0 ならスキップ)
    3. MaxSessions: 残った中から updatedAt 古い順に MaxSessions 超過分を削除候補に追加 (MaxSessions=0 ならスキップ)
    4. 削除候補を順次 DeleteSession で削除、削除に失敗した ID を集めて返す
    5. 削除に成功した ID 一覧を戻り値で返す。1件でも失敗があれば失敗 ID を含むエラーをラップして返す
  - Purpose: ストレージ膨張防止
  - _Leverage: Task 11 DeleteSession, Task 12 ListSessions, time_
  - _Requirements: 7.1, 7.2, 7.3, 7.4, 7.5_
  - _Test cases:_
    - MaxSessions=0 / MaxAge=0 → 何も削除されず空スライス返却
    - MaxSessions=2、5セッション → 古い 3 件が削除され、削除 ID 3件が返る
    - MaxAge=24h、3セッション (うち1件が48h前) → その1件が削除される
    - MaxAge と MaxSessions 両方指定 → MaxAge 削除後 MaxSessions 適用
    - 削除中にエラーが発生 → 残りも削除を続け、失敗 ID 含むエラーを返す
    - 削除対象なし → 空スライス、エラーなし
  - _Prompt: Implement the task for spec persistence, first run spec-workflow-guide to get the workflow guide then implement the task: Role: バッチ削除と部分失敗を扱う Go 開発者 | Task: Cleanup を TDD で実装。エラー集計は []error / errors.Join (Go 1.20+) または独自ラップ型で表現 | Restrictions: 削除は best-effort (1件失敗でも残りは続ける)。返却 ID 順序は削除実行順 (古い順) | _Leverage: Task 11, 12_ | _Requirements: 7.1-7.5_ | Success: 全テスト PASS、部分失敗のシナリオがカバーされる。完了後 log-implementation で記録、tasks.md 更新_

- [x] 14. 統合テスト + Example + doc.go 整備 + 最終カバレッジ確認
  - File: `internal/persistence/integration_test.go`, `internal/persistence/example_test.go`, `internal/persistence/doc.go` (拡充)
  - 統合シナリオを memfs で実行:
    - NewFileRepository → NewSessionID → 元 Session 構築 → SaveSession → LoadSession → 操作 → 再 SaveSession → LoadSession で round-trip
    - 100ノード規模でも 1秒以内 (`testing.Short` で skip 可能)
    - ListSessions が複数セッションで正しく動く
    - Cleanup の現実的シナリオ (10セッション中 5古い + 30日以上)
  - `Example` (godoc 用) で典型フローを示す: NewFileRepository → SaveSession → LoadSession → Walk
  - `doc.go` を「主要な型」「利用パターン」「エラー一覧」で拡充
  - `go test -cover ./internal/persistence/... ./internal/domain/...` で domain 100% / persistence 95% 以上を確認
  - Purpose: spec 全体の動作保証と利用者向けドキュメント
  - _Leverage: 全タスク 1-13_
  - _Requirements: 全要件_
  - _Test cases:_
    - 統合 round-trip シナリオ (Save/Load/Modify/Save/Load) で完全一致
    - 整合性検証: 任意の操作後 LoadSession が成功する
    - Example が godoc にレンダリングされる (go doc で確認)
    - カバレッジ目標達成
  - _Prompt: Implement the task for spec persistence, first run spec-workflow-guide to get the workflow guide then implement the task: Role: パッケージ全体の品質保証と利用者ドキュメントを担当する Go 開発者 | Task: 統合テスト・Example・doc.go を整備し、カバレッジ目標を達成する。100ノード規模のテストは testing.Short() で skip 可能に | Restrictions: 実 OS I/O は Task 2 の osFS テストのみで使用（本タスクは memfs 完結）。Example は godoc 出力検証付き | _Leverage: タスク 1-13 の全実装_ | _Requirements: 全要件_ | Success: 統合テスト全 PASS、カバレッジ目標達成、Example が go doc で確認できる。完了後 log-implementation で記録、tasks.md `[x]` 最終更新_
