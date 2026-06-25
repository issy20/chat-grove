package config

import (
	"context"
	"errors"
	"testing"

	"github.com/issy20/chat-grove/internal/config/keychain"
	persistencefs "github.com/issy20/chat-grove/internal/persistence/fs"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestVerify_NoVerifierReturnsErrVerifierNotConfigured(t *testing.T) {
	m, _, _ := newTestManager(t) // verifier 未注入
	err := m.Verify(context.Background(), "openai")
	require.Error(t, err)
	assert.True(t, errors.Is(err, ErrVerifierNotConfigured))
}

func TestVerify_SuccessReturnsNil(t *testing.T) {
	mem := persistencefs.NewMem()
	require.NoError(t, mem.MkdirAll("/chat-grove", 0o700))
	mk := keychain.NewMem()
	require.NoError(t, mk.Set("openai", "sk-valid"))

	v := VerifierFunc(func(_ context.Context, _, _ string) error { return nil })
	m, err := New(WithBaseDir("/chat-grove"), WithFS(mem), WithKeychain(mk), WithVerifier(v))
	require.NoError(t, err)

	require.NoError(t, m.Verify(context.Background(), "openai"))
}

func TestVerify_VerifierErrorIsPropagated(t *testing.T) {
	mem := persistencefs.NewMem()
	require.NoError(t, mem.MkdirAll("/chat-grove", 0o700))
	mk := keychain.NewMem()
	require.NoError(t, mk.Set("openai", "sk-bad"))

	wantErr := errors.New("upstream rejected")
	v := VerifierFunc(func(_ context.Context, _, _ string) error { return wantErr })
	m, err := New(WithBaseDir("/chat-grove"), WithFS(mem), WithKeychain(mk), WithVerifier(v))
	require.NoError(t, err)

	err = m.Verify(context.Background(), "openai")
	assert.ErrorIs(t, err, wantErr)
}

func TestVerify_KeyNotSetSkipsVerifier(t *testing.T) {
	mem := persistencefs.NewMem()
	require.NoError(t, mem.MkdirAll("/chat-grove", 0o700))

	called := 0
	v := VerifierFunc(func(_ context.Context, _, _ string) error {
		called++
		return nil
	})
	m, err := New(WithBaseDir("/chat-grove"), WithFS(mem), WithKeychain(keychain.NewMem()), WithVerifier(v))
	require.NoError(t, err)

	err = m.Verify(context.Background(), "openai")
	require.Error(t, err)
	assert.True(t, errors.Is(err, ErrKeyNotSet))
	assert.Zero(t, called, "Verifier should NOT be called when key is missing")
}

func TestVerify_EmptyProviderSkipsKeyLookup(t *testing.T) {
	mem := persistencefs.NewMem()
	require.NoError(t, mem.MkdirAll("/chat-grove", 0o700))

	called := 0
	v := VerifierFunc(func(_ context.Context, _, _ string) error {
		called++
		return nil
	})
	m, err := New(WithBaseDir("/chat-grove"), WithFS(mem), WithKeychain(keychain.NewMem()), WithVerifier(v))
	require.NoError(t, err)

	err = m.Verify(context.Background(), "")
	require.Error(t, err)
	assert.True(t, errors.Is(err, ErrInvalidArgument))
	assert.Zero(t, called, "Verifier should NOT be called when provider is invalid")
}

func TestVerify_PropagatesContext(t *testing.T) {
	mem := persistencefs.NewMem()
	require.NoError(t, mem.MkdirAll("/chat-grove", 0o700))
	mk := keychain.NewMem()
	require.NoError(t, mk.Set("openai", "sk-valid"))

	v := VerifierFunc(func(ctx context.Context, _, _ string) error {
		return ctx.Err() // キャンセル済みなら ctx.Err() != nil
	})
	m, err := New(WithBaseDir("/chat-grove"), WithFS(mem), WithKeychain(mk), WithVerifier(v))
	require.NoError(t, err)

	ctx, cancel := context.WithCancel(context.Background())
	cancel() // 既にキャンセル

	err = m.Verify(ctx, "openai")
	assert.ErrorIs(t, err, context.Canceled)
}
