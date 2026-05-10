# Design Document — provider-abstraction

## Overview

`internal/provider` パッケージ群は、Veer CLI が AI プロバイダーと通信する
すべての HTTP I/O を集約する。上位レイヤ (CLI / TUI) は `Provider`
インターフェース 1 本だけを意識すれば、Claude / OpenAI / Gemini /
OpenAI 互換 (Ollama / Groq / カスタム) のいずれともやりとりできる。

本パッケージは `config-management` で定義した `config.Verifier` インター
フェースを実装し、`config.Manager` に注入されることで `veer config verify`
コマンドを成立させる役割も担う。

## Code Reuse Analysis

### 既存コンポーネントの活用

- **`internal/config.Manager`**: 現在のプロバイダー名 (`GetProvider()`)、
  ProviderConfig (`Snapshot().Providers[name]`)、API キー (`GetAPIKey(name)`) の
  読み取り元。本 spec のコードからは `ConfigSource` という最小インターフェースを
  通して依存し、テストで容易にスタブ化する。
- **`internal/config.Verifier`**: 本 spec の `registry.NewVerifier()` がこの
  インターフェースを実装し、`config.WithVerifier(...)` で Manager に注入される。
- **`internal/config.KeyNotSetError` / `ErrKeyNotSet`**: API キー取得失敗時に
  そのまま伝播させる (新規エラー型は作らない)。

### 統合ポイント

- **設定ストア**: `config.Manager` から provider 設定とキーを読む。本 spec は
  設定の永続化を一切行わない (責務分離)。
- **HTTP**: 標準 `net/http` を使う。`HTTPDoer` インターフェース経由で注入し、
  テストでは `httptest.NewServer` のレスポンスをスタブ。

## Architecture

### モジュラ設計原則

- **Single Responsibility**: 各サブパッケージは「1 プロバイダーの DTO + クライアント」
  または「横断的責務 1 つ」に限定
- **依存方向**: 矢印は import の向き。循環は厳禁

```
                ┌──────────────────────────────┐
                │  config (既存)               │
                │   - Verifier interface       │
                │   - Manager                  │
                └──────────────▲──────────────┘
                               │
                               │ implements
                               │
                ┌──────────────┴──────────────┐
                │  provider/registry          │
                │   - Registry                │
                │   - NewVerifier             │
                │   - DefaultRegistry         │
                └──────────────┬──────────────┘
                               │ imports
        ┌──────────┬───────────┼───────────┬──────────┐
        ▼          ▼           ▼           ▼          ▼
 ┌──────────┐ ┌─────────┐ ┌──────────┐ ┌────────────┐
 │ /claude  │ │ /openai │ │ /gemini  │ │/openaicompat│
 └─────┬────┘ └────┬────┘ └─────┬────┘ └──────┬─────┘
       │           │            │             │
       └───────────┴────────────┴─────────────┘
                               │ imports
                               ▼
                ┌──────────────────────────────┐
                │  provider (top level)        │
                │   - Provider interface       │
                │   - ChatRequest/Response     │
                │   - HTTPDoer                 │
                │   - errors (sentinels +      │
                │     ProviderError)           │
                │   - prompt.go (BuildSystem-  │
                │     Prompt, TreeView)        │
                │   - summary.go (Summarize)   │
                └──────────────────────────────┘
```

### パッケージ配置

```
internal/provider/
├── doc.go               // パッケージ概要
├── provider.go          // Provider, ChatRequest/Response, Message
├── http.go              // HTTPDoer interface + デフォルト http.Client 構築
├── errors.go            // sentinels + ProviderError + ヘルパ
├── prompt.go            // BuildSystemPrompt, TreeView, NodeContext
├── summary.go           // Summarize(p Provider, ctx, msgs) → string
├── doc_test.go etc.
│
├── claude/
│   ├── claude.go        // claude.New + 内部 client
│   ├── dto.go           // Anthropic Messages API の DTO
│   └── *_test.go
│
├── openai/
│   ├── openai.go
│   ├── dto.go
│   └── *_test.go
│
├── gemini/
│   ├── gemini.go
│   ├── dto.go
│   └── *_test.go
│
├── openaicompat/
│   ├── openaicompat.go  // 汎用 OpenAI 互換クライアント
│   ├── dto.go           // openai/dto.go と同形式 (敢えてコピーで独立)
│   └── *_test.go
│
└── registry/
    ├── registry.go      // Registry struct + DefaultRegistry
    ├── verifier.go      // NewVerifier (config.Verifier 実装)
    └── *_test.go
```

**設計判断**:
- 4 プロバイダーは各サブパッケージに分割。1 つのファイルで 4 種を扱うと
  巨大化し、テストの絞り込みもしづらくなるため
