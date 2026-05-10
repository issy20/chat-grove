package config

import (
	"context"
	"errors"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestVerifierFunc_ImplementsVerifier(t *testing.T) {
	var _ Verifier = VerifierFunc(func(_ context.Context, _, _ string) error { return nil })
}

func TestVerifierFunc_ForwardsArgsAndReturn(t *testing.T) {
	var gotProvider, gotKey string
	var gotCtxKey ctxKey = "trace"

	v := VerifierFunc(func(ctx context.Context, provider, key string) error {
		gotProvider = provider
		gotKey = key
		assert.Equal(t, "value", ctx.Value(gotCtxKey))
		return nil
	})

	ctx := context.WithValue(context.Background(), gotCtxKey, "value")
	require.NoError(t, v.Verify(ctx, "openai", "sk-1234"))
	assert.Equal(t, "openai", gotProvider)
	assert.Equal(t, "sk-1234", gotKey)
}

func TestVerifierFunc_PropagatesError(t *testing.T) {
	wantErr := errors.New("invalid key")
	v := VerifierFunc(func(_ context.Context, _, _ string) error { return wantErr })
	err := v.Verify(context.Background(), "openai", "k")
	assert.ErrorIs(t, err, wantErr)
}

// ctxKey は context.WithValue の typed key (lint 警告回避)。
type ctxKey string
