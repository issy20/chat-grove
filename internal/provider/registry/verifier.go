package registry

import (
	"context"

	"github.com/issy20/chat-grove/internal/config"
	"github.com/issy20/chat-grove/internal/provider"
)

// Resolver は [NewVerifier] が必要とする最小インターフェース。
// `*Registry` がそのまま満たすが、テストでは custom resolver を渡せる。
type Resolver interface {
	Get(name string) (provider.Provider, error)
}

// apiKeyVerifier は各 provider 実装が満たす内部インターフェース。
// ネイティブ 3 種と openaicompat はいずれも `Verify(ctx, apiKey) error` を持つ。
type apiKeyVerifier interface {
	Verify(ctx context.Context, apiKey string) error
}

// NewVerifier は [config.Verifier] インターフェースの実装を返す。
//
// 動作:
//  1. r.Get(provider) で Provider を取得 (失敗時はそのまま伝播)
//  2. 取得した Provider を [apiKeyVerifier] にアサート (4 種の組み込み実装は全て満たす)
//  3. p.Verify(ctx, apiKey) を呼び出し、結果を伝播
//
// 万一 Provider が apiKeyVerifier を満たさない場合は [provider.ErrServer]
// 相当の ProviderError を返す (実装ミスを debug 可能に)。
func NewVerifier(r Resolver) config.Verifier {
	return &verifier{r: r}
}

type verifier struct {
	r Resolver
}

func (v *verifier) Verify(ctx context.Context, providerName, apiKey string) error {
	p, err := v.r.Get(providerName)
	if err != nil {
		return err
	}
	akv, ok := p.(apiKeyVerifier)
	if !ok {
		return &provider.ProviderError{
			Provider: providerName,
			Code:     provider.ErrServer,
			Message:  "internal: provider does not implement apiKeyVerifier",
		}
	}
	return akv.Verify(ctx, apiKey)
}
