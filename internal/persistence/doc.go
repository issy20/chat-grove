// Package persistence は domain パッケージで構築した知識ツリー (Session/Node) を
// ローカルファイルシステムに保存・復元するレイヤを提供する。
//
// すべての I/O は [internal/persistence/fs.FS] 抽象を経由するため、テストでは
// [internal/persistence/fs.NewMem] を注入し実 I/O ゼロでカバレッジを取れる。
//
// # 主要な型
//
//   - [Repository]: 永続化操作の公開インターフェース
//     (NewSessionID/SaveSession/LoadSession/DeleteSession/ListSessions/Cleanup)
//   - [SessionSummary]: ListSessions が返す軽量メタデータ
//   - [CleanupPolicy]: Cleanup の削除条件 (MaxSessions / MaxAge)
//
// # 利用パターン
//
//  1. [NewFileRepository] で Repository を生成 (Functional Options で注入)
//  2. [Repository.NewSessionID] で衝突しないセッション ID を払い出し
//  3. [Repository.SaveSession] でセッションをディスクに同期
//  4. [Repository.LoadSession] でディスクから復元 (整合性検証込み)
//  5. [Repository.ListSessions] で一覧、[Repository.DeleteSession] で削除
//  6. [Repository.Cleanup] で古いセッションを定期的に整理
//
// # テスト時の決定的制御
//
//   - [WithFS]: in-memory FS 注入で実 I/O 不要
//   - [WithClock]: 時刻を固定
//   - [WithRandomSource]: SessionID の乱数源を固定 (テストで再現可能な ID)
//
// # ファイルレイアウト
//
//	<baseDir>/
//	└── sessions/
//	    └── <sessionID>/
//	        ├── session.json    -- メタデータ + version: 1
//	        └── nodes/
//	            ├── node_1.json
//	            ├── node_2.json
//	            └── ...
//
// # ベースディレクトリの解決優先順位
//
//  1. CHATGROVE_HOME 環境変数 (全 OS 共通、最優先)
//  2. Windows: APPDATA/chat-grove
//  3. macOS / Linux: XDG_CONFIG_HOME/chat-grove
//  4. macOS / Linux: HOME/.config/chat-grove
//
// # エラー処理
//
// 失敗系操作はすべて型付きエラーを返し、[errors.Is] で判定できる:
//
//   - [ErrNotFound]: セッションが見つからない ([NotFoundError] でラップされ
//     SessionID を保持)
//   - [ErrCorrupted]: JSON 破損や整合性違反 ([CorruptedError] で Reason を保持)
//   - [ErrInvalidID]: パストラバーサル等の不正 ID ([InvalidIDError])
//   - [ErrIO]: ディスク I/O 失敗 (一時ファイル残骸は best-effort で削除される)
package persistence
