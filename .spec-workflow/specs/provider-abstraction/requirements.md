# Requirements Document — provider-abstraction

## Introduction

Veer CLI の **AI プロバイダー抽象レイヤ** を定義する。ユーザが選択した
プロバイダー (Claude / OpenAI / Gemini / OpenAI 互換) に対し、HTTP 経由で
チャット応答・要約・タイトル生成・API キー検証を行う統一インターフェースを
提供する。

`SPECIFICATION.md` の以下のセクションを実現する:

- 「対応 AI プロバイダー」(ネイティブ 3 種 + OpenAI 互換)
- 「内部実装」(`Provider` インターフェース)
- 「1 ターン目の API レスポンス形式」(`reply` + `sessionTitle`)
- 「要約 (summary) の生成」(自動 / 手動)
- 「AI へ送る情報の設計」(system prompt + 現在ノードの会話ログのみ)
- 「APIキーの検証」(`config-management` の `Verifier` インターフェース実装)

**スコープ外** (別 spec で扱う):

- ストリーミング応答 (TUI でリアルタイム表示が必要になった時点で別 spec)
- トークン使用量計測・課金集計
- 画像 / マルチモーダル入力
- レスポンスキャッシュ
- CLI コマンドのパース (→ `cli-commands`)
- TUI 表示 (→ `tui`)

設計上の重要ポイント:

- **HTTP クライアント抽象** (`HTTPDoer` インターフェース) を導入し、
  テスト時には `httptest.NewServer` または in-memory スタブを注入する
- **Provider インターフェース** を 1 つ定義し、4 種の実装を持つ
  (Claude / OpenAI / Gemini / OpenAI 互換)
- **`config.Verifier`** は本パッケージで実装し、`config.Manager` に
  注入できるようにする (DIP の充足)
- **エラー型** はネットワーク / 認証 / レート制限 / 4xx / 5xx を分類し、
  上位 (CLI / TUI) がユーザに分かりやすいメッセージを出せるようにする
- **コスト最適化**: プロンプト組み立ては `SPECIFICATION.md` の指針に従い、
  「ツリー構造 (タイトルのみ) + 要約 + 現在ノードの会話ログ + 今回の入力」
  に絞る
- 設定値 (現在の Provider / Endpoint / Model) は `config.Manager` から読み取り、
  本パッケージは設定の永続化を行わない (責務分離)

## Alignment with Product Vision

`SPECIFICATION.md` の以下のフローを `Provider` ベースで実現する:

```
you> 機械学習について体系的に学びたい (1 ターン目)
  → AI: 「機械学習とは...」+ sessionTitle: "機械学習"
you> 教師あり学習について教えて (2 ターン目以降)
  → AI: 「教師あり学習は...」(reply のみ)
/summarize
  → 現在ノードの会話ログを要約 (100〜200 字)
veer config verify apikey.claude
  → ✓ Claude APIキーは有効です  /  ✗ ... (401 Unauthorized)
```

CLI / TUI 層は本 spec が提供する `Provider` (および付随ヘルパ) を呼び出す
だけで上記すべてのシナリオを実現できることが目標。

## Requirements

### Requirement 1: Provider インターフェース

**User Story:** Veer の上位レイヤとして、選択中のプロバイダーが Claude / OpenAI / Gemini / OpenAI 互換のいずれであっても、同じインターフェースで「会話を送って返答を得る」操作を行いたい。

#### Acceptance Criteria

1. WHEN `Provider` インターフェースを定義する THEN system SHALL 以下のメソッドを公開する:
   - `Chat(ctx context.Context, req ChatRequest) (ChatResponse, error)`
   - `Name() string` (プロバイダー識別名、例: `"claude"`)
2. WHEN `ChatRequest` を組み立てる THEN system SHALL 以下を含める:
   - `System` (string): system prompt
   - `Messages` ([]Message): 会話履歴 (role: `"user"` / `"assistant"`)
   - `Model` (string, optional): プロバイダー側で上書きしたい場合
