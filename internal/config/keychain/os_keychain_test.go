package keychain_test

import (
	"errors"
	"os"
	"testing"

	"github.com/issy20/chat-grove/internal/config/keychain"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestNewOS_ReturnsKeychain(t *testing.T) {
	var _ keychain.Keychain = keychain.NewOS() // compile-time check
	assert.NotNil(t, keychain.NewOS())
}

// TestOSKeychain_Smoke は実 OS キーチェーンに対する smoke test。
// CI 環境で keychain が無効化されている場合は skip。
func TestOSKeychain_Smoke(t *testing.T) {
	if os.Getenv("CHATGROVE_SKIP_OS_KEYCHAIN") != "" {
		t.Skip("CHATGROVE_SKIP_OS_KEYCHAIN set, skipping OS keychain smoke test")
	}

	k := keychain.NewOS()
	const provider = "chat-grove-test-do-not-use"

	// クリーンアップを保証
	t.Cleanup(func() { _ = k.Delete(provider) })

	// Set
	err := k.Set(provider, "smoke-value")
	if err != nil {
		// CI 環境などでバックエンドが無い場合は ErrUnavailable で wrap される
		require.True(t, errors.Is(err, keychain.ErrUnavailable),
			"keychain Set failed but not ErrUnavailable: %v", err)
		t.Skipf("OS keychain unavailable: %v", err)
	}

	// Get
	got, err := k.Get(provider)
	require.NoError(t, err)
	assert.Equal(t, "smoke-value", got)

	// Delete
	require.NoError(t, k.Delete(provider))

	// Get after Delete
	_, err = k.Get(provider)
	require.Error(t, err)
	assert.True(t, errors.Is(err, keychain.ErrNotInKeychain))
}

func TestOSKeychain_DeleteIsIdempotent_Smoke(t *testing.T) {
	if os.Getenv("CHATGROVE_SKIP_OS_KEYCHAIN") != "" {
		t.Skip("CHATGROVE_SKIP_OS_KEYCHAIN set, skipping OS keychain smoke test")
	}

	k := keychain.NewOS()
	const provider = "chat-grove-test-never-set"

	err := k.Delete(provider)
	if err != nil {
		// バックエンドエラー (Unavailable) なら skip、それ以外は失敗
		if errors.Is(err, keychain.ErrUnavailable) {
			t.Skipf("OS keychain unavailable: %v", err)
		}
		require.NoError(t, err, "Delete on missing key should be a no-op")
	}
}
