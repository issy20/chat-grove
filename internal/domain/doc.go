// Package domain は chat-grove CLI の中核となる知識ツリーのドメインモデルを提供する。
//
// 本パッケージは標準ライブラリ以外への依存を持たず、ファイルI/O・HTTP・TUI から
// 完全に独立している。集約ルートとなる Session 型がツリー全体の整合性
// （ID 一意性・親子双方向整合）を保証し、Node 型は自身の属性管理に責任を持つ。
//
// # 主要な型
//
//   - [Session]: 知識ツリーの集約ルート。ノード集合を所有し、現在ノード位置と
//     ID 採番を管理する
//   - [Node]: ツリーの構成要素。タイトル・要約・メモ・会話ログを保持
//   - [Message]: ノードに記録される会話の1ターン
//   - [Role]: メッセージの発話主体（[RoleUser] または [RoleAssistant]）
//   - [NodeID]: ノードを一意識別する整数 ID
//
// # 利用パターン
//
// 典型的な使い方は以下の通り:
//
//  1. [NewSession] でセッションを開始（ルートノードが自動生成される）
//  2. [Session.Dive] で子ノード作成、[Session.Branch] で兄弟ノード作成
//  3. [Session.Up] / [Session.GoToRoot] / [Session.GoToID] / [Session.GoToTitle]
//     で位置移動
//  4. [Node.SetMemo] / [Node.SetSummary] / [Node.AppendMessage] で属性編集
//  5. [Session.Walk] / [Session.Children] / [Session.Path] で読み取り走査
//
// # テスト時の決定的制御
//
// [WithClock] と [WithIDGenerator] によって時刻と ID 採番を注入できる。
// 本番では [NewSession] のオプションを省略するとデフォルト（UTC 現在時刻、
// 1 始まり単調増加カウンタ）が使われる。
//
// # エラー処理
//
// 失敗系操作はすべて型付きエラーを返し、[errors.Is] で判定できる:
//
//   - [ErrInvalidTitle]: タイトルが空または空白のみ
//   - [ErrInvalidRole]: メッセージの role が不正
//   - [ErrNotFound]: ID / タイトルでノードが見つからない（[NotFoundError] が
//     候補タイトルを保持してラップする）
//   - [ErrAmbiguous]: 同名ノードが複数存在する（[AmbiguousError] が候補 ID を
//     保持してラップする）
//   - [ErrRootForbidden]: ルートに対して許可されない操作（兄弟作成・削除）
//   - [ErrAlreadyAtRoot]: ルートで [Session.Up] を呼び出した
package domain
