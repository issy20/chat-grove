# Requirements Document — config-management

## Introduction

Veer CLI の **設定値と API キーの永続化・取得・更新** を担うレイヤを定義する。
本 spec のスコープは、`~/.config/veer/config.json` (および同等の OS パス) と OS キーチェーンを併用した設定管理に限定する。

`SPECIFICATION.md` の以下のセクションを実現する:
- 「APIキー管理」(キーチェーン優先 + フォールバック)
- 「config.jsonの構造」
- 「APIキーの操作コマンド」(`veer config set/unset/get/verify`)

**スコープ外** (別 spec で扱う):
- AI プロバイダーへの実際の API 呼び出し (→ `provider-abstraction`)
- CLI のコマンドパース (Cobra 等) (→ `cli-commands`)
- アップデート通知 (→ `distribution`)

設計上の重要ポイント:
- **キーチェーン抽象** (`Keychain` インターフェース) を導入し、テスト時に in-memory 実装を注入できるようにする。本番では `zalando/go-keyring` を使う
- **ファイル抽象** は既存の `internal/persistence/fs.FS` を再利用 (二重実装を避ける)
- **Verifier インターフェース** をここで定義しておき、`provider-abstraction` spec で実装する (本 spec ではダミー実装で振る舞いを検証)

## Alignment with Product Vision

`SPECIFICATION.md` の以下のフローを Manager ベースで再現できるようにする:

```bash
veer config set provider claude
veer config set apikey.claude sk-ant-xxx
veer config get
veer config verify apikey.claude
veer config unset apikey.openai
```

CLI コマンド層 (`cli-commands` spec) は本 spec が提供する `Manager` を呼び出すだけで上記のすべてのコマンドを実現できることが目標。

## Requirements

### Requirement 1: 設定ファイルの読み書き

**User Story:** Manager の利用者として、`~/.config/veer/config.json` から現在の設定を読み込み、変更を保存したい。プロセスの突然終了でファイルが破損しない安全性も欲しい。

#### Acceptance Criteria

1. WHEN Manager が初期化される AND `config.json` が存在する THEN system SHALL JSON をパースして `Config` 構造体に反映する
2. WHEN Manager が初期化される AND `config.json` が存在しない THEN system SHALL デフォルト値で初期化された `Config` を返す (エラーなし、自動でファイル作成は行わない)
3. WHEN `config.json` の JSON が破損している THEN system SHALL `&CorruptedError{Path, Reason}` を返す (上位レイヤがユーザーに復旧を促せる)
4. WHEN Manager が `config.json` を保存する THEN system SHALL 一時ファイル (`*.tmp`) に書いてから `Rename` でアトミックに置き換える (部分書き込み防止)
5. WHEN `config.json` を新規作成する THEN system SHALL ファイルパーミッションを `0600` (所有者のみ読み書き可) に設定する
6. WHEN ベースディレクトリが存在しない THEN system SHALL `mkdir -p` 相当でパーミッション `0700` で作成する

### Requirement 2: 設定の構造とデフォルト値

**User Story:** 利用者として、未設定の項目には合理的なデフォルト値が適用されてほしい。設定ファイルを手動編集する場合も意図がわかる構造であってほしい。

#### Acceptance Criteria

1. WHEN `Config` 構造体を定義する THEN system SHALL 以下のトップレベル項目を持つ:
   - `Provider`: 現在のデフォルトプロバイダー名 (例: `"claude"`)
   - `Providers`: プロバイダー名 → `ProviderConfig` のマップ (OpenAI互換用)
   - `Session.MaxSessions`: 最大セッション数 (デフォルト 100)
   - `Session.AutoDeleteAfterDays`: 自動削除日数 (デフォルト 30)
   - `Update.Notify`: アップデート通知の有効化 (デフォルト true)
   - `Update.Interval`: チェック間隔 (デフォルト `"24h"`)
   - `Summary.Auto`: 自動要約生成 (デフォルト true)
   - `APIKeys`: フォールバック用 API キーマップ (キーチェーン不可時のみ使用)
