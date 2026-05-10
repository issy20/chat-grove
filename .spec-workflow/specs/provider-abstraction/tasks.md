# Tasks Document — provider-abstraction

> **TDD 実施方針 (t_wada 流)**
> 各タスクは Red → Green → Refactor で進行。Test cases 欄に列挙した
> シナリオを 1 件ずつ消化する。
>
> **共通の前提**:
> - 実 HTTP I/O は禁止 (`httptest.NewServer` または `HTTPDoer` スタブで完結)
> - 実 OS キーチェーンは使わない (`config.WithKeychain(keychain.NewMem())` で注入)
> - `go test ./internal/provider/... ./internal/config/... ./internal/persistence/...` で全テスト実行
> - 各タスク完了時に `go test -cover` でカバレッジを確認 (パッケージ単位 90% 目標)

---

## Phase 1: トップレベル contract と pure ヘルパ

- [x] 1. provider パッケージスケルトン + Provider 型 + Message 型
  - File: `internal/provider/doc.go`, `internal/provider/provider.go`, `internal/provider/provider_test.go`
  - パッケージ宣言と `Provider` インターフェース、`ChatRequest`/`ChatResponse`/`Message` 型を定義
  - `ChatRequest` は `System / Messages / Model / MaxTokens / GenerateTitle` を持つ
  - `Message` は `Role / Content`
  - Purpose: 後続タスクが共通利用する公開型を確立
  - _Leverage: なし (新規パッケージ)_
  - _Requirements: 1.1, 1.2, 1.3_
  - _Test cases:_
    - `Provider` interface のメソッドセットが `Chat(ctx, req) (resp, err)` と `Name() string` のみ (reflect)
    - `ChatRequest`/`ChatResponse`/`Message` がゼロ値で利用可能 (compile-time + 値検証)
    - `Message.Role` 定数 (`RoleUser="user"`, `RoleAssistant="assistant"`) を定義し、それらを使ったテーブル駆動テスト
  - _Prompt: Implement the task for spec provider-abstraction, first run spec-workflow-guide to get the workflow guide then implement the task: Role: Go パッケージ基盤を整える開発者 | Task: トップレベル `provider` パッケージのスケルトンと Provider/ChatRequest/ChatResponse/Message 型を Test cases に従って TDD で実装。Role 定数を含める | Restrictions: 実装メソッドはまだ書かない (interface のみ)。エラー型は次タスク | _Leverage: なし_ | _Requirements: 1.1-1.3_ | Success: ビルド成功、reflect ベースのインターフェース検証 PASS。完了後 log-implementation で記録、tasks.md `[x]` 更新_

- [x] 2. errors.go (sentinel + ProviderError + classifyStatus)
  - File: `internal/provider/errors.go`, `internal/provider/errors_test.go`
  - 6 sentinel (`ErrAuth`, `ErrRateLimit`, `ErrServer`, `ErrNetwork`, `ErrMalformedResponse`, `ErrUnknownProvider`) を定義
  - `ProviderError{Provider, Code, StatusCode, Message}` を実装。`Unwrap() error` で `Code` を返す
  - `classifyStatus(status int) error` を実装 (200 → nil, 401/403 → ErrAuth, 429 → ErrRateLimit, 5xx → ErrServer, その他 → ErrServer)
  - Purpose: 全プロバイダーで共有するエラー語彙
  - _Leverage: 標準 errors + fmt; `internal/config/errors.go` パターン_
  - _Requirements: 8.3, 8.4_
  - _Test cases:_
    - 各 sentinel が non-nil で、メッセージが "provider: " で始まる
    - `errors.Is(&ProviderError{Code: ErrAuth}, ErrAuth)` が true (Unwrap 経由)
    - `errors.As(err, &pe)` で `*ProviderError` を取り出せる
    - `classifyStatus`: 200 → nil, 401/403 → ErrAuth, 429 → ErrRateLimit, 500/502/503 → ErrServer, 418/451 → ErrServer (or fallback)
    - `ProviderError.Error()` に Provider 名 + ステータスコード + Message が含まれる
  - _Prompt: Implement the task for spec provider-abstraction, first run spec-workflow-guide to get the workflow guide then implement the task: Role: 型安全なエラー設計を行う Go 開発者 | Task: 6 sentinel + ProviderError + classifyStatus を Test cases に従って TDD で実装。errors.Is/As 完全対応 | Restrictions: API キー本体を Error() に含める可能性のあるフィールドを設けない | _Leverage: config/errors.go_ | _Requirements: 8.3, 8.4_ | Success: 全テスト PASS、カバレッジ 100%。完了後 log-implementation 記録、tasks.md 更新_

