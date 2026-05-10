package keychain

import "errors"

// Keychain は OS キーチェーン操作の抽象。本番では [NewOS] (zalando/go-keyring
// ラッパ) を使い、テストでは [NewMem] (in-memory 実装) を注入する。
type Keychain interface {
	// Get は provider 名に対応するキーを返す。未発見時は [ErrNotInKeychain]。
	Get(provider string) (string, error)

	// Set は provider 名でキーを保存する。同名は上書きされる。
	Set(provider, key string) error

	// Delete は provider 名のキーを削除する。存在しなくてもエラーを返さない (冪等)。
	Delete(provider string) error
}

// keychain パッケージが返す sentinel エラー。
var (
	ErrNotInKeychain = errors.New("keychain: key not found")
	ErrUnavailable   = errors.New("keychain: not available")
)