3. WHEN `ChatResponse` を返す THEN system SHALL 以下を含める:
   - `Reply` (string): モデルの返答テキスト
   - `SessionTitle` (string, optional): 1 ターン目のみ自動生成されたセッション名
4. WHEN `ctx` がキャンセルされる THEN system SHALL 進行中の HTTP リクエストを中断し `ctx.Err()` を返す
5. WHEN HTTP 応答が成功 (2xx) でない THEN system SHALL 適切な `*ProviderError` を返し、ステータスコード / エラー本文 / プロバイダー名を含める

### Requirement 2: ネイティブプロバイダー実装

**User Story:** Veer 利用者として、Claude / OpenAI / Gemini はそれぞれの公式 API を直接叩いて応答を得たい (中間サービスなし、BYOK)。

#### Acceptance Criteria

1. WHEN `claude.New(opts)` を呼ぶ THEN system SHALL Anthropic Messages API (`POST /v1/messages`, `x-api-key` ヘッダ, `anthropic-version` ヘッダ) に対応した `Provider` を返す
2. WHEN `openai.New(opts)` を呼ぶ THEN system SHALL OpenAI Chat Completions API (`POST /v1/chat/completions`, `Authorization: Bearer` ヘッダ) に対応した `Provider` を返す
3. WHEN `gemini.New(opts)` を呼ぶ THEN system SHALL Gemini generateContent API (`POST /v1beta/models/{model}:generateContent`, クエリ `?key=`) に対応した `Provider` を返す
4. WHEN プロバイダー固有のリクエスト/レスポンス形式を扱う THEN system SHALL 各プロバイダー専用の DTO を定義し、共通の `ChatRequest` / `ChatResponse` との変換を内部で行う
5. WHEN モデル名が未指定 THEN system SHALL プロバイダーごとのデフォルトモデル (例: Claude `"claude-sonnet-4-6"`, OpenAI `"gpt-4o"`, Gemini `"gemini-2.5-pro"`) を使う

### Requirement 3: OpenAI 互換プロバイダー (汎用)

**User Story:** Ollama / Groq / カスタムエンドポイントなど、OpenAI 互換 API を提供する任意のサービスを 1 つの実装で扱いたい。

#### Acceptance Criteria

1. WHEN `openaicompat.New(opts)` を呼ぶ THEN system SHALL `endpoint` / `apiKey` / `model` を引数に取り、`POST {endpoint}/chat/completions` 形式で叩く `Provider` を返す
2. IF `apiKey` が空文字 THEN system SHALL `Authorization` ヘッダを付与しない (Ollama 等のローカル環境想定)
3. WHEN `endpoint` がスラッシュで終わる THEN system SHALL 重複スラッシュなく `/chat/completions` を結合する
4. WHEN レスポンスが OpenAI 互換 JSON 形式でない THEN system SHALL `*ProviderError` (Code: `ErrCodeMalformedResponse`) を返す

### Requirement 4: API キー検証 (`config.Verifier` 実装)

**User Story:** ユーザとして、`veer config verify apikey.claude` コマンドで保存中のキーが本当に有効かを実 API に問い合わせて確認したい。

#### Acceptance Criteria

1. WHEN 各プロバイダー実装が `Verify(ctx, provider, apiKey)` を呼ばれる THEN system SHALL 軽量なエンドポイント (例: モデル一覧 `GET /v1/models`、もしくは最小トークンの Chat) で疎通確認を行う
2. WHEN 401 / 403 が返る THEN system SHALL `*ProviderError{Code: ErrCodeAuth}` を返す (errors.Is で `ErrAuth` 判定可)
3. WHEN 200 が返る THEN system SHALL nil を返す
4. WHEN ネットワークエラーで到達不能 THEN system SHALL `*ProviderError{Code: ErrCodeNetwork}` を返す
5. WHEN `Verifier` をパッケージ公開する THEN system SHALL `provider.NewVerifier(reg Registry) config.Verifier` を提供し、Registry が `provider 名 → Provider` 解決を担う
6. WHEN 未知の provider 名で `Verify` される THEN system SHALL `*ProviderError{Code: ErrCodeUnknownProvider}` を返す