- [x] 3. HTTPDoer interface + NewHTTPClient
  - File: `internal/provider/http.go`, `internal/provider/http_test.go`
  - `HTTPDoer` インターフェース (`Do(*http.Request) (*http.Response, error)`)
  - `NewHTTPClient() *http.Client` でデフォルトクライアントを生成 (Timeout=60s, CheckRedirect で禁止)
  - Purpose: HTTP I/O のテスト境界
  - _Leverage: net/http_
  - _Requirements: 8.1, 8.2, NFR/Security (HTTPS), NFR/Performance (Timeout)_
  - _Test cases:_
    - `*http.Client` が `HTTPDoer` を満たす (compile-time check)
    - `NewHTTPClient()` の Timeout が 60s
    - `NewHTTPClient()` の CheckRedirect が常に `http.ErrUseLastResponse` を返す (リダイレクト追跡禁止)
    - `httptest.NewServer` 経由で 1 リクエスト送信できる smoke
  - _Prompt: Implement the task for spec provider-abstraction, first run spec-workflow-guide to get the workflow guide then implement the task: Role: HTTP クライアント抽象を設計する Go 開発者 | Task: HTTPDoer interface と NewHTTPClient を Test cases に従って TDD で実装。リダイレクト禁止 + 60s タイムアウト | Restrictions: グローバルな http.DefaultClient は使わない | _Leverage: net/http, httptest_ | _Requirements: 8.1, 8.2_ | Success: 全テスト PASS、カバレッジ 100%。完了後 log-implementation 記録、tasks.md 更新_

- [x] 4. Title 抽出ロジック (appendTitleInstruction + extractTitle)
  - File: `internal/provider/title.go`, `internal/provider/title_test.go`
  - `appendTitleInstruction(systemPrompt string) string` で末尾に `[TITLE: ...]` 指示を追記
  - `extractTitle(reply string) (cleanedReply, title string)` で `[TITLE: ...]` 行を抽出 + 本文から除去
  - 抽出失敗 (タグなし / 32 文字超 / 空) は `title=""` で返す (エラーにしない)
  - Purpose: 1 ターン目のセッションタイトル生成
  - _Leverage: なし (pure 関数)_
  - _Requirements: 5.1-5.4_
  - _Test cases:_
    - `appendTitleInstruction("")` が指示文を返す
    - `appendTitleInstruction("既存")` が "既存\n\n指示文" 形式で返す (改行で区切り)
    - `extractTitle("本文。\n[TITLE: タイトル]")` → ("本文。", "タイトル")
    - `extractTitle("本文。\n[TITLE: 33文字以上のタイトル文字列xxxxxxxxxxxxxxxxxxxxxx]")` → ("本文。\n[TITLE: ...]", "") (32 文字超で破棄、本文はそのまま)
    - `extractTitle("本文。")` → ("本文。", "") (タグなし)
    - `extractTitle("本文。\n[TITLE: ]")` → ("本文。", "") (空タイトル)
    - `extractTitle("本文。\n[TITLE: 改行\n含み]")` → ("本文。\n[TITLE: 改行\n含み]", "") (regex マッチ失敗扱い)
    - title 末尾の空白を trim
  - _Prompt: Implement the task for spec provider-abstraction, first run spec-workflow-guide to get the workflow guide then implement the task: Role: 文字列パース系の Go 開発者 | Task: appendTitleInstruction と extractTitle を Test cases に従って TDD で実装。regex (`regexp` パッケージ) でマッチして安全に除去 | Restrictions: pure 関数として副作用なし。32 文字超は破棄 | _Leverage: なし_ | _Requirements: 5.1-5.4_ | Success: 全テスト PASS、カバレッジ 100%。完了後 log-implementation 記録、tasks.md 更新_

