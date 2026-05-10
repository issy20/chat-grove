package config

import "context"

// Verifier は API キーがプロバイダーに対して有効かどうかを検証する境界インターフェース。
//
// 実装は本パッケージには含まれない (DIP)。実装側 (例: provider-abstraction) で
// HTTP クライアントを保持し、本インターフェースを満たす型を [WithVerifier] で
// Manager に注入する。
//
// Verify はネットワーク I/O を伴うため context.Context でキャンセル可能にすること。
// 戻り値 nil は「キーが有効」を意味し、error は「無効 or 検証不能」を意味する。
type Verifier interface {
	Verify(ctx context.Context, provider, apiKey string) error
}

// VerifierFunc は [Verifier] の関数アダプタ。テスト等でモック実装を簡潔に
// 書きたい場合に利用する。
//
//	v := config.VerifierFunc(func(ctx context.Context, p, k string) error { return nil })
//	m, _ := config.New(config.WithVerifier(v))
type VerifierFunc func(ctx context.Context, provider, apiKey string) error

// Verify は [Verifier] インターフェースを満たすため、関数値そのものを呼び出す。
func (f VerifierFunc) Verify(ctx context.Context, provider, apiKey string) error {
	return f(ctx, provider, apiKey)
}