- `openaicompat` は OpenAI と DTO 形状が同じだが、片方を共通化すると
  「OpenAI native のリクエストヘッダ違い」のような細かな差異が混入時に
  両方を壊しやすくなるため、初期実装ではコピー独立で開始 (DRY より独立性優先)
- `Registry` は別サブパッケージ (`registry`) に置く。これによりトップレベル
  `provider` パッケージはサブパッケージを import せず、DTO 型/共通インター
  フェースの「contract」レイヤとして純粋に保てる

## Components and Interfaces

### Component 1: `Provider` インターフェース (top-level)

- **Purpose**: AI プロバイダーへの問い合わせの統一ファサード
- **Interfaces**:
  ```go
  type Provider interface {
      Chat(ctx context.Context, req ChatRequest) (ChatResponse, error)
      Name() string
  }

  type ChatRequest struct {
      System         string    // system prompt
      Messages       []Message // 会話ログ
      Model          string    // 空なら provider デフォルト
      MaxTokens      int       // 0 なら provider デフォルト
      GenerateTitle  bool      // true で sessionTitle 抽出を試みる
  }

  type Message struct {
      Role    string  // "user" | "assistant"
      Content string
  }

  type ChatResponse struct {
      Reply        string  // モデル本文
      SessionTitle string  // GenerateTitle=true 時のみ非空
  }
  ```
- **Dependencies**: なし (純粋な型定義)
- **Reuses**: なし

### Component 2: `HTTPDoer` インターフェース + デフォルトクライアント

- **Purpose**: HTTP I/O を抽象化しテスト可能にする
- **Interfaces**:
  ```go
  type HTTPDoer interface {
      Do(*http.Request) (*http.Response, error)
  }

  // デフォルト http.Client を生成 (timeout, リダイレクト禁止)
  func NewHTTPClient() *http.Client
  ```
- **Dependencies**: `net/http`
- **Reuses**: なし

### Component 3: エラー型 (`errors.go`)

- **Purpose**: 上位レイヤでの型安全な判別
- **Interfaces**:
  ```go
  // Sentinel
  var (
      ErrAuth              = errors.New("provider: authentication failed")
      ErrRateLimit         = errors.New("provider: rate limit exceeded")
      ErrServer            = errors.New("provider: server error")
      ErrNetwork           = errors.New("provider: network error")
      ErrMalformedResponse = errors.New("provider: malformed response")
      ErrUnknownProvider   = errors.New("provider: unknown provider")
  )

  // 詳細ラップ型
  type ProviderError struct {
      Provider   string  // "claude" / "openai" / etc.
      Code       error   // 上記 sentinel のいずれか (Unwrap 対象)
      StatusCode int     // 0 ならネットワーク前段
      Message    string  // ユーザ向けメッセージ (API キー本体は含めない)
  }

  func (e *ProviderError) Error() string
  func (e *ProviderError) Unwrap() error  // → e.Code

  // ヘルパ: HTTP ステータス → sentinel
  func classifyStatus(status int) error
  ```
- **Dependencies**: 標準 `errors` / `fmt`
- **Reuses**: なし

### Component 4: System prompt builder (`prompt.go`)

- **Purpose**: ツリー構造 + 要約 + 現在ノードを system prompt 文字列に変換
- **Interfaces**:
  ```go
  type TreeView struct {
      Root TreeNode
  }

  type TreeNode struct {
      ID       int
      Title    string
      Summary  string  // 空可
      Children []TreeNode
  }

  type NodeContext struct {
      Title string
      Memo  string  // 空可
  }

  // BuildSystemPrompt はツリー全体の概観 + 現在ノードのメタデータを
  // system prompt 形式で文字列化する。
  func BuildSystemPrompt(tree TreeView, current NodeContext) string
  ```
- **Dependencies**: なし (pure 関数)
- **Reuses**: なし
- **メモ**: `domain` パッケージの `Session` / `Node` から `TreeView` /
  `NodeContext` への変換は、本 spec ではなく将来 `cli-commands` / `tui` で
  実装する。本 spec は「組み立てる」純粋関数だけを提供

### Component 5: 要約ヘルパ (`summary.go`)

- **Purpose**: 任意のプロバイダーで会話ログを 100〜200 字に要約
- **Interfaces**:
  ```go
  // Summarize は p を使い messages を要約する。messages 空なら "" を返す。
  func Summarize(ctx context.Context, p Provider, messages []Message) (string, error)
  ```
- **Dependencies**: `Provider` インターフェース
- **Reuses**: なし

### Component 6: 各プロバイダー実装

すべて以下のパターンで実装:

```go
package claude  // (openai / gemini / openaicompat も同様)

type client struct {
    apiKey  string
    model   string
    http    provider.HTTPDoer
    baseURL string  // 通常は固定、テストで上書き
}

func New(opts ...Option) provider.Provider { /* ... */ }

// Option パターン
func WithAPIKey(k string) Option
func WithModel(m string) Option
func WithHTTPDoer(d provider.HTTPDoer) Option
func WithBaseURL(u string) Option   // テスト用
```