- [x] 5. BuildSystemPrompt + TreeView + NodeContext
  - File: `internal/provider/prompt.go`, `internal/provider/prompt_test.go`
  - `TreeView{Root TreeNode}`, `TreeNode{ID, Title, Summary, Children}`, `NodeContext{Title, Memo}` を定義
  - `BuildSystemPrompt(tree TreeView, current NodeContext) string` で system prompt を組み立て
  - 含む内容: ツリー構造 (タイトル + 要約あればインデント付き)、現在ノードのタイトルとメモ
  - Purpose: API コスト最適化のための prompt 生成
  - _Leverage: なし (pure 関数)_
  - _Requirements: 7.1-7.4_
  - _Test cases:_
    - 単一ノードのみ → "現在のテーマ" 相当の文言とノードタイトルを含む
    - ツリー (root + 子 2 + 孫 1) → 各ノードがインデント付きで含まれる
    - Summary 持ちノードがある → タイトルと要約が併記される
    - Summary なしノード → タイトルのみ
    - `current.Memo` あり → `ユーザのメモ: ...` の行が末尾に追加
    - `current.Memo` 空 → メモ行が含まれない
    - 空ツリー (root.Title 空) → "現在のテーマはまだ設定されていません" 相当の文言
    - 結果が pure 関数として決定的 (同じ入力 → 同じ出力)
  - _Prompt: Implement the task for spec provider-abstraction, first run spec-workflow-guide to get the workflow guide then implement the task: Role: prompt 整形を行う Go 開発者 | Task: TreeView/TreeNode/NodeContext と BuildSystemPrompt を Test cases に従って TDD で実装。深さに応じたインデント (e.g., 2 spaces × depth) | Restrictions: pure 関数。出力は決定的に。strings.Builder で効率的に組み立て | _Leverage: なし_ | _Requirements: 7.1-7.4_ | Success: 全テスト PASS、カバレッジ 100%。完了後 log-implementation 記録、tasks.md 更新_

## Phase 2: ネイティブプロバイダー実装

- [x] 6. Claude プロバイダー (DTO + Chat + Verify)
  - File: `internal/provider/claude/doc.go`, `internal/provider/claude/dto.go`, `internal/provider/claude/claude.go`, `internal/provider/claude/*_test.go`
  - `messagesRequest` / `messagesResponse` DTO を定義 (Anthropic Messages API 形式)
  - `New(opts ...Option)` で `provider.Provider` を返す。Option: `WithAPIKey`, `WithModel`, `WithHTTPDoer`, `WithBaseURL`
  - `Chat(ctx, req)` を実装: ChatRequest → DTO 変換 → POST → DTO → ChatResponse 変換
  - GenerateTitle=true なら `appendTitleInstruction` + `extractTitle`
  - 内部 `Verify(ctx, apiKey)` メソッド (Registry が型アサで取り出す前提)
  - エラーは `classifyStatus` 経由で `*ProviderError` に変換
  - Purpose: Anthropic ネイティブ実装
  - _Leverage: provider.HTTPDoer, provider.classifyStatus, provider.appendTitleInstruction/extractTitle, provider.ProviderError_
  - _Requirements: 2.1, 2.4, 2.5, 4.1-4.4, 5.1-5.4_
  - _Test cases (DTO 変換):_
    - `toRequest(ChatRequest)` 系: System が dto.System に、User/Assistant ロールが dto.Messages に
    - `fromResponse(dto)`: content[].text を結合して Reply に
    - MaxTokens 0 ならデフォルト (例: 4096)
  - _Test cases (Chat with httptest):_
    - 期待 URL: baseURL + `/v1/messages`、メソッド POST
    - ヘッダ: `x-api-key`, `anthropic-version: 2023-06-01`, `content-type: application/json` が付与される
    - 200 レスポンスを ChatResponse に変換、Reply 一致
    - GenerateTitle=true → system に指示追加 + Reply からタイトル抽出
    - 401 → `ErrAuth`、429 → `ErrRateLimit`、500 → `ErrServer`
    - 不正 JSON → `ErrMalformedResponse`
    - context.Cancel → ctx.Err() 伝播
  - _Test cases (Verify with httptest):_
    - 200 → nil
    - 401 → `errors.Is(err, ErrAuth)`
    - net error → `errors.Is(err, ErrNetwork)`
  - _Prompt: Implement the task for spec provider-abstraction, first run spec-workflow-guide to get the workflow guide then implement the task: Role: HTTP クライアント実装を書く Go 開発者 | Task: Claude プロバイダー (DTO + Chat + Verify) を Test cases に従って TDD で実装。httptest で全エラー分岐を網羅 | Restrictions: API キーは Error() / Message に絶対に含めない。タイムアウトは context に従う | _Leverage: 上記_ | _Requirements: 2.1, 2.4, 2.5, 4.1-4.4, 5.1-5.4_ | Success: 全テスト PASS、カバレッジ 90% 以上。完了後 log-implementation 記録、tasks.md 更新_

