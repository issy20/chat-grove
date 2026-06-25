package config_test

import (
	"errors"
	"fmt"

	"github.com/issy20/chat-grove/internal/config"
	"github.com/issy20/chat-grove/internal/config/keychain"
	persistencefs "github.com/issy20/chat-grove/internal/persistence/fs"
)

// Example はテスト容易な依存注入 (memfs + memkc) を用いて典型的な
// 設定ライフサイクルを示す。本番では引数なしの config.New() で OS 既定の
// baseDir / OS Keychain / OS FS が使われる。
func Example() {
	mem := persistencefs.NewMem()
	mk := keychain.NewMem()

	m, err := config.New(
		config.WithBaseDir("/example/chat-grove"),
		config.WithFS(mem),
		config.WithKeychain(mk),
	)
	if err != nil {
		panic(err)
	}

	// プロバイダー選択
	_ = m.SetProvider("claude")

	// API キー保存 (キーチェーン優先 → 失敗時のみ config.json にフォールバック)
	out, _ := m.SetAPIKey("claude", "sk-ant-secret-1234567890")
	fmt.Println("UsedKeychain:", out.UsedKeychain)

	// 取得 (キーチェーン → config.json の順で検索)
	key, _ := m.GetAPIKey("claude")
	fmt.Println("Got key:", key)

	// 未設定キーは KeyNotSetError
	_, err = m.GetAPIKey("gemini")
	fmt.Println("Missing is KeyNotSet:", errors.Is(err, config.ErrKeyNotSet))

	// Output:
	// UsedKeychain: true
	// Got key: sk-ant-secret-1234567890
	// Missing is KeyNotSet: true
}