2. WHEN `ProviderConfig` を定義する THEN system SHALL 以下を持つ: `Type` (例: `"openai-compat"`), `Endpoint` (URL), `Model` (モデル名), `APIKey` (任意のフォールバック)
3. WHEN `config.json` 中の項目が欠けている THEN system SHALL その項目だけデフォルト値を適用し、他の項目は読み込んだ値を保持する (部分マージ)
4. WHEN `Config` を JSON 化する THEN system SHALL `omitempty` を適切に使い、デフォルト値の項目は省略する (ファイルが小さく保たれる)
5. IF `Provider` 名が空または空白のみ THEN system SHALL Manager 初期化時にエラーを返す (デフォルト適用後の保証)

### Requirement 3: API キーの保存 (キーチェーン優先 + フォールバック)

**User Story:** ユーザーとして、API キーを安全に保存したい。OS キーチェーンが使える環境では使い、ヘッドレス環境では `config.json` に書く必要があれば、その旨が分かるよう警告を返してほしい。

#### Acceptance Criteria

1. WHEN `Manager.SetAPIKey(provider, key)` が呼ばれる THEN system SHALL まずキーチェーン抽象 (`Keychain.Set`) で保存を試みる
2. WHEN キーチェーン保存が成功する THEN system SHALL `SaveOutcome{UsedKeychain: true}` を返す
3. IF キーチェーン保存が失敗する (利用不可、ヘッドレス環境等) THEN system SHALL `config.json` の `APIKeys[provider]` フィールドに保存し、`SaveOutcome{UsedKeychain: false, FallbackUsed: true, Reason: <エラー理由>}` を返す
4. WHEN `config.json` フォールバック保存時 THEN system SHALL ファイルパーミッション `0600` を改めて確認・適用する
5. IF `provider` 名が空 OR `key` が空 THEN system SHALL `ErrInvalidArgument` を返し、保存を一切行わない
6. WHEN 同じ `provider` で再度 `SetAPIKey` が呼ばれる THEN system SHALL 既存の値を上書きする (設定変更のため)

### Requirement 4: API キーの取得

**User Story:** Manager の利用者として、保存先がキーチェーンでも config.json でも区別なく API キーを取得したい。

#### Acceptance Criteria

1. WHEN `Manager.GetAPIKey(provider)` が呼ばれる THEN system SHALL まずキーチェーン (`Keychain.Get`) を試みる
2. IF キーチェーンに該当キーがある THEN system SHALL その値を返す
3. IF キーチェーンに該当キーがない (or キーチェーン利用不可) THEN system SHALL `config.json` の `APIKeys[provider]` を確認し、あればその値を返す
4. IF どちらにも存在しない THEN system SHALL `&KeyNotSetError{Provider}` を返す (`errors.Is(err, ErrKeyNotSet)` で判定可能)
5. WHEN `provider` 名が空 THEN system SHALL `ErrInvalidArgument` を返す
6. WHEN 取得時にキーチェーンが内部エラーを返す (NotFound 以外) THEN system SHALL config.json フォールバックを試みた上で、最終的に取得できなければエラーを伝播する

### Requirement 5: API キーの削除

**User Story:** ユーザーとして、不要になった API キーを完全に削除したい (キーチェーンと config.json の両方から)。

#### Acceptance Criteria

1. WHEN `Manager.UnsetAPIKey(provider)` が呼ばれる THEN system SHALL キーチェーンと `config.json` の両方から該当キーを削除する
2. WHEN キーチェーンに該当キーがない THEN system SHALL エラーとせず削除を続行する (冪等)
3. WHEN config.json に該当キーがない THEN system SHALL エラーとせず処理を完了する (冪等)
4. WHEN 削除後 THEN system SHALL config.json を保存し直す (フォールバック値が残らないように)
5. IF キーチェーン削除が NotFound 以外のエラーを返す THEN system SHALL ラップしたエラーを返す
6. WHEN `provider` 名が空 THEN system SHALL `ErrInvalidArgument` を返す