- [x] 7. OpenAI プロバイダー (DTO + Chat + Verify)
  - File: `internal/provider/openai/doc.go`, `internal/provider/openai/dto.go`, `internal/provider/openai/openai.go`, `internal/provider/openai/*_test.go`
  - `chatCompletionRequest` / `chatCompletionResponse` DTO を定義
  - `New(opts ...Option)` で `provider.Provider` を返す
  - `Chat(ctx, req)`: System を messages の先頭 system role に変換、choices[0].message.content から Reply
  - GenerateTitle 対応 (Claude と同じパターン)
  - `Verify(ctx, apiKey)`: `GET /v1/models`、200 → nil
  - Purpose: OpenAI ネイティブ実装
  - _Leverage: provider のヘルパ_
  - _Requirements: 2.2, 2.4, 2.5, 4.1-4.4, 5.1-5.4_
  - _Test cases:_ Claude と同型 + 「System が messages 先頭の system role になる」「Authorization: Bearer ヘッダ」「Verify は GET /v1/models」
  - _Prompt: Implement the task for spec provider-abstraction, first run spec-workflow-guide to get the workflow guide then implement the task: Role: HTTP クライアント実装を書く Go 開発者 | Task: OpenAI プロバイダーを Test cases に従って TDD で実装。Claude と類似だが Bearer 認証 + system role 形式 + Verify エンドポイント差異に注意 | Restrictions: Claude のコードを共通化しない (DRY より独立性優先) | _Leverage: provider のヘルパ_ | _Requirements: 2.2, 2.4, 2.5, 4.1-4.4_ | Success: 全テスト PASS、カバレッジ 90% 以上。完了後 log-implementation 記録、tasks.md 更新_

- [x] 8. Gemini プロバイダー (DTO + Chat + Verify)
  - File: `internal/provider/gemini/doc.go`, `internal/provider/gemini/dto.go`, `internal/provider/gemini/gemini.go`, `internal/provider/gemini/*_test.go`
  - `generateContentRequest` / `generateContentResponse` DTO を定義 (`contents`/`parts` 形式、`systemInstruction` 別フィールド)
  - URL 構築: baseURL + `/v1beta/models/{model}:generateContent?key={apiKey}`
  - `Verify(ctx, apiKey)`: GET `/v1beta/models?key={apiKey}`
  - Purpose: Gemini ネイティブ実装
  - _Leverage: provider のヘルパ_
  - _Requirements: 2.3, 2.4, 2.5, 4.1-4.4_
  - _Test cases:_ ロール変換 (`assistant` → `model`)、URL がモデル名を埋め込む、key クエリパラメータが付く、System が `systemInstruction` フィールドに入る、`candidates[0].content.parts[0].text` から Reply
  - _Prompt: Implement the task for spec provider-abstraction, first run spec-workflow-guide to get the workflow guide then implement the task: Role: HTTP クライアント実装を書く Go 開発者 | Task: Gemini プロバイダーを Test cases に従って TDD で実装。URL はモデル名埋め込み + ?key= クエリ。"assistant" → "model" のロール変換が必要 | Restrictions: API キーは URL クエリに乗せるが Error()/Message には絶対に含めない | _Leverage: provider のヘルパ_ | _Requirements: 2.3, 2.4, 2.5, 4.1-4.4_ | Success: 全テスト PASS、カバレッジ 90% 以上。完了後 log-implementation 記録、tasks.md 更新_

