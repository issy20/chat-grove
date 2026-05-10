# Design Document — config-management

## Overview

Veer CLI の設定値と API キーを管理する `internal/config` パッケージを実装する。`Manager` を中心とした2層 (ストレージ抽象 + ビジネスロジック) 構成で、本番では OS キーチェーン (`zalando/go-keyring`) と `~/.config/veer/config.json` を併用、テストでは in-memory 実装を注入することで実 OS リソースゼロでの検証を可能にする。

`provider-abstraction` spec との境界として `Verifier` インターフェースを本 spec で先に定義し、本 spec ではダミー実装で挙動を検証する (依存方向: provider → config)。

## Steering Document Alignment

### Technical Standards (tech.md)

steering ドキュメント未作成のため `SPECIFICATION.md` および Go コミュニティ標準に準拠:

- `encoding/json` で JSON シリアライズ。`omitempty` でデフォルト値を省略
- アトミック書き込み: 一時ファイル + `os.Rename` (persistence と同じ)
- `zalando/go-keyring v0.x` を本番のキーチェーンライブラリとして使用
- エラーは sentinel + ラップ型で `errors.Is/As` 判定可能
- `testify/assert` + `testify/require` でテーブル駆動テスト

### Project Structure (structure.md)

steering ドキュメント未作成。`SPECIFICATION.md` の Clean Architecture と既存 spec の構成に準拠:

```
veer/
└── internal/
    ├── domain/                  # 既存
    ├── persistence/             # 既存
    │   └── fs/                  # 本 spec で再利用
    └── config/                  # 本 spec のスコープ
        ├── doc.go
        ├── errors.go            # 型付きエラー
        ├── dto.go               # Config / ProviderConfig 構造体 + デフォルト
        ├── validation.go        # provider 名検証 (ホワイトリスト)
        ├── mask.go              # API キーマスク (pure 関数)
        ├── store.go             # config.json の Load / Save (atomic)
        ├── manager.go           # Manager 本体
        ├── verifier.go          # Verifier インターフェース
        ├── options.go           # Functional Options
        ├── *_test.go
        └── keychain/
            ├── doc.go
            ├── keychain.go      # Keychain インターフェース + sentinel
            ├── os_keychain.go   # zalando/go-keyring 実装
            ├── mem_keychain.go  # テスト用 in-memory 実装
            └── *_test.go
```

## Code Reuse Analysis

### Existing Components to Leverage

- **`internal/persistence/fs.FS`**: ファイルシステム抽象を再利用。`Manager` は `fs.NewOS()` をデフォルトで使い、テストでは `fs.NewMem()` を注入
- **`internal/persistence/fs.NewOS()` / `fs.NewMem()`**: 本番/テスト用の FS 実装をそのまま使用
- **持ち込み: `writeAtomic` パターン**: persistence の実装と同じロジックを内部ヘルパとして再実装 (`writeAtomic` は persistence で package-private なため、共通化は将来の refactor に委ねる)
- **持ち込み: `resolveDefaultBaseDir` ロジック**: persistence と同じ優先順位 (`VEER_HOME` > `XDG_CONFIG_HOME` > `HOME/.config/veer`、Windows は `APPDATA/veer`)。コードの重複だが小さく独立性を優先

### External Dependencies (新規追加)

- `github.com/zalando/go-keyring`: macOS Keychain / Linux SecretService / Windows Credential Manager の統一抽象。本 spec の `keychain/os_keychain.go` でラップし、テストからは `keychain.NewMem()` で代替

### Integration Points

- **`provider-abstraction` spec (未着手)**: 本 spec で定義する `Verifier` インターフェースを実装する。本 spec はインターフェース定義 + nil ハンドリング + ダミー実装でのテストまで
- **`cli-commands` spec (未着手)**: `Manager` のメソッドを呼び出して `veer config set/get/unset/verify` コマンドを実装する
- **`persistence` spec (既存)**: 直接の依存なし (Session 永続化と設定管理は独立)

## Architecture