### Requirement 5: タイトル生成 (1 ターン目自動)

**User Story:** ユーザとして、新しいセッションの最初の発話に対して、AI が返答と同時にセッション名 (= ルートノード名) を自動で付けてほしい。2 ターン目以降は付けないでほしい。

#### Acceptance Criteria

1. WHEN `ChatRequest.GenerateTitle = true` を指定して `Chat` を呼ぶ THEN system SHALL system prompt に「短いタイトルを併記する」指示を追加し、応答から `sessionTitle` を抽出する
2. WHEN `GenerateTitle = false` (デフォルト) THEN system SHALL タイトル抽出ロジックを実行せず、`ChatResponse.SessionTitle` を空文字で返す
3. WHEN モデルがタイトルを返さない / 不正な形式で返す THEN system SHALL `Reply` のみ返し `SessionTitle` を空にする (エラーにしない)
4. WHEN タイトルを抽出する THEN system SHALL 最大 32 文字で trim し、改行を削除する

### Requirement 6: 要約 (summary) 生成

**User Story:** ノードを離れる時、AI に「このノードでの会話の要点を 100〜200 字で要約して」と頼みたい。手動 (`/summarize`) でも同じことをしたい。

#### Acceptance Criteria

1. WHEN `Summarize(ctx, messages)` を呼ぶ THEN system SHALL 与えられた会話ログを 100〜200 字程度で要約した文字列を返す
2. WHEN 要約用の system prompt を組み立てる THEN system SHALL 「100〜200 字で要約」「箇条書き禁止」「敬体不要」を指示する
3. WHEN `messages` が空 THEN system SHALL 空文字を返し、API は呼ばない
4. WHEN 要約 API 呼び出しが失敗 THEN system SHALL `*ProviderError` を返す (上位はリトライ判断可能)

### Requirement 7: System prompt 組み立て

**User Story:** API コストを抑えるため、ツリー全体の会話ログではなく「ツリー構造 + 各ノードの要約 + 現在ノードのコンテキスト + 現在ノードの会話ログ + 今回の入力」だけを送りたい。

#### Acceptance Criteria

1. WHEN `BuildSystemPrompt(tree TreeView, current NodeContext)` を呼ぶ THEN system SHALL 以下を含む system prompt を生成する:
   - ツリー構造 (各ノードのタイトルのみ、インデント付き)
   - 要約のあるノードはタイトルと要約を併記
   - 現在ノードのタイトルとメモ
2. WHEN ツリーが空 (root のみ) THEN system SHALL 「現在のテーマはまだ設定されていません」相当の文言を含める
3. WHEN 現在ノードに `memo` がある THEN system SHALL 「ユーザのメモ: ...」として system prompt 末尾に追加する
4. WHEN メッセージ組み立ては `ChatRequest.Messages` に現在ノードの会話ログ + 今回の input のみを含める (他ノードの messages は含めない)

### Requirement 8: HTTP クライアント抽象とエラー設計

**User Story:** 本番では `*http.Client` を使うが、テストではレスポンスをスタブして実 HTTP I/O ゼロで検証したい。エラーは種別ごとに型安全に判別したい。

#### Acceptance Criteria

1. WHEN プロバイダー実装の依存を定義する THEN system SHALL `HTTPDoer` インターフェース (`Do(*http.Request) (*http.Response, error)`) を導入し、`*http.Client` がそのまま満たすことを確認する
2. WHEN テストする THEN system SHALL `httptest.NewServer` または最小スタブで実 HTTP I/O ゼロで検証可能でなければならない
3. WHEN プロバイダーがエラーを返す THEN system SHALL 以下の sentinel エラー (`errors.Is` 判定可) を提供する:
   - `ErrAuth` — 401 / 403
   - `ErrRateLimit` — 429
   - `ErrServer` — 5xx
   - `ErrNetwork` — DNS / connect / read 等の transport エラー
   - `ErrMalformedResponse` — JSON パース失敗 / 想定外のレスポンス構造
   - `ErrUnknownProvider` — Registry 未登録の provider 名
