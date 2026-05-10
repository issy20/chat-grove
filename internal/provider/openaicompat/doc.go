// Package openaicompat は OpenAI 互換 API を提供する任意のサービス
// (Ollama / Groq / カスタムエンドポイント) を 1 つの実装で扱うためのパッケージ。
//
// 利用例:
//
//	p := openaicompat.New(
//	    openaicompat.WithEndpoint("http://localhost:11434/v1"),
//	    openaicompat.WithModel("llama3.2"),
//	)
//	// API キー不要 (Ollama)
//
//	p := openaicompat.New(
//	    openaicompat.WithEndpoint("https://api.groq.com/openai/v1"),
//	    openaicompat.WithAPIKey("gsk_..."),
//	    openaicompat.WithModel("llama-3.3-70b-versatile"),
//	)
//
// apiKey が空のとき Authorization ヘッダは送信しない (Ollama 等の
// 認証不要環境向け)。endpoint の末尾スラッシュ有無に関わらず
// /chat/completions を正しく結合する。
package openaicompat
