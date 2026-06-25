package registry

import (
	"github.com/issy20/chat-grove/internal/config"
	"github.com/issy20/chat-grove/internal/provider"
	"github.com/issy20/chat-grove/internal/provider/claude"
	"github.com/issy20/chat-grove/internal/provider/gemini"
	"github.com/issy20/chat-grove/internal/provider/openai"
	"github.com/issy20/chat-grove/internal/provider/openaicompat"
)

// ConfigSource は Registry が必要とする最小の設定アクセス API。
//
// `*config.Manager` がそのまま満たすが、テストではスタブで置き換え可能。
type ConfigSource interface {
	GetProvider() string
	GetAPIKey(name string) (string, error)
	Snapshot() config.Config
}

// Registry は provider 名 → [provider.Provider] の解決器。
//
// インスタンスは [Default] で生成する。Get はステートレスで、毎回新しい
// Provider 値を生成する (キャッシュなし)。
type Registry struct {
	httpDoer provider.HTTPDoer
	cfg      ConfigSource
}

// Default は本番デフォルトの Registry を返す。
//
// ネイティブ 3 種 (claude / openai / gemini) はビルトインで解決可能。
// それ以外の名前は [Registry.Get] 時に cfg.Snapshot().Providers から
// openai-compat エントリを探す。
func Default(httpDoer provider.HTTPDoer, cfg ConfigSource) *Registry {
	return &Registry{httpDoer: httpDoer, cfg: cfg}
}

// nativeProviders は Get がビルトインで解決できる名前の集合。
var nativeProviders = map[string]bool{
	"claude": true,
	"openai": true,
	"gemini": true,
}

// Get は name に対応する Provider を返す。
//
// 解決順:
//  1. ネイティブ 3 種なら、cfg.GetAPIKey(name) でキーを取得して各 New を呼ぶ
//  2. cfg.Snapshot().Providers[name] にエントリがあれば openaicompat を組み立てる
//     - API キーは cfg.GetAPIKey(name) を優先、未設定なら ProviderConfig.APIKey、
//       それもなければ空文字 (Authorization なし、Ollama 等向け)
//  3. それ以外は [provider.ErrUnknownProvider]
func (r *Registry) Get(name string) (provider.Provider, error) {
	if nativeProviders[name] {
		key, err := r.cfg.GetAPIKey(name)
		if err != nil {
			return nil, err
		}
		switch name {
		case "claude":
			return claude.New(claude.WithAPIKey(key), claude.WithHTTPDoer(r.httpDoer)), nil
		case "openai":
			return openai.New(openai.WithAPIKey(key), openai.WithHTTPDoer(r.httpDoer)), nil
		case "gemini":
			return gemini.New(gemini.WithAPIKey(key), gemini.WithHTTPDoer(r.httpDoer)), nil
		}
	}

	snap := r.cfg.Snapshot()
	pc, ok := snap.Providers[name]
	if !ok {
		return nil, &provider.ProviderError{
			Provider: name,
			Code:     provider.ErrUnknownProvider,
		}
	}

	opts := []openaicompat.Option{
		openaicompat.WithEndpoint(pc.Endpoint),
		openaicompat.WithModel(pc.Model),
		openaicompat.WithHTTPDoer(r.httpDoer),
	}
	// API キー解決: keychain (cfg.GetAPIKey) → ProviderConfig.APIKey → なし
	if key, err := r.cfg.GetAPIKey(name); err == nil {
		opts = append(opts, openaicompat.WithAPIKey(key))
	} else if pc.APIKey != "" {
		opts = append(opts, openaicompat.WithAPIKey(pc.APIKey))
	}
	return openaicompat.New(opts...), nil
}
