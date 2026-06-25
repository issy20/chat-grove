package keychain

import (
	"errors"
	"fmt"

	"github.com/zalando/go-keyring"
)

// service は zalando/go-keyring に渡す現行のサービス名。
const service = "chat-grove"

// legacyService は旧プロダクト名時代のサービス名。起動時の一度きりの移行
// ([NewOSLegacy] 経由) でのみ参照する。
const legacyService = "veer"

// osKeychain は zalando/go-keyring を使った本番用 [Keychain] 実装。
// service はインスタンスごとに保持し、現行/レガシーを切り替えられる。
type osKeychain struct{ service string }

// NewOS は本番用の OS キーチェーン実装を生成する。
//
// macOS Keychain / Linux SecretService / Windows Credential Manager に対し
// `service="chat-grove"`, `user=<provider>` でキーを保存する。
func NewOS() Keychain { return &osKeychain{service: service} }

// NewOSLegacy は旧サービス名 ("veer") にバインドした OS キーチェーン実装を返す。
// 旧バージョンが保存したキーを読み出して現行サービスへ移行する用途専用。
func NewOSLegacy() Keychain { return &osKeychain{service: legacyService} }

func (k osKeychain) Get(provider string) (string, error) {
	v, err := keyring.Get(k.service, provider)
	if err != nil {
		if errors.Is(err, keyring.ErrNotFound) {
			return "", ErrNotInKeychain
		}
		return "", fmt.Errorf("%w: %v", ErrUnavailable, err)
	}
	return v, nil
}

func (k osKeychain) Set(provider, key string) error {
	if err := keyring.Set(k.service, provider, key); err != nil {
		return fmt.Errorf("%w: %v", ErrUnavailable, err)
	}
	return nil
}

func (k osKeychain) Delete(provider string) error {
	err := keyring.Delete(k.service, provider)
	if err == nil {
		return nil
	}
	if errors.Is(err, keyring.ErrNotFound) {
		return nil // 冪等
	}
	return fmt.Errorf("%w: %v", ErrUnavailable, err)
}
