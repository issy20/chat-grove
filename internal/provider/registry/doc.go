// Package registry は config から Provider 実装への解決を集約する。
//
// 主な公開 API:
//   - [Default] : Claude / OpenAI / Gemini をネイティブ登録した [Registry] を返す
//   - [Registry.Get]: provider 名から [provider.Provider] を生成
//   - [NewVerifier] : [config.Verifier] インターフェースの実装
//
// Get は openai-compat ベースのカスタムプロバイダーを cfg.Providers から
// 動的に組み立てる: cfg.Providers[name] にエントリがあれば endpoint / model /
// apiKey を読んで openaicompat.New を呼ぶ。
package registry
