// Package config は chat-grove CLI の設定値と API キーを管理するレイヤを提供する。
//
// 設定の物理レイアウトは `<baseDir>/config.json` (パーミッション 0600) と
// OS キーチェーン (zalando/go-keyring 経由) の 2 ストレージで構成される。
// API キーは原則キーチェーンに保存されるが、利用不可な環境では config.json
// の `apiKeys` フィールドにフォールバックする。
//
// # 主要な型
//
//   - [Manager]      : 全操作のエントリポイント。設定読み書きとキー管理を提供
//   - [Config]       : ディスク上の設定 DTO ([Manager.Snapshot] で取得)
//   - [DisplayInfo]  : 表示用に整形されたスナップショット (秘密情報をマスク)
//   - [SaveOutcome]  : [Manager.SetAPIKey] の保存結果メタデータ
//   - [Verifier]     : API キー検証の境界 interface (実装は別パッケージで注入)
//
// # 利用パターン
//
// 本番では引数なしの [New] で OS 既定の baseDir + OS Keychain が選択される。
// テストでは [WithFS] / [WithKeychain] / [WithBaseDir] で in-memory 実装を
// 注入することで実 I/O ゼロでの検証ができる。
//
//	// 本番
//	m, err := config.New()
//	// テスト
//	m, err := config.New(
//	    config.WithBaseDir("/tmp/test"),
//	    config.WithFS(persistencefs.NewMem()),
//	    config.WithKeychain(keychain.NewMem()),
//	)
//
// # ベースディレクトリの解決優先順位
//
//  1. [WithBaseDir] で明示指定
//  2. 環境変数 CHATGROVE_HOME (全 OS 共通)
//  3. Windows: APPDATA/chat-grove
//  4. その他: XDG_CONFIG_HOME/chat-grove または HOME/.config/chat-grove
//
// # エラー一覧
//
// 公開 sentinel と対応するラップ型 (errors.Is で判定可能):
//
//   - [ErrKeyNotSet]             ([*KeyNotSetError])     : API キー未設定
//   - [ErrInvalidArgument]                                : 引数不正 (空文字等)
//   - [ErrInvalidProvider]       ([*InvalidProviderError]): provider 名検証失敗
//   - [ErrCorrupted]             ([*CorruptedError])     : config.json 破損
//   - [ErrIO]                                             : I/O エラー (read/write/rename)
//   - [ErrVerifierNotConfigured]                          : Verifier 未注入で Verify
//
// # 並行性
//
// [Manager] は単一 goroutine からのアクセスを前提とする (CLI 想定)。
// 複数 goroutine から同時に変更する場合は呼び出し側で排他制御を行うこと。
package config
