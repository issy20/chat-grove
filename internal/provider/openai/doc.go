// Package openai は OpenAI Chat Completions API ネイティブ実装を提供する。
//
// 利用例:
//
//	p := openai.New(
//	    openai.WithAPIKey("sk-..."),
//	    openai.WithModel("gpt-4o"),
//	)
//	resp, err := p.Chat(ctx, provider.ChatRequest{System: "...", Messages: ...})
//
// Verify は GET /v1/models で疎通確認する (軽量)。
package openai
