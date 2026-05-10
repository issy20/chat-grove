package config

import "fmt"

// providerTypeOpenAICompat は ProviderConfig.Type に許可される唯一の値。
// 将来別タイプを追加する場合は受け入れ集合をここで拡張する。
const providerTypeOpenAICompat = "openai-compat"

// validateProviderArg は SetXxx 系メソッドの provider 引数を検証する共通ヘルパ。
//
// 空文字は「呼び出し側がそもそも値を渡していない」と解釈し
// [ErrInvalidArgument] を返す。それ以外の不正文字は [InvalidProviderError] を返す。
func validateProviderArg(name string) error {
	if name == "" {
		return fmt.Errorf("%w: provider name is required", ErrInvalidArgument)
	}
	return validateProviderName(name)
}

// SetProvider は現在選択中のプロバイダーを変更し、ディスクに保存する。
//
// バリデーション失敗 / 保存失敗時は内部状態を変更前に戻す (ロールバック)。
func (m *Manager) SetProvider(name string) error {
	if err := validateProviderArg(name); err != nil {
		return err
	}
	old := m.cfg.Provider
	m.cfg.Provider = name
	if err := saveConfig(m.fs, m.baseDir, m.cfg); err != nil {
		m.cfg.Provider = old
		return err
	}
	return nil
}

// SetProviderConfig は指定 provider の接続設定 (Type/Endpoint/Model 等) を保存する。
//
// 既に同名のエントリがある場合は上書き。Type が "openai-compat" 以外なら
// [ErrInvalidArgument] を返し状態は変更しない。
//
// 保存失敗時は新規追加なら削除、上書きなら旧値に戻す。
func (m *Manager) SetProviderConfig(name string, pc ProviderConfig) error {
	if err := validateProviderArg(name); err != nil {
		return err
	}
	if pc.Type != providerTypeOpenAICompat {
		return fmt.Errorf("%w: provider type must be %q, got %q",
			ErrInvalidArgument, providerTypeOpenAICompat, pc.Type)
	}

	old, existed := m.cfg.Providers[name]
	if m.cfg.Providers == nil {
		m.cfg.Providers = make(map[string]ProviderConfig)
	}
	m.cfg.Providers[name] = pc

	if err := saveConfig(m.fs, m.baseDir, m.cfg); err != nil {
		if existed {
			m.cfg.Providers[name] = old
		} else {
			delete(m.cfg.Providers, name)
		}
		return err
	}
	return nil
}

// UnsetProviderConfig は指定 provider のエントリを削除し、ディスクに保存する。
//
// 存在しない provider に対しては no-op (エラーなし)。エントリ削除なしでも
// saveConfig は呼び出されるため、結果として config.json は最新化される。
//
// 保存失敗時は (削除した場合に限り) 旧値を復元する。
func (m *Manager) UnsetProviderConfig(name string) error {
	if err := validateProviderArg(name); err != nil {
		return err
	}
	old, existed := m.cfg.Providers[name]
	delete(m.cfg.Providers, name)

	if err := saveConfig(m.fs, m.baseDir, m.cfg); err != nil {
		if existed {
			if m.cfg.Providers == nil {
				m.cfg.Providers = make(map[string]ProviderConfig)
			}
			m.cfg.Providers[name] = old
		}
		return err
	}
	return nil
}

// SetSummaryAuto は AI 自動要約の有効 / 無効を切り替える。
// 保存失敗時は元の値に戻す。
func (m *Manager) SetSummaryAuto(v bool) error {
	old := m.cfg.Summary.Auto
	m.cfg.Summary.Auto = v
	if err := saveConfig(m.fs, m.baseDir, m.cfg); err != nil {
		m.cfg.Summary.Auto = old
		return err
	}
	return nil
}