- [x] 9. OpenAI 互換プロバイダー (Ollama / Groq / カスタム)
  - File: `internal/provider/openaicompat/doc.go`, `internal/provider/openaicompat/dto.go`, `internal/provider/openaicompat/openaicompat.go`, `internal/provider/openaicompat/*_test.go`
  - DTO は OpenAI と同形式だが本パッケージで独立に定義
  - `New(opts ...Option)`: 必須 `WithEndpoint(url)` + `WithModel(name)`、optional `WithAPIKey`, `WithHTTPDoer`
  - `endpoint` がスラッシュで終わる/終わらないどちらでも `/chat/completions` を正しく結合
  - `apiKey` 空文字なら `Authorization` ヘッダを付けない (Ollama 対応)
  - Verify: GET `{endpoint}/models`
  - Purpose: 汎用 OpenAI 互換実装
  - _Leverage: provider のヘルパ_
  - _Requirements: 3.1-3.4, 4.1-4.4_
  - _Test cases:_
    - endpoint `https://api.groq.com/openai/v1` → `/chat/completions` 結合 (重複スラッシュなし)
    - endpoint `https://api.groq.com/openai/v1/` (末尾スラッシュ) → 同様に正しく結合
    - apiKey 空 → Authorization ヘッダなし (httptest で観測)
    - apiKey "ollama" → `Authorization: Bearer ollama`
    - 不正 JSON レスポンス → `ErrMalformedResponse`
    - 200 + 期待レスポンス → ChatResponse
    - Verify: 200 → nil, 401 → ErrAuth
  - _Prompt: Implement the task for spec provider-abstraction, first run spec-workflow-guide to get the workflow guide then implement the task: Role: HTTP クライアント実装を書く Go 開発者 | Task: openaicompat プロバイダーを Test cases に従って TDD で実装。endpoint 結合とヘッダ条件分岐に注意 | Restrictions: openai/openai.go のコードを共通化しない | _Leverage: provider のヘルパ_ | _Requirements: 3.1-3.4_ | Success: 全テスト PASS、カバレッジ 90% 以上。完了後 log-implementation 記録、tasks.md 更新_

## Phase 3: 横断ヘルパと統合

- [x] 10. Summarize ヘルパ
  - File: `internal/provider/summary.go`, `internal/provider/summary_test.go`
  - `Summarize(ctx, p Provider, messages []Message) (string, error)` を実装
  - 専用 system prompt: 「100〜200 字で要約」「箇条書き禁止」「敬体不要」
  - messages 空なら空文字 + nil
  - Purpose: ノード要約のための共通エントリポイント
  - _Leverage: Provider インターフェース_
  - _Requirements: 6.1-6.4_
  - _Test cases:_
    - 空 messages → ""、p は呼ばれない (モック呼び出しカウンタで確認)
    - 1 ターン会話 → モック Provider に渡される ChatRequest.System に「要約」指示が含まれる
    - 1 ターン会話 → モック Provider が "summary text" を返す → そのまま戻り値
    - Provider がエラーを返す → そのエラーを伝播
  - _Prompt: Implement the task for spec provider-abstraction, first run spec-workflow-guide to get the workflow guide then implement the task: Role: 共通ヘルパを書く Go 開発者 | Task: Summarize を Test cases に従って TDD で実装。モック Provider (struct + ChatFunc) を test 内で定義 | Restrictions: 内部状態を持たない。空入力は早期 return | _Leverage: Provider interface_ | _Requirements: 6.1-6.4_ | Success: 全テスト PASS、カバレッジ 100%。完了後 log-implementation 記録、tasks.md 更新_

- [x] 11. Registry struct + Default + Get
  - File: `internal/provider/registry/doc.go`, `internal/provider/registry/registry.go`, `internal/provider/registry/registry_test.go`
  - `ConfigSource` インターフェース (`GetProvider() string`, `GetAPIKey(name) (string, error)`, `Snapshot() config.Config`) を定義
  - `Registry` struct: 内部 factory map (`map[string]func() (provider.Provider, error)`)
  - `Default(httpDoer, cfg)` でネイティブ 3 種を登録した Registry を返す
  - `Get(name)`: 登録名なら factory 呼び出し、未登録なら `cfg.Snapshot().Providers[name]` から openaicompat を動的構築。それもなければ `&ProviderError{Code: ErrUnknownProvider}`
  - API キー解決は `cfg.GetAPIKey(name)`
  - Purpose: 設定 → Provider 実装の橋渡し
  - _Leverage: 全 provider サブパッケージ + config_
  - _Requirements: 9.1-9.5_
  - _Test cases:_
    - `Default` で claude/openai/gemini が登録されている
    - `Get("claude")` でキーを解決して claude.New を呼ぶ → 戻り値の Name() が "claude"
    - `Get("groq")` AND cfg.Providers["groq"] あり → openaicompat ベースの Provider を返す
    - `Get("unknown")` → `errors.Is(err, ErrUnknownProvider)`
    - cfg.GetAPIKey が KeyNotSetError を返す → そのまま伝播
    - openaicompat の動的構築でも apiKey 空のときヘッダなしで動く (smoke)
  - _Prompt: Implement the task for spec provider-abstraction, first run spec-workflow-guide to get the workflow guide then implement the task: Role: 設定駆動の DI を書く Go 開発者 | Task: ConfigSource interface + Registry + Default + Get を Test cases に従って TDD で実装。openaicompat は cfg.Providers から動的構築 | Restrictions: provider のサブパッケージは Default 内で import する (Registry 自身は API キー保持しない、Get 時に毎回解決) | _Leverage: provider/{claude,openai,gemini,openaicompat}, config_ | _Requirements: 9.1-9.5_ | Success: 全テスト PASS、カバレッジ 90% 以上。完了後 log-implementation 記録、tasks.md 更新_

