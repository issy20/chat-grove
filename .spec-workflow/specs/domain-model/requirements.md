# Requirements Document — domain-model

## Introduction

Veer CLI の中核となる **知識ツリー** のドメインモデルを定義する。
本 spec のスコープは、永続化・AI連携・TUI・CLI コマンドから独立した「純粋なドメインロジック」に限定する。具体的には、`Node`（ツリーの構成要素）、`Session`（ツリー全体を保持する集約ルート）、およびそれらに対する操作（作成・移動・削除・編集）の振る舞いを規定する。

このモデルが正しく動くことが、後続の全ての spec（永続化、Provider抽象化、CLI、TUI）の前提となる。TDD（t_wada流）で実装するため、要件はすべて **副作用のない純粋関数 / メソッド** として検証可能であることを必須とする。

## Alignment with Product Vision

`SPECIFICATION.md` の以下のコンセプトを実現するための土台:

- 「コンセプト：知識ツリーの構築」（テーマを起点に dive/branch で知識ツリーを育てる）
- 「ノードの情報構造」（id, title, summary, memo, messages, parentId, children）
- 「ノード操作」（dive/branch/up/root/goto/rename/delete）
- 「ノード削除の挙動」（デフォルト = 子の繰り上げ、`--recursive` = 再帰削除、ルート削除禁止）

**スコープ外**（別 spec で扱う）:

- ファイルシステムへの永続化（`session.json` / `node_N.json` の入出力）
- AI Provider との通信（要約生成・チャット応答）
- CLI コマンド層（Cobra 等）
- TUI（Bubble Tea）
- 設定管理（config.json / キーチェーン）

## Requirements

### Requirement 1: Node の生成と基本属性

**User Story:** ドメインの利用者として、知識ツリーの最小単位である `Node` を、必須属性を備えた状態で生成したい。これにより、ノードが常に整合性のある初期状態を持つことが保証される。

#### Acceptance Criteria

1. WHEN 新しい `Node` を生成する THEN system SHALL `id`（一意な整数）, `title`（非空文字列）, `createdAt`（UTC タイムスタンプ）, `parentId`, `children`（空スライス）, `messages`（空スライス）を初期化する
2. IF `title` が空文字列または空白のみ THEN system SHALL エラーを返し、ノードを生成しない
3. WHEN ルートノードを生成する THEN system SHALL `parentId` を `0`（または「親なし」を示す sentinel 値）に設定する
4. WHEN 子ノードを生成する THEN system SHALL `parentId` に親ノードの `id` を設定する
5. WHEN ノード生成直後 THEN `summary` および `memo` SHALL 空文字列である

### Requirement 2: ツリー構造の構築（dive / branch）

**User Story:** ユーザーとして、現在のノードを起点に「掘り下げ（dive）」または「横展開（branch）」によって新しいノードを追加したい。これにより、思考の流れに沿って自然にツリーを成長させられる。

#### Acceptance Criteria

1. WHEN `Session.Dive(title)` を呼び出す THEN system SHALL 現在のノードを親とする新しい子ノードを生成し、現在のノードを新しい子ノードに更新する
2. WHEN `Session.Branch(title)` を呼び出す AND 現在のノードがルートでない THEN system SHALL 現在のノードと同じ親を持つ兄弟ノードを生成し、現在のノードを新しい兄弟ノードに更新する
3. IF `Session.Branch(title)` が呼び出される AND 現在のノードがルート THEN system SHALL エラーを返す（ルートに兄弟は作れない）
4. WHEN `Dive` または `Branch` で新しいノードが追加される THEN 親ノードの `children` リスト SHALL 新しいノードの `id` を末尾に含む
5. IF `title` が空または空白のみ THEN system SHALL エラーを返し、ノードを生成しない
6. WHEN 同一階層に同じ `title` のノードが既に存在する THEN system SHALL ノードの作成を許可する（タイトルの一意性は保証しない）

### Requirement 3: ノード間の移動（up / root / goto）

**User Story:** ユーザーとして、ツリー内の任意の位置に移動したい。これにより、過去の探索ポイントから別の方向へ掘り進められる。

#### Acceptance Criteria

