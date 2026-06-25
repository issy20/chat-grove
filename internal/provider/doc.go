// Package provider は chat-grove CLI から AI プロバイダー (Claude / OpenAI /
// Gemini / OpenAI 互換) への HTTP I/O を抽象化する。
//
// 本パッケージはトップレベルで共通の contract を提供し、各プロバイダーの
// 実装はサブパッケージに分かれる。
//
// # 主要な型
//
//   - [Provider]      : Chat / Name の最小公開 interface
//   - [ChatRequest]   : System / Messages / Model / MaxTokens / GenerateTitle
//   - [ChatResponse]  : Reply (本文) + SessionTitle (1ターン目自動生成、optional)
//   - [Message]       : 会話 1 ターン (Role + Content)
//   - [HTTPDoer]      : テスト時に httptest を注入するための HTTP 抽象
//   - [ProviderError] : Provider/Code/StatusCode/Message でラップしたエラー
//   - [TreeView] / [TreeNode] / [NodeContext]: [BuildSystemPrompt] の入力型
//
// # サブパッケージ
//
//   - internal/provider/claude       : Anthropic Messages API
//   - internal/provider/openai       : OpenAI Chat Completions API
//   - internal/provider/gemini       : Google Gemini generateContent API
//   - internal/provider/openaicompat : 汎用 OpenAI 互換 (Ollama / Groq 等)
//   - internal/provider/registry     : provider 名 → 実装の解決 + config.Verifier 実装
//
// # 利用パターン
//
// テストでは [HTTPDoer] に [net/http/httptest] のクライアントを注入することで、
// 実 HTTP I/O ゼロでプロバイダー実装を検証できる。本番では [NewHTTPClient] で
// 生成したデフォルトクライアント (60s timeout + リダイレクト追跡禁止) を使う。
//
// 典型的な使い方は [registry.Default] で Registry を構築し、
// [registry.Resolver.Get] で provider 名から実装を取り出す:
//
//	r := registry.Default(provider.NewHTTPClient(), cfgManager)
//	p, err := r.Get(cfgManager.GetProvider())
//	if err != nil { ... }
//	resp, err := p.Chat(ctx, provider.ChatRequest{
//	    System:   provider.BuildSystemPrompt(tree, current),
//	    Messages: history,
//	})
//
// # ヘルパ関数
//
//   - [BuildSystemPrompt]      : ツリー概観 + 現在ノードを system prompt に整形
//   - [Summarize]              : 任意 Provider で会話を 100〜200 字に要約
//   - [AppendTitleInstruction] / [ExtractTitle] : 1 ターン目セッションタイトル抽出
//   - [ClassifyStatus]         : HTTP ステータスコード → sentinel エラー変換
//
// # エラー一覧
//
// 公開 sentinel ([errors.Is] で判定可):
//
//   - [ErrAuth]              : 401 / 403 認証失敗
//   - [ErrRateLimit]         : 429 レート制限
//   - [ErrServer]            : 5xx + その他 4xx フォールバック
//   - [ErrNetwork]           : DNS / connect / read 等の transport エラー
//   - [ErrMalformedResponse] : JSON パース失敗 / 想定外レスポンス
//   - [ErrUnknownProvider]   : Registry 未登録 (registry.Get)
//
// すべて [*ProviderError] で詳細ラップされ、Provider 名 / StatusCode /
// Message を保持する。context キャンセルは ProviderError でラップせず
// `ctx.Err()` を直接伝播する。
//
// # BYOK セキュリティ方針
//
//   - API キーはユーザが自前で用意 (BYOK)、本パッケージはサーバ送信を一切しない
//   - Authorization ヘッダ等のキー本体は [ProviderError.Error] / Message に
//     絶対に含めない (各プロバイダー実装でテストにより担保)
//   - HTTP リダイレクトは [NewHTTPClient] で禁止 (認証情報の意図しない流出防止)
//   - ネイティブ 3 プロバイダーは https エンドポイントをハードコード
//   - OpenAI 互換のみユーザ指定 endpoint を許容 (Ollama 等の `http://localhost`
//     ローカル接続向け)
package provider