### Requirement 6: 一般設定値の Get/Set/Unset

**User Story:** ユーザーとして、API キー以外の設定値 (プロバイダー名、モデル名、自動要約 ON/OFF など) を統一的に変更したい。

#### Acceptance Criteria

1. WHEN `Manager.SetProvider(name)` が呼ばれる THEN system SHALL `Config.Provider` を更新して保存する
2. WHEN `Manager.SetProviderConfig(name, ProviderConfig)` が呼ばれる THEN system SHALL `Config.Providers[name]` を更新して保存する
3. WHEN `Manager.SetSummaryAuto(bool)` が呼ばれる THEN system SHALL `Config.Summary.Auto` を更新して保存する
4. WHEN `Manager.UnsetProviderConfig(name)` が呼ばれる THEN system SHALL `Config.Providers` から該当エントリを削除して保存する
5. WHEN `Manager.Snapshot()` が呼ばれる THEN system SHALL 現在の `Config` のディープコピーを返す (呼び出し側が破壊しても Manager 内部状態に影響しない)
6. IF `SetProvider` で空文字列が渡される THEN system SHALL `ErrInvalidArgument` を返し、状態を変えない
7. WHEN `SetProviderConfig` の `ProviderConfig.Type` が認識できない値 THEN system SHALL `ErrInvalidArgument` を返す (現状は `"openai-compat"` のみ許可)

### Requirement 7: 全設定の表示 (マスク付き API キー)

**User Story:** ユーザーが `veer config get` を実行した際、設定の全体像を一覧で見たい。ただし API キーは漏洩防止のためマスクされた形で表示したい。

#### Acceptance Criteria

1. WHEN `Manager.Display()` が呼ばれる THEN system SHALL 各プロバイダーの API キー設定状態を以下の形式で表す `DisplayInfo` を返す:
   - 設定済み: マスク文字列 (例: `"sk-ant-...xxxx"` — 先頭6文字 + `...` + 末尾4文字)
   - 未設定: `"未設定"` 相当の sentinel 値
2. WHEN マスク対象のキー長が 10 文字未満 THEN system SHALL 全体をマスクする (例: `"********"`)
3. WHEN `DisplayInfo` を返す THEN system SHALL 現在のプロバイダー名・モデル設定・summary.auto などの非機密情報も含める
4. WHEN マスクロジックを呼び出す THEN system SHALL pure 関数として副作用なく動作する (ログ出力等は呼び出し側の責務)

### Requirement 8: API キー検証 (Verifier インターフェース)

**User Story:** ユーザーとして、保存した API キーが有効かを実際に AI プロバイダー側に問い合わせて確認したい。

#### Acceptance Criteria

1. WHEN `Verifier` インターフェースを定義する THEN system SHALL `Verify(ctx, provider, key) error` のみを持つ最小設計とする (実装は `provider-abstraction` spec)
2. WHEN `Manager.Verify(ctx, provider)` が呼ばれる THEN system SHALL 該当プロバイダーの API キーを `GetAPIKey` で取得し、`Verifier.Verify` に渡す
3. IF API キーが未設定 THEN system SHALL `&KeyNotSetError{Provider}` を返す
4. IF `Verifier` が `nil` (注入されていない) THEN system SHALL `ErrVerifierNotConfigured` を返す
5. WHEN `Verifier.Verify` がエラーを返す THEN system SHALL そのエラーをそのまま伝播する (上位レイヤが `errors.Is` で判定可能)

### Requirement 9: 抽象化と注入可能な依存

**User Story:** Manager の開発者として、テスト時にキーチェーン・ファイルシステム・時刻を差し替えたい。実 OS リソースに依存せず TDD サイクルを回したい。

#### Acceptance Criteria

