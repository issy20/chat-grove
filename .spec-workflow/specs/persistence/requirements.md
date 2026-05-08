# Requirements Document — persistence

## Introduction

`domain-model` で構築した知識ツリー（`Session` および `Node`）を、ローカルファイルシステムに **保存・復元・列挙・削除** するレイヤを定義する。
本 spec のスコープは、ファイルシステム I/O と JSON シリアライズに限定し、ドメイン層やAI連携・CLI・TUI からは独立した Repository として実装する。

`SPECIFICATION.md` の「チャットログの保存」「ストレージ管理」を実現するための土台で、後続の `cli-commands` および `tui` spec はこの Repository を経由してセッションを永続化する。
TDD（t_wada流）で実装するため、**仮想ファイルシステム（in-memory FS）を注入可能** とし、実 I/O なしでテストを完結できることを必須とする。

## Alignment with Product Vision

`SPECIFICATION.md` の以下のセクションを実現する:

- 「チャットログの保存」（保存場所のディレクトリ構造、ターンごとの追記、突然終了への耐性）
- 「ストレージ管理」（最大セッション数 100、30日自動削除）
- `~/.config/veer/sessions/` 配下の `session.json` + `nodes/node_N.json` 構造
- Windows 対応（`%APPDATA%\veer\`）

**スコープ外**（別 spec で扱う）:

- 設定ファイル `config.json`（→ `config-management` spec）
- アップデート確認用 `update-check.json`（→ `distribution` spec）
- AI プロバイダー / 要約自動生成のトリガ（→ `provider-abstraction` spec）
- CLI コマンドからの呼び出し（→ `cli-commands` spec）

## Requirements

### Requirement 1: ベースディレクトリの解決と作成

**User Story:** 永続化レイヤの利用者として、OS に応じた適切なディレクトリにセッションを保存したい。これにより、ユーザーが手動でパスを指定しなくても標準的な場所にデータが集まる。

#### Acceptance Criteria

1. WHEN Repository を生成する THEN system SHALL ベースディレクトリのパスを以下の優先順で解決する:
   - 環境変数 `VEER_HOME` が設定されていればその値
   - macOS / Linux: `$XDG_CONFIG_HOME/veer` （`$XDG_CONFIG_HOME` 未設定なら `$HOME/.config/veer`）
   - Windows: `%APPDATA%\veer`
2. WHEN Repository が初めて操作される（保存・読み込み・列挙）THEN system SHALL ベースディレクトリと `sessions/` サブディレクトリを存在しなければ作成する（`mkdir -p` 相当、パーミッション `0700`）
3. IF ベースディレクトリの作成に失敗する THEN system SHALL ラップしたエラーを返し、操作を中断する
4. WHEN Repository を生成する AND 任意のベースパスを明示的に指定する THEN system SHALL 環境変数や OS 既定よりもその指定を優先する（テスト・移植用の override）

### Requirement 2: セッションの保存（新規・更新）

**User Story:** ユーザーがチャットを進めるたびに、セッションの最新状態をディスクに保存したい。これにより、プロセスが突然終了しても直前の操作までのデータが残る。

#### Acceptance Criteria

1. WHEN `Repository.SaveSession(session)` を呼び出す THEN system SHALL `<base>/sessions/<sessionDirName>/session.json` にメタデータ（id, title, rootID, currentID, createdAt, updatedAt）を JSON で書き込む
2. WHEN セッション保存時 THEN system SHALL 各ノードを `<base>/sessions/<sessionDirName>/nodes/node_<NodeID>.json` に1ファイルずつ書き込む
3. WHEN ファイル書き込みする THEN system SHALL 一時ファイル（`*.tmp`）に書いてから `rename` でアトミックに置き換える（部分書き込みによる破損防止）
4. WHEN 既存セッションを保存する AND ノードが削除されている THEN system SHALL ディスク上に残存する不要な `node_*.json` を削除する（ディスク状態と Session 状態の同期）
5. IF ディスクの書き込みに失敗する THEN system SHALL ラップエラーを返し、`SaveSession` 呼び出し時点の整合性が崩れない（部分的な書き込みが残らない）
6. WHEN `SaveSession` が成功する THEN system SHALL `session.json` 内の `updatedAt` を Repository が持つ `Clock` 経由で更新する

### Requirement 3: セッションの読み込み（復元）

**User Story:** 過去のセッションを継続したいユーザーとして、保存済みのファイルから `Session` オブジェクトを完全に復元したい。

#### Acceptance Criteria

1. WHEN `Repository.LoadSession(sessionID)` を呼び出す THEN system SHALL `<base>/sessions/<sessionDirName>/session.json` を読み込んでメタデータをデコードする
2. WHEN セッション読み込み時 THEN system SHALL `nodes/` 配下の全 `node_*.json` を読み込み、ID で `map[NodeID]*Node` を再構築する
3. WHEN 復元された `Session` を返す前 THEN system SHALL ノードの双方向整合性を検証する（ある親の `childrenIDs` に列挙された ID が実在し、子の `parentID` が一致する）
4. IF 整合性検証に失敗する THEN system SHALL `&CorruptedError{SessionID, Reason}` を返す（`errors.Is(err, ErrCorrupted)` で判定可能）
5. IF `sessionID` のディレクトリが存在しない THEN system SHALL `&NotFoundError{Query: sessionID}` を返す（`errors.Is(err, ErrNotFound)` 判定可能、`domain` パッケージのエラー型と互換でなくてよい — 別パッケージ独自定義）
6. WHEN 復元された `Session` の Clock / IDGenerator THEN system SHALL Repository が保持する `Clock` を継承し、IDGenerator は「保存済み最大 NodeID + 1」から始まる単調増加カウンタとする

### Requirement 4: セッション一覧の取得

**User Story:** どんなセッションがあるかをユーザーに見せたい。スレッド一覧やセッション選択画面の元データになる。

#### Acceptance Criteria

1. WHEN `Repository.ListSessions()` を呼び出す THEN system SHALL `<base>/sessions/` 配下の各サブディレクトリの `session.json` を読み、メタデータの軽量サマリ（id, title, createdAt, updatedAt, nodeCount）の `[]SessionSummary` を返す
2. WHEN 一覧を返す THEN system SHALL `updatedAt` 降順でソートする（最近更新されたものを先頭に）
3. IF 一覧取得時に個別の `session.json` が破損している THEN system SHALL そのセッションをスキップして残りを返し、警告ログ等は呼び出し側に委ねる（呼び出しは中断しない）
4. WHEN `<base>/sessions/` が存在しない or 空 THEN system SHALL 空スライスを返す（エラーなし）
5. WHEN nodeCount を計算する THEN system SHALL `nodes/` 内の `node_*.json` ファイル数を採用する（ノード本体を読み込まずディレクトリ走査のみで効率的に算出）

### Requirement 5: セッションの削除

**User Story:** 不要になったセッションを完全に削除したい。

#### Acceptance Criteria

1. WHEN `Repository.DeleteSession(sessionID)` を呼び出す THEN system SHALL 該当セッションのディレクトリ（`session.json` と `nodes/` 配下の全ファイルを含む）を再帰的に削除する
2. IF `sessionID` が存在しない THEN system SHALL `&NotFoundError{Query: sessionID}` を返す
3. WHEN 削除中に一部のファイル削除に失敗する THEN system SHALL ベストエフォートで他のファイルの削除を続け、最終的にラップエラーを返す（部分削除が残ることを許容しつつ、エラーは伝える）
4. WHEN 削除成功 THEN system SHALL ディスク上にディレクトリが残らないことを保証する

### Requirement 6: セッションIDの生成と命名

**User Story:** 複数セッションが衝突せず、人間が見ても作成日が分かる形で識別したい。

#### Acceptance Criteria

1. WHEN 新規セッションを保存する AND セッションが ID を持たない THEN system SHALL `Repository.NewSessionID()` で一意な ID を払い出す
2. WHEN セッションIDを生成する THEN system SHALL `YYYY-MM-DD_<random8>` 形式（例: `2026-05-05_a3f9b2c1`）の文字列を返す。日付部分は Repository の `Clock` から、ランダム部分は注入された `RandomSource` から生成する
3. WHEN ディレクトリ名にセッションIDを使う THEN system SHALL ID 文字列をそのままディレクトリ名とする（パストラバーサル防止のため英数・ハイフン・アンダースコア以外を含むIDは拒否）
4. WHEN 同一日に新規セッションを複数作る THEN system SHALL ランダム部分の衝突確率が無視できるレベルである（8桁hex = 4Gパターン）
5. IF 渡された sessionID にパス区切り文字や `..` が含まれる THEN system SHALL `&InvalidIDError{ID}` を返し、ファイルシステム操作を行わない

### Requirement 7: ストレージ管理（自動クリーンアップ）

**User Story:** 古いセッションが無制限に溜まらないようにしたい。設定で挙動を変えられること。

#### Acceptance Criteria

1. WHEN `Repository.Cleanup(policy CleanupPolicy)` を呼び出す THEN system SHALL `policy.MaxSessions` を超える分を `updatedAt` 古い順に削除する
2. WHEN `Cleanup` 実行時 THEN system SHALL `policy.MaxAge` より古い `updatedAt` のセッションを削除する（`time.Duration` で指定、ゼロ値なら age による削除をスキップ）
3. WHEN `Cleanup` の MaxSessions と MaxAge が両方0 THEN system SHALL 何もせず正常終了する（no-op）
4. WHEN `Cleanup` 中に個別削除が失敗する THEN system SHALL 残りのセッション削除を継続し、最終的に削除に失敗したセッション ID 一覧を含むエラーを返す
5. WHEN `Cleanup` が成功する THEN system SHALL 削除されたセッションIDのスライスを返す（呼び出し側がログや UI に使える）

### Requirement 8: 抽象化と注入可能な依存

**User Story:** 永続化レイヤの開発者として、テスト時にファイルシステムや時刻・乱数を差し替えたい。これにより実 I/O なしで TDD サイクルを回せる。

#### Acceptance Criteria

1. WHEN Repository を生成する THEN system SHALL ファイルシステム抽象（`FS` インターフェース: ReadFile / WriteFile / Mkdir / Remove / RemoveAll / ReadDir / Rename / Stat）を注入可能とする
2. WHEN Repository を生成する THEN system SHALL `Clock` と `RandomSource` を注入可能とする
3. WHEN 注入が省略される THEN system SHALL 標準の OS ファイルシステム実装（`os` / `os.UserConfigDir` 経由）、UTC 時刻、`crypto/rand` ベースの乱数源をデフォルトで使う
4. WHEN テストで in-memory FS を注入する THEN system SHALL 全ての I/O 系メソッドが in-memory のみで完結する（`os` パッケージへの直接呼び出しはデフォルト実装に閉じる）

## Non-Functional Requirements

### Code Architecture and Modularity

- **Single Responsibility Principle**: ファイル I/O は `FS` 抽象層、JSON シリアライズは `dto`（data transfer objects）層、ビジネスロジック（バリデーション・整合性検証）は Repository 本体に分離する
- **Modular Design**: パッケージは `internal/persistence/` 配下に配置。サブパッケージとして `internal/persistence/fs`（OS FS 実装と in-memory FS）を切り出す
- **Dependency Management**: `domain` パッケージへの依存は読み取り専用（`*Session` を受け取り、または返却する）。`domain` 側に「保存用の構造体」を漏らさず、persistence 内部の DTO で完結させる
- **Clear Interfaces**: 公開 API は `Repository` インターフェースに集約し、具象実装 (`fileRepository`) は非公開とする

### Testability (TDD 前提)

- **すべての I/O が抽象 `FS` 経由** で行われ、in-memory FS でテストカバレッジ 100% を狙えること
- 時刻と乱数も注入可能で、決定的なテストが書けること
- ファイル名・パス組み立てロジックも単体テスト可能なヘルパとして切り出すこと

### Reliability

- **アトミック書き込み**: 一時ファイル + rename で部分書き込みによる破損を防止
- **整合性検証**: ロード時に双方向整合性をチェック（`domain` の不変条件と同等）
- **エラーリカバリ**: 一部ファイルの破損が他のセッション操作を妨げない（一覧取得は破損セッションをスキップ）

### Performance

- 1セッションあたりノード数 10,000 を想定。`SaveSession` は変更があったノードのみ書き換える戦略を **将来的に** 採用可能とするが、本 spec では **全ノード書き直し** で十分（実装が単純で小規模では問題ない）
- `ListSessions` はノード本体を読まずディレクトリ走査と `session.json` のみで完結させる
- ファイル読み書きはバッファサイズ等のチューニング不要（標準 `encoding/json` で十分）

### Usability (API 利用者視点)

- エラーは型付き（`ErrNotFound`, `ErrCorrupted`, `ErrInvalidID`, `ErrIO`）で `errors.Is` 判定可能
- パッケージ独自のエラーは `domain` パッケージとは別物（責務が異なるため、ラップ型で内包する場合のみ整理）

### Compatibility

- ファイルフォーマットには `version` フィールド（`session.json` トップレベル）を含め、将来のスキーマ変更に備える（本 spec では v1 固定、移行ロジックは別 spec 候補）
- Windows / macOS / Linux のパス区切り差異は `path/filepath` を使って吸収する