- [x] 12. NewVerifier (config.Verifier 実装) + cross-package 統合テスト
  - File: `internal/provider/registry/verifier.go`, `internal/provider/registry/verifier_test.go`, `internal/provider/registry/integration_test.go`
  - 内部インターフェース `apiKeyVerifier { Verify(ctx, apiKey) error }` を定義
  - `NewVerifier(r *Registry) config.Verifier`: r.Get(provider) で取り出し、apiKeyVerifier に型アサ → Verify 呼び出し
  - 型アサ失敗 (実装が apiKeyVerifier を満たさない) → `ErrServer` ラップ (本来起きない、防御コード)
  - 統合テスト: memfs + memkc + httptest でフルスタック検証 (config.Manager → Verifier → Registry → Claude → httptest)
  - Purpose: config.Manager.Verify → 実プロバイダー検証の貫通
  - _Leverage: Registry, config.Verifier, httptest_
  - _Requirements: 4.5, 4.6, 9.1-9.5_
  - _Test cases (verifier 単体):_
    - 4 プロバイダー全てが apiKeyVerifier を満たす (compile-time check)
    - Verify("claude", key) で claude.Verify が呼ばれる (httptest で確認)
    - Verify 成功 → nil
    - Verify 失敗 (401) → `errors.Is(err, ErrAuth)`
    - Registry.Get 失敗 → そのまま伝播 (ErrUnknownProvider)
  - _Test cases (cross-package):_
    - config.Manager に NewVerifier 注入 → manager.Verify("claude") → httptest 200 → nil
    - manager.Verify("claude") キー未設定 → `errors.Is(err, config.ErrKeyNotSet)`
    - manager.Verify("unknown") → `errors.Is(err, ErrUnknownProvider)`
  - _Prompt: Implement the task for spec provider-abstraction, first run spec-workflow-guide to get the workflow guide then implement the task: Role: cross-package 境界を実装する Go 開発者 | Task: NewVerifier + 統合テストを Test cases に従って TDD で実装。型アサを使って apiKeyVerifier に変換 | Restrictions: config 側の interface は変更しない | _Leverage: Registry, config_ | _Requirements: 4.5, 4.6_ | Success: 全テスト PASS、cross-package シナリオ全て通過。完了後 log-implementation 記録、tasks.md 更新_

## Phase 4: 仕上げ

- [x] 13. doc.go 拡充 + Example + 最終カバレッジ確認
  - File: `internal/provider/doc.go` (拡充), `internal/provider/example_test.go`, `internal/provider/registry/example_test.go`
  - `doc.go` を「主要な型」「サブパッケージ一覧」「利用パターン」「エラー一覧」「BYOK セキュリティ方針」で拡充
  - `Example_chat` で典型フロー (httptest + claude.New + Chat) を Output コメント付きで示す
  - `registry/Example_verify` で Verifier 注入の最小例
  - `go test -cover ./internal/provider/...` で全パッケージ 90% 以上を確認
  - Purpose: spec 全体の利用者向けドキュメント完成
  - _Leverage: タスク 1-12 全て_
  - _Requirements: 全要件_
  - _Test cases:_
    - Example_chat が godoc で表示され Output 検証 PASS
    - Example_verify が同様に PASS
    - 全パッケージ ≥ 90% カバレッジ
  - _Prompt: Implement the task for spec provider-abstraction, first run spec-workflow-guide to get the workflow guide then implement the task: Role: 利用者向けドキュメントを整備する Go 開発者 | Task: doc.go 拡充 + Example × 2 を実装。カバレッジ 90% 以上を最終確認 | Restrictions: 実 HTTP は使わない (httptest 必須)。Example の出力は決定的に | _Leverage: 全実装_ | _Requirements: 全要件_ | Success: Example PASS、go doc で確認、全パッケージ 90% 以上。完了後 log-implementation 記録、tasks.md `[x]` 最終更新_