1. WHEN `Session.Up()` を呼び出す AND 現在のノードがルートでない THEN system SHALL 現在のノードを親ノードに変更する
2. IF `Session.Up()` が呼び出される AND 現在のノードがルート THEN system SHALL エラーを返す（または何もせずエラーを返す）
3. WHEN `Session.Root()` を呼び出す THEN system SHALL 現在のノードをルートノードに変更する
4. WHEN `Session.Goto(idOrTitle)` を呼び出す AND 一致するノードが1つだけ存在する THEN system SHALL 現在のノードをそのノードに変更する
5. IF `Session.Goto(idOrTitle)` で一致するノードが見つからない THEN system SHALL `NotFound` エラーを返し、候補ノードのタイトル一覧を含める
6. IF `Session.Goto(title)` で同名ノードが複数存在する THEN system SHALL `Ambiguous` エラーを返し、候補ノードの ID 一覧を含める
7. WHEN `Goto` に整数 ID が渡される THEN system SHALL ID で厳密一致のみを試行する（タイトル検索は行わない）

### Requirement 4: ノードの編集（rename / memo / summary / messages）

**User Story:** ユーザーとして、既存ノードのタイトル・メモ・要約・会話ログを更新したい。これにより、知識ツリーを継続的にメンテナンスできる。

#### Acceptance Criteria

1. WHEN `Node.Rename(newTitle)` を呼び出す AND `newTitle` が非空 THEN system SHALL `title` を更新する
2. IF `Node.Rename(newTitle)` で `newTitle` が空または空白のみ THEN system SHALL エラーを返し、`title` を変更しない
3. WHEN `Node.SetMemo(text)` を呼び出す THEN system SHALL `memo` を引数の文字列で上書きする（空文字列も許可）
4. WHEN `Node.SetSummary(text)` を呼び出す THEN system SHALL `summary` を引数の文字列で上書きする
5. WHEN `Node.AppendMessage(role, content)` を呼び出す AND `role` が `"user"` または `"assistant"` THEN system SHALL `messages` の末尾に新しいメッセージを追加する
6. IF `Node.AppendMessage` の `role` が許可された値以外 THEN system SHALL エラーを返し、メッセージを追加しない

### Requirement 5: ノード削除（デフォルト / 再帰 / ルート禁止）

**User Story:** ユーザーとして、不要になったノードを削除したい。デフォルトでは子ノードは保持して親に繰り上げ、明示的に再帰削除を選んだ場合のみサブツリーごと消したい。ルートノードは誤って消したくない。

#### Acceptance Criteria

1. WHEN `Session.Delete(nodeId)` を呼び出す AND 対象ノードに子が存在する THEN system SHALL 子ノードの `parentId` を対象ノードの親 ID に更新し、対象ノードの親の `children` から対象ノードを除外し、子ノードの ID を親の `children` の末尾に追加する
2. WHEN `Session.Delete(nodeId)` を呼び出す AND 対象ノードに子が存在しない THEN system SHALL 親の `children` から対象ノードを除外し、対象ノードを破棄する
3. WHEN `Session.DeleteRecursive(nodeId)` を呼び出す THEN system SHALL 対象ノードとその全子孫ノードを破棄し、親の `children` から対象ノードを除外する
4. IF 削除対象がルートノード THEN system SHALL `Delete` および `DeleteRecursive` の両方でエラーを返す
5. WHEN 削除によって現在のノードが消滅する THEN system SHALL 現在のノードを「削除されたノードの親」に変更する
6. WHEN 削除によって現在のノードが消滅する AND 削除モードが再帰 AND 親自身も削除対象 THEN system SHALL 削除対象に含まれない最も近い祖先を現在のノードに設定する
7. IF `Session.Delete(nodeId)` または `DeleteRecursive(nodeId)` で対象 ID が存在しない THEN system SHALL `NotFound` エラーを返す

### Requirement 6: Session（集約ルート）の責務

**User Story:** ドメインの利用者として、ツリー全体を一つの `Session` オブジェクトとして扱いたい。これにより、ノード集合の整合性（ID一意性・親子関係の双方向整合）を Session 単位で担保できる。

#### Acceptance Criteria

