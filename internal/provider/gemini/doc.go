// Package gemini は Google Gemini (generateContent API) ネイティブ実装を提供する。
//
// 利用例:
//
//	p := gemini.New(
//	    gemini.WithAPIKey("AIza..."),
//	    gemini.WithModel("gemini-2.5-pro"),
//	)
//
// API キーは URL クエリパラメータ (?key=) として送信されるため、
// エラーメッセージや URL ログ出力時はキーが含まれないよう注意する
// (本パッケージの ProviderError には含めていない)。
//
// Gemini はロールが "user" / "model" のため、内部で "assistant" → "model"
// に変換する (provider.RoleAssistant との対応)。
package gemini