各プロバイダーで実装するもの:

| プロバイダー | エンドポイント | 認証ヘッダ | 主な DTO 差異 |
|---|---|---|---|
| Claude | `https://api.anthropic.com/v1/messages` | `x-api-key`, `anthropic-version: 2023-06-01` | `content` は配列、systemは別フィールド |
| OpenAI | `https://api.openai.com/v1/chat/completions` | `Authorization: Bearer` | `messages` 内に `system` role |
| Gemini | `https://generativelanguage.googleapis.com/v1beta/models/{model}:generateContent?key=` | クエリパラメータ | `contents`/`parts` 構造 |
| OpenAI 互換 | ユーザ指定 endpoint + `/chat/completions` | `Authorization: Bearer` (apikey 空ならヘッダなし) | OpenAI と同形式 |

**Verify 専用エンドポイント** (各プロバイダーで指定):

- Claude: `POST /v1/messages` を最小トークン (1) で叩く
  (Anthropic は GET の軽量エンドポイントを公開していないため)
- OpenAI: `GET /v1/models`
- Gemini: `GET /v1beta/models?key=`
- OpenAI 互換: `GET {endpoint}/models` (Ollama / Groq とも対応)

### Component 7: Registry (`registry/registry.go`)

- **Purpose**: provider 名 → `provider.Provider` の解決
- **Interfaces**:
  ```go
  type ConfigSource interface {
      GetProvider() string
      GetAPIKey(name string) (string, error)
      Snapshot() config.Config
  }

  type Registry struct { /* 内部に factory map */ }

  // Get は name に対応する Provider を返す。OpenAI 互換は cfg.Providers から
  // 動的に組み立てる。
  func (r *Registry) Get(name string) (provider.Provider, error)

  // Default は claude/openai/gemini をネイティブ実装で組み込み登録する。
  func Default(httpDoer provider.HTTPDoer, cfg ConfigSource) *Registry
  ```
- **Dependencies**: 全プロバイダーサブパッケージ + `config` (interface 経由)
- **Reuses**: 各 provider サブパッケージの `New(...)` コンストラクタ

### Component 8: Verifier 実装 (`registry/verifier.go`)

- **Purpose**: `config.Verifier` インターフェースの実装
- **Interfaces**:
  ```go
  func NewVerifier(r *Registry) config.Verifier
  ```
- **動作**:
  1. `r.Get(provider)` で `Provider` 取得
  2. その実装が持つ `Verify(ctx, apiKey)` メソッドを呼ぶ
  3. 戻り値を伝播

  ※ Provider インターフェース自体には `Verify` メソッドを持たせず、
    各実装に内部的に `Verify(ctx, apiKey)` を持たせる。Registry が
    型アサーションで取り出すか、もしくは別のインターフェースを定義
    (`type apiKeyVerifier interface { Verify(ctx context.Context, key string) error }`)
- **Dependencies**: `Registry` + `config.Verifier`

### Component 9: Title 抽出ロジック

- **配置**: `provider/title.go` (top-level、各サブパッケージから利用)
- **設計**:
  - `GenerateTitle = true` のとき system prompt 末尾に
    `また、最初の応答の末尾だけに [TITLE: <セッションタイトル 32 文字以内>] という形式でセッションタイトルを 1 行で記載してください。`
    を追記する
  - レスポンス本文から `[TITLE: ...]` 行を抽出し、`SessionTitle` にセット
  - 残りの本文を `Reply` にセット (タイトル行は本文から除去)
  - 抽出失敗 (タグなし / 32 文字超 / 改行混入) はエラーにせず `SessionTitle = ""`
- **Interfaces**:
  ```go
  func appendTitleInstruction(systemPrompt string) string
  func extractTitle(reply string) (cleanedReply, title string)
  ```

## Data Models

### `ChatRequest` / `ChatResponse` / `Message`

(Component 1 参照)

### `ProviderError`

(Component 3 参照)

### プロバイダー固有 DTO

各サブパッケージ内に閉じる。例:

```go
// claude/dto.go
type messagesRequest struct {
    Model     string             `json:"model"`
    MaxTokens int                `json:"max_tokens"`
    System    string             `json:"system,omitempty"`
    Messages  []anthropicMessage `json:"messages"`
}

type anthropicMessage struct {
    Role    string `json:"role"`     // "user" / "assistant"
    Content string `json:"content"`  // テキストのみ (本 spec 範囲)
}

type messagesResponse struct {
    Content []struct {
        Type string `json:"type"`
        Text string `json:"text"`
    } `json:"content"`
    StopReason string `json:"stop_reason"`
}
```