`Manager` が中央にあり、2つの抽象 (`Keychain` + `fs.FS`) と 1つの注入可能な依存 (`Verifier`) を介してストレージと検証ロジックに接続する。

### Modular Design Principles

- **Single File Responsibility**:
  - `dto.go` — Config 構造体と JSON タグ、デフォルト値生成
  - `validation.go` — 入力値検証 (provider 名)
  - `mask.go` — API キーマスク (pure 関数)
  - `store.go` — config.json の I/O (アトミック書き込み + デフォルトマージ)
  - `manager.go` — Manager 公開 API + ビジネスロジック
  - `verifier.go` — Verifier インターフェース
  - `options.go` — Functional Options
  - `errors.go` — sentinel + ラップ型
- **Component Isolation**: `keychain/` サブパッケージは Manager から独立、標準ライブラリ + go-keyring のみに依存
- **Service Layer Separation**: Manager (ビジネスロジック) → store (ファイルI/O) + keychain (キーストア) → 抽象実装 (OSFS, memFS, OSKeychain, MemKeychain)

### 依存関係図

```mermaid
graph TD
    Manager[manager.go: Manager]
    Store[store.go: load/save]
    DTO[dto.go: Config struct + defaults]
    Validation[validation.go: provider 名検証]
    Mask[mask.go: API キーマスク]
    Verifier[verifier.go: Verifier interface]
    Errors[errors.go: 型付きエラー]
    Options[options.go: Options]
    KCInterface[keychain/keychain.go: Keychain interface]
    KCOS[keychain/os_keychain.go: zalando 実装]
    KCMem[keychain/mem_keychain.go: テスト用]
    FS["persistence/fs: FS interface (再利用)"]

    Manager --> Store
    Manager --> KCInterface
    Manager --> Verifier
    Manager --> Mask
    Manager --> Validation
    Manager --> Errors
    Manager --> Options
    Store --> DTO
    Store --> FS
    KCOS --> KCInterface
    KCMem --> KCInterface

    Provider["[future] provider-abstraction"] -.->|implements| Verifier
    CLI["[future] cli-commands"] -.->|uses| Manager

    style Manager fill:#e3f2fd
    style Store fill:#e3f2fd
    style KCInterface fill:#fff3e0
    style Verifier fill:#fff3e0
    style FS fill:#e8f5e8
    style Provider fill:#f5f5f5,stroke-dasharray: 5 5
    style CLI fill:#f5f5f5,stroke-dasharray: 5 5
```

## Components and Interfaces

### Component 1: `Config` / `ProviderConfig` (DTO)

- **Purpose**: 設定の永続表現と Go の型を結ぶ
- **Interfaces**:
  ```go
  type Config struct {
      Version   int                       `json:"version"`
      Provider  string                    `json:"provider,omitempty"`
      Providers map[string]ProviderConfig `json:"providers,omitempty"`
      Session   SessionConfig             `json:"session,omitempty"`
      Update    UpdateConfig              `json:"update,omitempty"`
      Summary   SummaryConfig             `json:"summary,omitempty"`
      APIKeys   map[string]string         `json:"apiKeys,omitempty"` // フォールバック専用
  }

  type ProviderConfig struct {
      Type     string `json:"type"`               // 現状は "openai-compat" のみ許可
      Endpoint string `json:"endpoint,omitempty"`
      Model    string `json:"model,omitempty"`
      APIKey   string `json:"apiKey,omitempty"`   // フォールバック専用
  }

  type SessionConfig struct {
      MaxSessions         int `json:"maxSessions,omitempty"`
      AutoDeleteAfterDays int `json:"autoDeleteAfterDays,omitempty"`
  }

  type UpdateConfig struct {
      Notify   bool   `json:"notify"`
      Interval string `json:"interval,omitempty"`
  }

  type SummaryConfig struct {
      Auto bool `json:"auto"`
  }

  func defaultConfig() Config  // Version=1, Session=100/30, Update=true/24h, Summary=true
  ```

### Component 2: `Keychain` インターフェース

