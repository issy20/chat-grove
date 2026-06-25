package config

import (
	"errors"
	"fmt"

	"github.com/issy20/chat-grove/internal/config/keychain"
)

// SaveOutcome は [Manager.SetAPIKey] の保存結果メタデータ。
//
// 上位レイヤ (CLI 等) はこれを見て「キーチェーンに保存できなかったので
// config.json にフォールバックしました」のような UX 通知を出せる。
type SaveOutcome struct {
	UsedKeychain bool   // OS キーチェーンに保存できたか
	FallbackUsed bool   // config.json への fallback を使ったか (UsedKeychain との排他)
	Reason       string // FallbackUsed=true 時の理由 (キーチェーンエラーメッセージ)
}

// SetAPIKey は provider の API キーを保存する。
//
// まずキーチェーンへの保存を試み、失敗した場合のみ config.json の APIKeys
// マップにフォールバックする (どちらか一方にしか保存しない)。フォールバック時の
// 詳細は戻り値の [SaveOutcome] を参照。
//
// バリデーション:
//   - provider == "" → [ErrInvalidArgument]
//   - key == ""      → [ErrInvalidArgument]
func (m *Manager) SetAPIKey(provider, key string) (SaveOutcome, error) {
	if err := validateProviderArg(provider); err != nil {
		return SaveOutcome{}, err
	}
	if key == "" {
		return SaveOutcome{}, fmt.Errorf("%w: api key is required", ErrInvalidArgument)
	}

	if err := m.keystore.Set(provider, key); err == nil {
		return SaveOutcome{UsedKeychain: true}, nil
	} else {
		// fallback: config.json に保存
		oldVal, existed := m.cfg.APIKeys[provider]
		if m.cfg.APIKeys == nil {
			m.cfg.APIKeys = make(map[string]string)
		}
		m.cfg.APIKeys[provider] = key

		if saveErr := saveConfig(m.fs, m.baseDir, m.cfg); saveErr != nil {
			if existed {
				m.cfg.APIKeys[provider] = oldVal
			} else {
				delete(m.cfg.APIKeys, provider)
			}
			return SaveOutcome{}, saveErr
		}
		return SaveOutcome{FallbackUsed: true, Reason: err.Error()}, nil
	}
}

// GetAPIKey は provider の API キーをキーチェーン → config.json の順で取得する。
//
// 戻り値:
//   - キー発見 → 値とともに nil
//   - キーチェーン取得時の [keychain.ErrNotInKeychain]: config.json を確認
//   - 両方なし → [*KeyNotSetError] (errors.Is で [ErrKeyNotSet])
//   - キーチェーンが NotInKeychain 以外のエラー → そのまま伝播
//   - provider == "" → [ErrInvalidArgument]
func (m *Manager) GetAPIKey(provider string) (string, error) {
	if err := validateProviderArg(provider); err != nil {
		return "", err
	}

	v, err := m.keystore.Get(provider)
	if err == nil {
		return v, nil
	}
	if !errors.Is(err, keychain.ErrNotInKeychain) {
		return "", err
	}

	if v, ok := m.cfg.APIKeys[provider]; ok {
		return v, nil
	}
	return "", &KeyNotSetError{Provider: provider}
}

// UnsetAPIKey は provider の API キーをキーチェーンと config.json の両方から削除する。
//
// 不在のエントリは no-op (冪等) として扱う。キーチェーンの Delete は実装が
// 冪等を保証 (NotFound はエラーにしない) する前提。それ以外のキーチェーン
// エラーはそのまま伝播する。
//
// provider == "" → [ErrInvalidArgument]
func (m *Manager) UnsetAPIKey(provider string) error {
	if err := validateProviderArg(provider); err != nil {
		return err
	}

	if err := m.keystore.Delete(provider); err != nil {
		return err
	}

	oldVal, existed := m.cfg.APIKeys[provider]
	if !existed {
		return nil
	}
	delete(m.cfg.APIKeys, provider)
	if err := saveConfig(m.fs, m.baseDir, m.cfg); err != nil {
		if m.cfg.APIKeys == nil {
			m.cfg.APIKeys = make(map[string]string)
		}
		m.cfg.APIKeys[provider] = oldVal
		return err
	}
	return nil
}
