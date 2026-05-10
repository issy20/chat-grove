// Package claude は Anthropic Claude (Messages API) ネイティブ実装を提供する。
//
// 利用例:
//
//	p := claude.New(
//	    claude.WithAPIKey("sk-ant-..."),
//	    claude.WithModel("claude-sonnet-4-6"),
//	)
//	resp, err := p.Chat(ctx, provider.ChatRequest{System: "...", Messages: ...})
//
// Verify は内部で max_tokens=1 の最小チャットを送る (Anthropic は GET 系の
// 軽量エンドポイントを公開していないため)。
package claude
