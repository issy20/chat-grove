package update

import (
	"context"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	persistencefs "github.com/issy20/chat-grove/internal/persistence/fs"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestCheckSync_Success_UpdatesCache(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		_, _ = w.Write([]byte(`{"tag_name":"v3.1.0"}`))
	}))
	defer srv.Close()

	fs := persistencefs.NewMem()
	require.NoError(t, fs.MkdirAll("/cache", 0o700))
	now := time.Date(2026, 5, 13, 12, 0, 0, 0, time.UTC)
	c := NewChecker(
		WithHTTPDoer(srv.Client()),
		WithFS(fs),
		WithCacheDir("/cache"),
		WithClock(func() time.Time { return now }),
		WithEnv(func(string) string { return "" }),
		WithReleaseURL(srv.URL),
	)

	result, err := c.CheckSync(context.Background())
	require.NoError(t, err)
	assert.Equal(t, "3.1.0", result.Latest)
	assert.True(t, result.CheckedAt.Equal(now))

	cached, err := readCache(fs, "/cache/update-check.json")
	require.NoError(t, err)
	assert.Equal(t, "3.1.0", cached.Latest)
}

func TestCheckSync_HTTP500_ReturnsError(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusInternalServerError)
	}))
	defer srv.Close()

	c := NewChecker(
		WithHTTPDoer(srv.Client()),
		WithFS(persistencefs.NewMem()),
		WithCacheDir("/cache"),
		WithEnv(func(string) string { return "" }),
		WithReleaseURL(srv.URL),
	)
	_, err := c.CheckSync(context.Background())
	assert.Error(t, err)
}

func TestCheckSync_CtxCanceled_ReturnsError(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		time.Sleep(100 * time.Millisecond)
		_, _ = w.Write([]byte(`{"tag_name":"v1.0.0"}`))
	}))
	defer srv.Close()

	c := NewChecker(
		WithHTTPDoer(srv.Client()),
		WithFS(persistencefs.NewMem()),
		WithCacheDir("/cache"),
		WithEnv(func(string) string { return "" }),
		WithReleaseURL(srv.URL),
	)
	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	_, err := c.CheckSync(ctx)
	assert.Error(t, err)
}