4. WHEN `*ProviderError` 型でラップする THEN system SHALL `Provider`, `Code`, `StatusCode`, `Message` を保持し、上位レイヤが詳細をユーザに伝えられる

### Requirement 9: Registry / Provider 工場

**User Story:** `config.Manager.GetProvider()` が返す名前から、対応する `Provider` 実装を取得したい。OpenAI 互換は `config.Providers["groq"]` 等のエントリから設定を読み取って動的に組み立てたい。

#### Acceptance Criteria

1. WHEN `Registry` を生成する THEN system SHALL ネイティブ 3 種を組み込みで登録した `DefaultRegistry(httpDoer, cfgMgr)` を提供する
2. WHEN `Registry.Get("claude")` を呼ぶ THEN system SHALL Claude の Provider 実装を返す
3. WHEN `Registry.Get("groq")` を呼ぶ AND `cfgMgr.Snapshot().Providers["groq"]` に設定がある THEN system SHALL 設定値 (endpoint / model) を読んだ OpenAI 互換 Provider を返す
4. WHEN `Registry.Get(name)` で対応する provider がない THEN system SHALL `ErrUnknownProvider` を返す
5. WHEN `cfgMgr` から API キーを取得する THEN system SHALL `cfgMgr.GetAPIKey(name)` を呼び、未設定なら `*config.KeyNotSetError` を伝播する

## Non-Functional Requirements

### Code Architecture and Modularity

- **Single Responsibility**: 各ファイルは「1 プロバイダーの DTO + クライアント」または「1 つの公開ヘルパ」までに留める
- **Modular Design**: 4 プロバイダー実装はそれぞれ独立し、共通処理 (リクエスト構築 / レスポンスデコード / エラー変換) はヘルパパッケージに集約
- **Dependency Management**: `config` パッケージは引数経由で渡し、`provider` から `config` への循環依存を作らない (`config.Verifier` のみ実装)
- **Clear Interfaces**: 公開 API は `Provider` / `Verifier` (config 由来) / `Registry` の 3 つに絞る

### Performance

- **タイムアウト**: HTTP リクエストはデフォルト 60 秒 (Chat) / 10 秒 (Verify) のタイムアウトを持ち、`Option` で上書き可能
- **コネクション再利用**: `*http.Client` は package 全体で 1 つを共有 (テストでは差し替え可能)
- **プロンプトサイズ**: ツリー構造の文字列化はノード数 N に対し O(N) で線形

### Security

- **API キー漏洩防止**: ログやエラーメッセージに API キー本体を載せない (errors.Wrap 時に必ずマスクするか除外)
- **HTTPS 強制**: ネイティブ 3 プロバイダーは https:// エンドポイントをハードコード。OpenAI 互換のみユーザ設定 (Ollama 等の `http://localhost` を許容するため)
- **リダイレクト**: HTTP リダイレクトは追跡しない (`*http.Client.CheckRedirect` で禁止) — 認証情報の流出を防ぐ

### Reliability

- **冪等性**: `Verify` は副作用なし。`Chat` / `Summarize` は外部 API 呼び出しのため非冪等 (上位がリトライ判断)
- **コンテキストキャンセル**: 全 API 呼び出しは `ctx` を尊重し、キャンセル時は速やかに中断
- **部分失敗**: タイトル生成失敗は致命傷扱いせず、本文 (`Reply`) を返した上で `SessionTitle` を空に

### Testability

- **In-memory 検証**: `httptest.NewServer` で実 HTTP I/O 0 のテストが可能
- **TDD**: 各プロバイダーの DTO 変換 / リクエスト構築 / レスポンスデコードは pure 関数として単体テスト可能に分離
- **カバレッジ目標**: パッケージ単位で 90% 以上

### Compatibility

- **Go バージョン**: 1.25 以上 (既存 module の最低要件と揃える)
- **OS**: 本パッケージ自体は OS 非依存 (HTTP のみ)
- **将来拡張**: 新プロバイダーの追加は `Registry` への登録 + 1 ファイル追加で完結する設計