- **Purpose**: OS キーチェーン操作の抽象。本番は `zalando/go-keyring`、テストは `MemKeychain`
- **Interfaces** (パッケージ `internal/config/keychain`):
  ```go
  type Keychain interface {
      Get(provider string) (string, error)  // 未設定は ErrNotInKeychain
      Set(provider, key string) error
      Delete(provider string) error          // 未設定でもエラーを返さない (冪等)
  }

  var (
      ErrNotInKeychain = errors.New("keychain: key not found")
      ErrUnavailable   = errors.New("keychain: not available")
  )

  func NewOS() Keychain   // zalando/go-keyring ラッパ
  func NewMem() Keychain  // sync.RWMutex 付きの map ベース実装
  ```
- **設計意図**:
  - `Service` 名は固定 (`"veer"`) として OS 内で識別
  - `Get` の未発見は `ErrNotInKeychain` を返す (zalando の挙動を統一)
  - 一般的な失敗 (バックエンド利用不可) は `ErrUnavailable` でラップ

### Component 3: `Manager`

- **Purpose**: 公開 API。Config を保持し、すべての操作のエントリポイント
- **Interfaces**:
  ```go
  type Manager struct {
      cfg      Config
      baseDir  string
      filesys  fs.FS
      keystore keychain.Keychain
      verifier Verifier  // nil 可能
  }

  func New(opts ...Option) (*Manager, error)

  // メタデータ
  func (m *Manager) Snapshot() Config

  // プロバイダー設定
  func (m *Manager) SetProvider(name string) error
  func (m *Manager) GetProvider() string
  func (m *Manager) SetProviderConfig(name string, pc ProviderConfig) error
  func (m *Manager) UnsetProviderConfig(name string) error

  // 一般設定
  func (m *Manager) SetSummaryAuto(v bool) error

  // API キー
  func (m *Manager) SetAPIKey(provider, key string) (SaveOutcome, error)
  func (m *Manager) GetAPIKey(provider string) (string, error)
  func (m *Manager) UnsetAPIKey(provider string) error

  // 表示
  func (m *Manager) Display() DisplayInfo

  // 検証
  func (m *Manager) Verify(ctx context.Context, provider string) error
  ```

### Component 4: `SaveOutcome` / `DisplayInfo`

- **Purpose**: API キー保存結果と表示用データを表す値型
- **Interfaces**:
  ```go
  type SaveOutcome struct {
      UsedKeychain bool
      FallbackUsed bool
      Reason       string  // フォールバック理由 (キーチェーンエラーメッセージ等)
  }

  type DisplayInfo struct {
      Provider     string
      Providers    map[string]ProviderConfig  // APIKey は除外したコピー
      Summary      SummaryConfig
      APIKeyStatus map[string]APIKeyStatus    // provider 名 → ステータス
  }

  type APIKeyStatus struct {
      Set         bool
      Masked      string  // "sk-ant-...xxxx" 形式、未設定なら ""
      StorageType string  // "keychain" / "config" / "" (未設定)
  }
  ```

### Component 5: `Verifier` インターフェース

- **Purpose**: API キーが有効かを実プロバイダーに問い合わせる抽象。実装は別 spec
- **Interfaces**:
  ```go
  type Verifier interface {
      Verify(ctx context.Context, provider, key string) error
  }
  ```
- **本 spec での扱い**: `Verifier=nil` のとき `Manager.Verify` は `ErrVerifierNotConfigured` を返す。テストでは `verifierFunc` (関数型 → インターフェース変換) を使ってモック化

### Component 6: `errors.go`

```go
var (
    ErrKeyNotSet             = errors.New("config: api key not set")
    ErrInvalidArgument       = errors.New("config: invalid argument")
    ErrCorrupted             = errors.New("config: file corrupted")
    ErrVerifierNotConfigured = errors.New("config: verifier not configured")
    ErrInvalidProvider       = errors.New("config: invalid provider name")
)

type CorruptedError struct {
    Path   string
    Reason string
}
func (e *CorruptedError) Error() string
func (e *CorruptedError) Unwrap() error  // → ErrCorrupted

type KeyNotSetError struct {
    Provider string
}
func (e *KeyNotSetError) Error() string
func (e *KeyNotSetError) Unwrap() error  // → ErrKeyNotSet

type InvalidProviderError struct {
    Name string
}
func (e *InvalidProviderError) Error() string
func (e *InvalidProviderError) Unwrap() error  // → ErrInvalidProvider
```