1. WHEN 新しい `Session` を生成する THEN system SHALL ルートノードを1つ自動生成し、現在のノードをルートに設定し、`title` を「無題」（または引数で指定された文字列）で初期化する
2. WHEN ノードが追加される THEN system SHALL 新しい `id` を Session 内で一意に採番する（既存 ID と衝突しない）
3. WHEN `Session.SetTitle(newTitle)` を呼び出す AND `newTitle` が非空 THEN system SHALL Session のタイトルとルートノードのタイトルを同時に更新する
4. WHEN 任意のツリー操作後 THEN 親ノードの `children` に含まれる全ての ID は Session 内に存在し、対応する子ノードの `parentId` は親と一致する（双方向整合性）
5. WHEN `Session.CurrentNode()` を呼び出す THEN system SHALL 現在のノードへの参照を返す
6. WHEN `Session.FindByID(id)` または `FindByTitle(title)` を呼び出す THEN system SHALL 一致するノード（複数の場合はリスト）を返す

### Requirement 7: ツリーの走査と表現

**User Story:** Session の利用者として、ツリー構造を任意の順序で走査したい。これにより、TUI 表示やエクスポート、AI への送信用コンテキスト構築など、上位レイヤがツリーを自由に活用できる。

#### Acceptance Criteria

1. WHEN `Session.Walk(visitor)` を呼び出す THEN system SHALL ルートから深さ優先（pre-order）で全ノードに `visitor` を適用する
2. WHEN `Session.Children(nodeId)` を呼び出す THEN system SHALL 対象ノードの直接の子ノードのリストを `children` に格納された順序で返す
3. WHEN `Session.Path(nodeId)` を呼び出す THEN system SHALL ルートから対象ノードまでの祖先ノード列（ルートを含む、対象ノードを末尾とする）を返す
4. IF `Walk` / `Children` / `Path` の対象 ID が存在しない THEN system SHALL `NotFound` エラーを返す

## Non-Functional Requirements

### Code Architecture and Modularity

- **Single Responsibility Principle**: `Node` は自身の属性管理のみ、`Session` はツリー全体の整合性管理のみ、`Tree` 操作は Session のメソッドとして提供する
- **Modular Design**: ドメインパッケージ（例: `internal/domain/`）は標準ライブラリ以外の依存を持たない。HTTP・ファイルI/O・TUI 等への依存は禁止
- **Dependency Management**: 永続化やAI連携は Repository / Service インターフェースとして定義し、本 spec では具象実装を持たない（後続 spec で実装）
- **Clear Interfaces**: 公開APIは `Session` の公開メソッドと `Node` の公開メソッドに集約し、内部状態への直接アクセスは禁止する

### Testability (TDD 前提)

- すべての public メソッドは外部依存（時刻・ID生成）を注入可能とし、決定的にテストできること
  - 例: `clock func() time.Time` と `idGen func() int` を Session 生成時に渡せる
- ID生成ロジックは Session に隔離し、テストで連番を予測可能にする
- テーブル駆動テスト（Go標準）と `testify/assert` の併用を想定

### Performance

- 1セッションあたりノード数は最大 10,000 程度を想定。`FindByID` は O(1)、`FindByTitle` は O(N) で十分
- 走査・検索は再帰ではなくループで実装し、深いツリーでもスタックオーバーフローしない
- 不変な操作（`Children`, `Path`, `Walk`）はノードのコピーまたは読み取り専用ビューを返し、外部からの破壊的変更を防ぐ

### Reliability

- すべての状態変更操作はアトミック（中途半端な状態で例外で抜けない）であること。失敗時はエラーを返し、Session 内部状態は変更前のままを保つ
- 双方向整合性（`parentId` と `children` の対応）は全ての操作後に常に保たれること

### Usability (API 利用者視点)

- エラーは型付きエラー（例: `ErrNotFound`, `ErrAmbiguous`, `ErrRootForbidden`, `ErrInvalidTitle`）として返し、`errors.Is` で判定可能にする
- メソッド名・引数名は SPECIFICATION.md のテキストコマンド（`/dive`, `/branch`, `/up`, `/goto`, `/rename`, `/delete`）と1対1で対応させ、上位レイヤの実装を直感的にする
