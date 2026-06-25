package keychain_test

import (
	"errors"
	"sync"
	"testing"

	"github.com/issy20/chat-grove/internal/config/keychain"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestNewMem_ReturnsKeychain(t *testing.T) {
	var _ keychain.Keychain = keychain.NewMem() // compile-time check
	assert.NotNil(t, keychain.NewMem())
}

func TestMemKeychain_SetThenGet(t *testing.T) {
	k := keychain.NewMem()

	require.NoError(t, k.Set("p1", "secret1"))

	got, err := k.Get("p1")
	require.NoError(t, err)
	assert.Equal(t, "secret1", got)
}

func TestMemKeychain_GetMissing(t *testing.T) {
	k := keychain.NewMem()

	_, err := k.Get("missing")
	require.Error(t, err)
	assert.True(t, errors.Is(err, keychain.ErrNotInKeychain),
		"missing key should return ErrNotInKeychain, got: %v", err)
}

func TestMemKeychain_SetOverwrites(t *testing.T) {
	k := keychain.NewMem()

	require.NoError(t, k.Set("p1", "first"))
	require.NoError(t, k.Set("p1", "second"))

	got, err := k.Get("p1")
	require.NoError(t, err)
	assert.Equal(t, "second", got, "second Set should overwrite the first")
}

func TestMemKeychain_DeleteExisting(t *testing.T) {
	k := keychain.NewMem()
	require.NoError(t, k.Set("p1", "x"))

	require.NoError(t, k.Delete("p1"))

	_, err := k.Get("p1")
	assert.True(t, errors.Is(err, keychain.ErrNotInKeychain))
}

func TestMemKeychain_DeleteIdempotent(t *testing.T) {
	k := keychain.NewMem()

	require.NoError(t, k.Delete("never-set"), "Delete on missing key should be a no-op")
}

func TestMemKeychain_MultipleProviders(t *testing.T) {
	k := keychain.NewMem()
	require.NoError(t, k.Set("claude", "key-a"))
	require.NoError(t, k.Set("openai", "key-b"))

	a, err := k.Get("claude")
	require.NoError(t, err)
	assert.Equal(t, "key-a", a)

	b, err := k.Get("openai")
	require.NoError(t, err)
	assert.Equal(t, "key-b", b)
}

func TestMemKeychain_ConcurrentAccessRaceClean(t *testing.T) {
	// `go test -race` でこのテストがクリーンであることを確認する。
	k := keychain.NewMem()

	var wg sync.WaitGroup
	for i := 0; i < 8; i++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			_ = k.Set("p", "v")
			_, _ = k.Get("p")
			_ = k.Delete("p")
		}()
	}
	wg.Wait()
}

func TestErrNotInKeychain_NotNilAndPrefixed(t *testing.T) {
	require.NotNil(t, keychain.ErrNotInKeychain)
	assert.Contains(t, keychain.ErrNotInKeychain.Error(), "keychain")
}

func TestErrUnavailable_NotNilAndPrefixed(t *testing.T) {
	require.NotNil(t, keychain.ErrUnavailable)
	assert.Contains(t, keychain.ErrUnavailable.Error(), "keychain")
}