### Component 7: Functional Options (`options.go`)

```go
type Option func(*config)

type config struct {
    baseDir  string
    fs       fs.FS
    keystore keychain.Keychain
    verifier Verifier
}

func WithBaseDir(path string) Option
func WithFS(f fs.FS) Option
func WithKeychain(k keychain.Keychain) Option
func WithVerifier(v Verifier) Option

// 内部
func defaultManagerConfig() config  // OS FS + OS keychain + nil verifier
func resolveDefaultBaseDir(env func(string) string, goos string) (string, error)
```

`New(opts ...Option) (*Manager, error)` のロジック:
1. `defaultManagerConfig()` を取得
2. `opts` を順次適用
3. `baseDir` が未指定なら `resolveDefaultBaseDir(os.Getenv, runtime.GOOS)` で解決
4. `MkdirAll(baseDir, 0700)`
5. `loadOrDefault()` で `config.json` を読む (なければデフォルト Config)
6. `Manager` を返す

## Data Models

### `config.json` 例

```json
{
  "version": 1,
  "provider": "claude",
  "providers": {
    "groq": {
      "type": "openai-compat",
      "endpoint": "https://api.groq.com/openai/v1",
      "model": "llama-3.3-70b-versatile"
    },
    "ollama": {
      "type": "openai-compat",
      "endpoint": "http://localhost:11434/v1",
      "model": "llama3.2",
      "apiKey": "ollama"
    }
  },
  "session": {
    "maxSessions": 100,
    "autoDeleteAfterDays": 30
  },
  "update": {
    "notify": true,
    "interval": "24h"
  },
  "summary": {
    "auto": true
  }
}
```

### デフォルト値

| 項目 | デフォルト |
|---|---|
| `Version` | `1` |
| `Provider` | `""` (要設定。Manager 初期化はエラーにしない、要件 2.5 の軽微な逸脱) |
| `Providers` | 空マップ |
| `Session.MaxSessions` | `100` |
| `Session.AutoDeleteAfterDays` | `30` |
| `Update.Notify` | `true` |
| `Update.Interval` | `"24h"` |
| `Summary.Auto` | `true` |
| `APIKeys` | nil (フォールバック使用時のみ作成) |

> **要件 2.5 からの軽微な逸脱**: 「Provider 名が空ならエラー」を Manager 初期化時に適用すると初回起動が必ず失敗する (config.json がないため)。実用上、初回起動を許容し `SetProvider` 呼び出し時のみバリデーションするのが自然。`GetProvider()` が空文字列を返したときに上位レイヤ (CLI) が「プロバイダー未設定」を案内すれば良い。

### キーチェーンの内部キー

`zalando/go-keyring` は `(service, user)` の2タプルでアイテムを識別する:
- service: 固定 `"veer"`
- user: provider 名 (例: `"claude"`, `"openai"`, `"groq"`)

これにより `keyring.Get("veer", "claude")` が API キーを返す。

## Error Handling

### Error Scenarios

1. **`config.json` が破損 (JSON パース失敗)**
   - **Handling**: `&CorruptedError{Path, Reason}` を返す。Manager 初期化は失敗
   - **User Impact**: CLI が「設定ファイルが破損しています。バックアップを取って削除してください」と表示

2. **キーチェーン保存失敗 (ヘッドレス・利用不可)**
   - **Handling**: config.json にフォールバック保存し、`SaveOutcome{FallbackUsed: true, Reason: ...}` を返す (理由はキーチェーンエラーメッセージ)
   - **User Impact**: CLI が「⚠ キーチェーンが利用できません。config.json に保存します」と警告

3. **API キー未設定での `GetAPIKey` / `Verify`**
   - **Handling**: `&KeyNotSetError{Provider}` を返す
   - **User Impact**: 「指定されたプロバイダーの API キーが設定されていません。`veer config set apikey.PROVIDER KEY` で設定してください」

