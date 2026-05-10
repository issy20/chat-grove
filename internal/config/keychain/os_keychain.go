package keychain

import (
	"errors"
	"fmt"

	"github.com/zalando/go-keyring"
)

// service は zalando/go-keyring に渡す固定のサービス名。
const service = "veer"

// osKeychain は zalando/go-keyring を使った本番用 [Keychain] 実装。
type osKeychain struct{}

// NewOS は本番用の OS キーチェーン実装を生成する。
//
// macOS Keychain / Linux SecretService / Windows Credential Manager に対し
// `service="veer"`, `user=<provider>` でキーを保存する。
func NewOS() Keychain { return &osKeychain{} }

func (osKeychain) Get(provider string) (string, error) {
	v, err := keyring.Get(service, provider)
	if err != nil {
		if errors.Is(err, keyring.ErrNotFound) {
			return "", ErrNotInKeychain
		}
		return "", fmt.Errorf("%w: %v", ErrUnavailable, err)
	}
	return v, nil
}

func (osKeychain) Set(provider, key string) error {
	if err := keyring.Set(service, provider, key); err != nil {
		return fmt.Errorf("%w: %v", ErrUnavailable, err)
	}
	return nil
}

func (osKeychain) Delete(provider string) error {
	err := keyring.Delete(service, provider)
	if err == nil {
		return nil
	}
	if errors.Is(err, keyring.ErrNotFound) {
		return nil // 冪等
	}
	return fmt.Errorf("%w: %v", ErrUnavailable, err)
}
