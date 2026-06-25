package config

// docVersion は config.json のスキーマバージョン。互換性のないスキーマ変更が
// 必要になったらインクリメントする。
const docVersion = 1

// Config は chat-grove CLI の永続設定を表すトップレベル構造体。
type Config struct {
	Version   int                       `json:"version"`
	Provider  string                    `json:"provider,omitempty"`
	Providers map[string]ProviderConfig `json:"providers,omitempty"`
	Session   SessionConfig             `json:"session,omitempty"`
	Update    UpdateConfig              `json:"update,omitempty"`
	Summary   SummaryConfig             `json:"summary,omitempty"`
	// APIKeys はキーチェーンが利用できない場合のフォールバック保存先。
	// 通常はキーチェーンに保存され、ここは nil/空マップのまま。
	APIKeys map[string]string `json:"apiKeys,omitempty"`
}

// ProviderConfig は OpenAI 互換プロバイダーの接続情報。
type ProviderConfig struct {
	Type     string `json:"type"` // 現状は "openai-compat" のみ許可
	Endpoint string `json:"endpoint,omitempty"`
	Model    string `json:"model,omitempty"`
	// APIKey はフォールバック専用。通常はキーチェーンに保存される。
	APIKey string `json:"apiKey,omitempty"`
}

// SessionConfig はセッション管理関連の設定。
type SessionConfig struct {
	MaxSessions         int `json:"maxSessions,omitempty"`
	AutoDeleteAfterDays int `json:"autoDeleteAfterDays,omitempty"`
}

// UpdateConfig はアップデート通知関連の設定。
//
// Notify は omitempty を付与しない: ユーザが明示的に false を保存したとき、
// load 時にデフォルト (true) で上書きされてしまうのを防ぐため
// (omitempty + デフォルトマージの相互作用)。
type UpdateConfig struct {
	Notify   bool   `json:"notify"`
	Interval string `json:"interval,omitempty"`
}

// SummaryConfig は AI 自動要約関連の設定。
// Auto に omitempty を付与しない理由は [UpdateConfig.Notify] と同じ。
type SummaryConfig struct {
	Auto bool `json:"auto"`
}

// defaultConfig はインストール直後・初回起動時のデフォルト設定を返す。
//
// Provider は空のまま (ユーザーが SetProvider で選択する必要がある)。
// その他の項目は SPECIFICATION.md の既定値を採用。
func defaultConfig() Config {
	return Config{
		Version: docVersion,
		Session: SessionConfig{
			MaxSessions:         100,
			AutoDeleteAfterDays: 30,
		},
		Update: UpdateConfig{
			Notify:   true,
			Interval: "24h",
		},
		Summary: SummaryConfig{
			Auto: true,
		},
	}
}