4. **空または不正な provider 名**
   - **Handling**: `&InvalidProviderError{Name}` を返す。ファイル/キーチェーン操作は一切行わない
   - **User Impact**: CLI が入力例を示してエラー表示

5. **`Verifier=nil` での `Verify` 呼び出し**
   - **Handling**: `ErrVerifierNotConfigured` を返す
   - **User Impact**: 内部設定ミス。CLI 層で `WithVerifier(...)` を渡し忘れている

6. **書き込み失敗 (権限・ディスクフル)**
   - **Handling**: `fmt.Errorf("...: %w", err)` でラップ。`*.tmp` は best-effort で削除
   - **User Impact**: 「設定保存に失敗しました」と理由付きで表示

### アトミック性の保証

すべての変更操作は内部的に「事前バリデーション → メモリ更新 → ディスク保存」の3段で、保存に失敗したら**メモリ状態もロールバック**する:

```go
func (m *Manager) SetProvider(name string) error {
    if err := validateProviderName(name); err != nil { return err }
    prev := m.cfg.Provider
    m.cfg.Provider = name
    if err := m.save(); err != nil {
        m.cfg.Provider = prev  // ロールバック
        return err
    }
    return nil
}
```

## Testing Strategy

### 開発手法: t_wada 流 TDD

各タスクで Red → Green → Refactor。Test cases リストから1件ずつ消化。

### Unit Testing

すべて in-memory FS + in-memory Keychain で完結し、実 OS リソースゼロ。

- **テストヘルパ**:
  ```go
  func newTestManager(t *testing.T) (*config.Manager, *fs.MemFS, keychain.Keychain) {
      t.Helper()
      memfs := fs.NewMem()
      memkc := keychain.NewMem()
      m, err := config.New(
          config.WithBaseDir("/test"),
          config.WithFS(memfs),
          config.WithKeychain(memkc),
      )
      require.NoError(t, err)
      return m, memfs, memkc
  }
  ```

### Key Test Cases (テストリストの種)

各 Requirement に対応する代表テスト観点:

- **DTO**: defaultConfig の値、JSON round-trip、omitempty 動作
- **Validation**: 空・slash・null byte・unicode 等を網羅
- **Mask**: 通常の API キー / 短すぎるキー / 空文字
- **Store**: load 成功 / ファイルなしでデフォルト / JSON 破損で ErrCorrupted / save アトミック / 0600 パーミッション
- **Keychain**:
  - MemKeychain の Get/Set/Delete 基本動作
  - OSKeychain は `t.Skip` 可能なスモークテストに留める (CI 環境差異を考慮)
- **Manager API キー**:
  - SetAPIKey でキーチェーン成功 → SaveOutcome.UsedKeychain=true
  - SetAPIKey でキーチェーン失敗 → config.json フォールバック
  - GetAPIKey: keychain → config.json の優先順位
  - UnsetAPIKey は両方から消す + 冪等
- **Manager 一般設定**:
  - SetProvider/SetProviderConfig/SetSummaryAuto がディスクに反映される
  - Snapshot がディープコピーで返り、変更しても Manager 内部状態に影響しない
- **Display**: マスク済みキー、StorageType の正確性
- **Verify**: nil Verifier でエラー / モック Verifier で呼び出し検証

### Integration Testing

本 spec のスコープでは、in-memory での round-trip テスト:
- Manager 初期化 → SetAPIKey → 別 Manager 初期化 → GetAPIKey で一致

実 OS Keychain のテストは `internal/config/keychain/os_keychain_test.go` で `t.Skip` 可能な smoke test とする。CI で keychain が無効化されている環境では skip。

### End-to-End Testing

本 spec のスコープ外 (CLI 統合は `cli-commands` で実施)。

### カバレッジ目標

- `internal/config/` 全体で 95% 以上
- `internal/config/keychain/mem_keychain.go` は 100%
- `internal/config/keychain/os_keychain.go` は smoke test のみ (実環境依存のため到達できない分岐は許容)
