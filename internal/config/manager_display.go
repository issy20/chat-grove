package config

import (
	"errors"

	"github.com/issy20/chat-grove/internal/config/keychain"
)

// DisplayInfo は `chatgrove config get` 等の表示用に整形された設定スナップショット。
//
// [Manager.Snapshot] と異なり、APIKey フィールドは [Providers] からは除外され、
// API キーは [APIKeyStatus] にマスク済み形式 (例: "sk-ant-...wxyz") として
// 集約される。利用者は本構造体を読み取り専用として扱う想定 (mutate しても
// Manager 内部に影響しないようディープコピーで構築)。
type DisplayInfo struct {
	Provider     string
	Providers    map[string]ProviderConfig // APIKey は常に空
	Summary      SummaryConfig
	APIKeyStatus map[string]APIKeyStatus
}

// APIKeyStatus は単一プロバイダーの API キー保存状況を表す表示用値。
type APIKeyStatus struct {
	Set         bool   // どこかに保存されているか
	Masked      string // マスク済みキー (Set=false なら "")
	StorageType string // "keychain" / "config" / "" (未設定)
}

// knownProviders は API キー存在確認時に常にチェックする組み込みプロバイダー。
// cfg.Providers にユーザが追加したエントリも DisplayInfo に含まれる。
var knownProviders = []string{"claude", "openai", "gemini"}

// Display は表示用に整形した [DisplayInfo] を返す。
//
// 含まれる API キーステータス:
//   - knownProviders 全て (常に APIKeyStatus に登場、未設定なら Set=false)
//   - cfg.Providers のキー (ユーザが追加したカスタムプロバイダー)
//
// StorageType の判定:
//   - keychain.Get 成功     → "keychain"
//   - keychain になく cfg にあり → "config"
//   - 両方になし / その他のキーチェーンエラー → ""
//
// メソッドは saveConfig を呼ばず副作用なし。
func (m *Manager) Display() DisplayInfo {
	di := DisplayInfo{
		Provider:     m.cfg.Provider,
		Providers:    make(map[string]ProviderConfig, len(m.cfg.Providers)),
		Summary:      m.cfg.Summary,
		APIKeyStatus: make(map[string]APIKeyStatus),
	}

	// Providers コピー (APIKey フィールドを意図的に空に)
	for k, v := range m.cfg.Providers {
		v.APIKey = ""
		di.Providers[k] = v
	}

	// 表示対象プロバイダー集合: knownProviders ∪ cfg.Providers のキー
	seen := make(map[string]struct{}, len(knownProviders)+len(m.cfg.Providers))
	for _, p := range knownProviders {
		seen[p] = struct{}{}
	}
	for p := range m.cfg.Providers {
		seen[p] = struct{}{}
	}

	for p := range seen {
		di.APIKeyStatus[p] = m.apiKeyStatusFor(p)
	}

	return di
}

// apiKeyStatusFor は単一プロバイダーの保存場所判定 + マスク生成を行う内部ヘルパ。
func (m *Manager) apiKeyStatusFor(provider string) APIKeyStatus {
	v, err := m.keystore.Get(provider)
	if err == nil {
		return APIKeyStatus{Set: true, Masked: maskAPIKey(v), StorageType: "keychain"}
	}
	if !errors.Is(err, keychain.ErrNotInKeychain) {
		// キーチェーン障害等。表示上は「未設定」扱い (ユーザに混乱を与えないため)
		return APIKeyStatus{}
	}
	if v, ok := m.cfg.APIKeys[provider]; ok {
		return APIKeyStatus{Set: true, Masked: maskAPIKey(v), StorageType: "config"}
	}
	return APIKeyStatus{}
}
