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

// setupCheckerEnv はテスト用に env / fs / clock を制御できる Checker を返す。
func setupCheckerEnv(t *testing.T, srv *httptest.Server, envVal string, now time.Time) (*Checker, persistencefs.FS) {
	t.Helper()
	fs := persistencefs.NewMem()
	require.NoError(t, fs.MkdirAll("/cache", 0o700))
	c := NewChecker(
		WithHTTPDoer(srv.Client()),
		WithFS(fs),
		WithCacheDir("/cache"),
		WithClock(func() time.Time { return now }),
		WithEnv(func(string) string { return envVal }),
		WithReleaseURL(srv.URL),
	)
	return c, fs
}

func TestCheckInBackground_CHATGROVE_NO_UPDATE_CHECK_Skip(t *testing.T) {
	called := false
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		called = true
	}))
	defer srv.Close()

	c, _ := setupCheckerEnv(t, srv, "1", time.Now())
	c.CheckInBackground("1.0.0")
	c.waitBackground()
	assert.False(t, called, "HTTP should not be called when CHATGROVE_NO_UPDATE_CHECK=1")
}

func TestCheckInBackground_DevBuild_Skip(t *testing.T) {
	called := false
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		called = true
	}))
	defer srv.Close()

	c, _ := setupCheckerEnv(t, srv, "", time.Now())
	c.CheckInBackground("dev")
	c.waitBackground()
	assert.False(t, called)
}

func TestCheckInBackground_TTLNotExpired_Skip(t *testing.T) {
	called := false
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		called = true
	}))
	defer srv.Close()

	now := time.Date(2026, 5, 13, 10, 0, 0, 0, time.UTC)
	c, fs := setupCheckerEnv(t, srv, "", now)
	// 23h 前にチェック済み (TTL 24h 以内)
	require.NoError(t, writeCache(fs, "/cache/update-check.json", cachedResult{
		Latest:    "1.0.0",
		CheckedAt: now.Add(-23 * time.Hour),
	}))

	c.CheckInBackground("1.0.0")
	c.waitBackground()
	assert.False(t, called)
}

func TestCheckInBackground_TTLExpired_FetchesAndCaches(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		_, _ = w.Write([]byte(`{"tag_name":"v1.1.0"}`))
	}))
	defer srv.Close()

	now := time.Date(2026, 5, 13, 10, 0, 0, 0, time.UTC)
	c, fs := setupCheckerEnv(t, srv, "", now)
	// 25h 前 (TTL 切れ)
	require.NoError(t, writeCache(fs, "/cache/update-check.json", cachedResult{
		Latest:    "1.0.0",
		CheckedAt: now.Add(-25 * time.Hour),
	}))

	c.CheckInBackground("1.0.0")
	c.waitBackground()

	cached, err := readCache(fs, "/cache/update-check.json")
	require.NoError(t, err)
	assert.Equal(t, "1.1.0", cached.Latest)
	assert.True(t, cached.CheckedAt.Equal(now))
}

func TestCheckInBackground_NoCache_FetchesAndCaches(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		_, _ = w.Write([]byte(`{"tag_name":"2.0.0"}`))
	}))
	defer srv.Close()

	now := time.Date(2026, 5, 13, 10, 0, 0, 0, time.UTC)
	c, fs := setupCheckerEnv(t, srv, "", now)
	c.CheckInBackground("1.0.0")
	c.waitBackground()

	cached, err := readCache(fs, "/cache/update-check.json")
	require.NoError(t, err)
	assert.Equal(t, "2.0.0", cached.Latest)
}

func TestCheckInBackground_HTTPError_NoCacheWrite(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusInternalServerError)
	}))
	defer srv.Close()

	c, fs := setupCheckerEnv(t, srv, "", time.Now())
	c.CheckInBackground("1.0.0")
	c.waitBackground()

	_, err := readCache(fs, "/cache/update-check.json")
	assert.Error(t, err, "cache should not be written on HTTP error")
}

func TestCheckInBackground_InvalidJSON_NoCacheWrite(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		_, _ = w.Write([]byte(`{nope}`))
	}))
	defer srv.Close()

	c, fs := setupCheckerEnv(t, srv, "", time.Now())
	c.CheckInBackground("1.0.0")
	c.waitBackground()
	_, err := readCache(fs, "/cache/update-check.json")
	assert.Error(t, err)
}