1. WHEN Manager を生成する THEN system SHALL `Keychain` インターフェース (`Get/Set/Delete` の3メソッド) を注入可能とする
2. WHEN Manager を生成する THEN system SHALL ファイルシステム (`internal/persistence/fs.FS`) を注入可能とする
3. WHEN Manager を生成する THEN system SHALL `Verifier` インターフェース (Requirement 8 参照) を注入可能とする
4. WHEN 注入が省略される THEN system SHALL デフォルトで以下を使う: `zalando/go-keyring` ベースの実装、`fs.NewOS()`、`Verifier=nil` (`Verify` は `ErrVerifierNotConfigured` を返す)
5. WHEN テスト用に in-memory `Keychain` を提供する THEN system SHALL `keychain.NewMem()` (公開) として `internal/config/keychain` 等のサブパッケージから利用可能にする

## Non-Functional Requirements

### Code Architecture and Modularity

- **Single Responsibility Principle**:
  - `Config` 構造体定義と JSON 変換は `dto.go`
  - キーチェーン抽象は `internal/config/keychain/` サブパッケージ
  - `Manager` 本体は `manager.go`
  - エラー型は `errors.go`
- **Modular Design**: パッケージは `internal/config/` 配下に配置。サブパッケージとして `internal/config/keychain/` を切り出す
- **Dependency Management**: `domain` パッケージへの依存はなし。`internal/persistence/fs` への依存のみ (FS 抽象の再利用)
- **Clear Interfaces**: 公開 API は `Manager` 構造体のメソッド + `Keychain` / `Verifier` インターフェースに集約

### Testability (TDD 前提)

- すべての I/O は注入抽象 (`fs.FS` + `Keychain`) を経由し、in-memory 実装で 100% テスト可能であること
- 時刻に依存するロジックがあれば `Clock` を注入する (本 spec では時刻依存ロジックは少ないが、Update.Interval 関連で将来必要)

### Reliability

- **アトミック書き込み**: `config.json` は tmp + Rename で部分書き込みを防ぐ (persistence と同じパターン)
- **冪等性**: `UnsetAPIKey` は対象が存在しなくてもエラーを返さない
- **フォールバックの透明性**: キーチェーン失敗は警告 (`SaveOutcome.Reason`) として呼び出し側に伝える。サイレント フェイルしない

### Security

- **ファイルパーミッション**: config.json は `0600`、ベースディレクトリは `0700`
- **API キーマスク**: 表示時は先頭6 + 末尾4 のみ表示。完全マスク (短すぎるキー) も提供
- **Server に送信しない**: BYOK 方針なので、本 spec のコードは外部サーバーへ何も送らない (Verifier の API 呼び出しは AI プロバイダーへ直接)
- **キーチェーン優先**: 平文ファイル保存はフォールバック時のみ
- **パストラバーサル対策**: `provider` 名はキーチェーンとファイル両方の識別子になるため、英数字・ハイフン・アンダースコアのみ許可 (persistence の SessionID 検証と同じホワイトリスト)

### Compatibility

- 対応 OS: macOS (Keychain), Linux (SecretService), Windows (Credential Manager) — `zalando/go-keyring` で抽象化される
- 環境変数: `VEER_HOME` > `XDG_CONFIG_HOME` > `HOME/.config/veer` (Windows は `APPDATA/veer`) — persistence と同じ優先順位
- 設定ファイルバージョン: `config.json` 内に `version: 1` フィールドを持ち、将来のスキーマ進化に備える

### Usability (API 利用者視点)

- エラーは型付き (`ErrKeyNotSet`, `ErrInvalidArgument`, `ErrCorrupted`, `ErrVerifierNotConfigured`) で `errors.Is` 判定可能
- `Manager` のメソッドは「設定変更 → 即時保存」セマンティクスとする (利用者が `Save()` を毎回呼ぶ必要なし)
- `Snapshot()` でディープコピーを取得できるため、UI 表示用に状態を切り出す処理が単純化される