OpenAI / Gemini も同様にプロバイダー固有形状で定義し、`Provider` 共通型へ
変換する関数 (`toCommon` / `fromCommon`) を pure 関数として分離 → 単体テスト
容易化。

## Error Handling

### エラーシナリオと対応

1. **401 / 403 (認証失敗)**
   - **Handling**: `&ProviderError{Provider, Code: ErrAuth, StatusCode: 401, Message: "..."}` を返す
   - **User Impact**: CLI は「APIキーが無効です」と表示し、再設定を促す

2. **429 (レート制限)**
   - **Handling**: `Code: ErrRateLimit` を返す (本 spec ではリトライしない、上位の判断)
   - **User Impact**: CLI は「レート制限。しばらく待ってから再試行してください」と表示

3. **5xx (サーバエラー)**
   - **Handling**: `Code: ErrServer` を返す。本文 (Anthropic/OpenAI のエラー JSON) を `Message` に格納
   - **User Impact**: CLI は「プロバイダー側でエラーが発生しました」と表示

4. **DNS / connect 失敗 / read timeout**
   - **Handling**: `Code: ErrNetwork`、HTTP の transport エラーを `Message` に格納
   - **User Impact**: CLI は「ネットワーク接続を確認してください」と表示

5. **JSON パース失敗 / 想定外のレスポンス**
   - **Handling**: `Code: ErrMalformedResponse`、生レスポンスの先頭 200 文字を `Message` に
   - **User Impact**: CLI は「想定外の応答形式」を表示し、issue 報告を案内

6. **コンテキストキャンセル**
   - **Handling**: `ctx.Err()` をそのまま伝播 (ProviderError でラップしない)
   - **User Impact**: CLI 側で `Ctrl+C` 検出 → メッセージ表示

7. **Registry: 未知の provider 名**
   - **Handling**: `&ProviderError{Provider: name, Code: ErrUnknownProvider}`
   - **User Impact**: CLI は「未対応プロバイダーです」を表示

### API キー漏洩防止

- リクエスト構築時の Authorization ヘッダは `Message` / `Error` に絶対に含めない
- ログ系出力は本 spec では行わない (上位レイヤの責務)
- エラー本文に API レスポンスを格納する際、レスポンスに含まれる API キー文字列を機械的にマスクする処理は本 spec ではしない (実装的に複雑、API 側がエコーバックすることも稀なため)。テストで「リクエスト時の `Authorization` ヘッダが err.Message に含まれない」ことだけ担保

## Testing Strategy

### Unit Testing

- **DTO 変換 / リクエスト構築 / レスポンスデコード**: pure 関数として単体テスト
- **prompt.BuildSystemPrompt**: pure 関数。テーブル駆動で構造の異なるツリーを多数検証
- **errors.classifyStatus**: 200/401/403/429/500/502/503 を網羅
- **title.extractTitle**: タイトル形式の正常 / 異常 7 ケース以上

### Integration Testing (provider 単位)

- **httptest.NewServer** を立て、各プロバイダー実装が:
  - 期待 URL / メソッド / ヘッダで叩いていること
  - レスポンス JSON を `ChatResponse` に正しく変換すること
  - 各エラーコード (401, 429, 500, malformed) を ProviderError に変換すること
- **タイムアウト**: コンテキストキャンセルで HTTP 中断されることを検証

### Cross-package Integration Testing

- **registry**: `Default(...)` が 3 ネイティブ + cfg.Providers のキーを Get できること
- **NewVerifier**: `config.Manager` に注入し、`Manager.Verify("claude", ...)` から
  Provider 実装まで貫通することを memfs + memkc + httptest で確認

### End-to-End (out of scope)

実 API 呼び出しは本 spec ではしない (smoke は将来の手動 QA で)。

## トレードオフと将来拡張

- **ストリーミング非対応**: TUI でのリアルタイム表示が必要になったら、別 spec
  で `ChatStream(ctx, req) (<-chan ChatChunk, error)` 形式を追加。現在の
  `Chat(ctx, req) (ChatResponse, error)` はそのまま残し、内部で `ChatStream` を
  消費する形に refactor 予定
- **OpenAI と OpenAI 互換のコード重複**: 初期は意図的に独立。安定後に共通の
  `oacommon` ヘルパに集約する余地あり
- **タイトル抽出方式**: `[TITLE: ...]` マーカーは脆弱 (モデルが従わないケース)。
  将来は別 API 呼び出し (1 ターン目だけ追加で 1 回) に切り替える可能性あり。
  本 spec では「タイトル取得失敗を許容」で割り切る
- **デフォルトモデル名**: 各プロバイダーで定数化 (`defaultModel = "..."`)。
  モデル名の定期的な見直しが必要 (cutoff 2026-01)
