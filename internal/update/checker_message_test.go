package update

import (
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	persistencefs "github.com/issy20/chat-grove/internal/persistence/fs"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func makeCheckerWithCache(t *testing.T, envVal string, cached *cachedResult) *Checker {
	t.Helper()
	srv := httptest.NewServer(http.HandlerFunc(func(http.ResponseWriter, *http.Request) {}))
	t.Cleanup(srv.Close)
	fs := persistencefs.NewMem()
	require.NoError(t, fs.MkdirAll("/cache", 0o700))
	if cached != nil {
		require.NoError(t, writeCache(fs, "/cache/update-check.json", *cached))
	}
	return NewChecker(
		WithHTTPDoer(srv.Client()),
		WithFS(fs),
		WithCacheDir("/cache"),
		WithEnv(func(string) string { return envVal }),
		WithReleaseURL(srv.URL),
	)
}

func TestBannerMessage_NoUpdateEnv_ReturnsEmpty(t *testing.T) {
	c := makeCheckerWithCache(t, "1", &cachedResult{Latest: "9.9.9", CheckedAt: time.Now()})
	assert.Equal(t, "", c.BannerMessage("1.0.0"))
}

func TestBannerMessage_DevBuild_ReturnsEmpty(t *testing.T) {
	c := makeCheckerWithCache(t, "", &cachedResult{Latest: "9.9.9", CheckedAt: time.Now()})
	assert.Equal(t, "", c.BannerMessage("dev"))
}

func TestBannerMessage_NoCache_ReturnsEmpty(t *testing.T) {
	c := makeCheckerWithCache(t, "", nil)
	assert.Equal(t, "", c.BannerMessage("1.0.0"))
}

func TestBannerMessage_NewerAvailable_ReturnsMessage(t *testing.T) {
	c := makeCheckerWithCache(t, "", &cachedResult{Latest: "1.1.0", CheckedAt: time.Now()})
	out := c.BannerMessage("1.0.0")
	assert.Contains(t, out, "1.1.0")
	assert.Contains(t, out, "⚠")
}

func TestBannerMessage_Equal_ReturnsEmpty(t *testing.T) {
	c := makeCheckerWithCache(t, "", &cachedResult{Latest: "1.0.0", CheckedAt: time.Now()})
	assert.Equal(t, "", c.BannerMessage("1.0.0"))
}

func TestBannerMessage_CurrentNewerThanCache_ReturnsEmpty(t *testing.T) {
	c := makeCheckerWithCache(t, "", &cachedResult{Latest: "0.9.0", CheckedAt: time.Now()})
	assert.Equal(t, "", c.BannerMessage("1.0.0"))
}

func TestBannerMessage_CorruptCache_ReturnsEmpty(t *testing.T) {
	fs := persistencefs.NewMem()
	require.NoError(t, fs.MkdirAll("/cache", 0o700))
	require.NoError(t, fs.WriteFile("/cache/update-check.json", []byte("garbage"), 0o600))
	c := NewChecker(
		WithFS(fs),
		WithCacheDir("/cache"),
		WithEnv(func(string) string { return "" }),
	)
	assert.Equal(t, "", c.BannerMessage("1.0.0"))
}
