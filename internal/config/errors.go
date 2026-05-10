package config

import (
	"errors"
	"fmt"
)

// 設定管理レイヤが返す sentinel エラー。
// 上位レイヤは [errors.Is] でこれらを判定できる。
var (
	ErrKeyNotSet             = errors.New("config: api key not set")
	ErrInvalidArgument       = errors.New("config: invalid argument")
	ErrCorrupted             = errors.New("config: file corrupted")
	ErrVerifierNotConfigured = errors.New("config: verifier not configured")
	ErrInvalidProvider       = errors.New("config: invalid provider name")
	ErrIO                    = errors.New("config: io error")
)

// CorruptedError は config.json のパース失敗時に返されるラップ型。
// errors.Is(err, ErrCorrupted) で判定可能。
type CorruptedError struct {
	Path   string
	Reason string
}

func (e *CorruptedError) Error() string {
	return fmt.Sprintf("config: file corrupted: %s: %s", e.Path, e.Reason)
}

func (e *CorruptedError) Unwrap() error { return ErrCorrupted }

// KeyNotSetError は GetAPIKey / Verify 等で API キーが未設定の場合に返される
// ラップ型。errors.Is(err, ErrKeyNotSet) で判定可能。
type KeyNotSetError struct {
	Provider string
}

func (e *KeyNotSetError) Error() string {
	return fmt.Sprintf("config: api key not set for provider %q", e.Provider)
}

func (e *KeyNotSetError) Unwrap() error { return ErrKeyNotSet }

// InvalidProviderError は provider 名がホワイトリスト検証に通らなかった場合の
// ラップ型。errors.Is(err, ErrInvalidProvider) で判定可能。
type InvalidProviderError struct {
	Name string
}

func (e *InvalidProviderError) Error() string {
	return fmt.Sprintf("config: invalid provider name: %q", e.Name)
}

func (e *InvalidProviderError) Unwrap() error { return ErrInvalidProvider }
