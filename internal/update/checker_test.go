package update

import (
	"net/http"
	"testing"
	"time"

	persistencefs "github.com/issy20/chat-grove/internal/persistence/fs"

	"github.com/stretchr/testify/assert"
)

// fakeDoer は HTTPDoer のテスト用スタブ。
type fakeDoer struct{}

func (fakeDoer) Do(*http.Request) (*http.Response, error) { return nil, nil }

func TestDefaultConfig_Values(t *testing.T) {
	c := defaultConfig()
	assert.Equal(t, time.Second, c.timeoutBG)
	assert.Equal(t, 5*time.Second, c.timeoutSync)
	assert.Equal(t, 24*time.Hour, c.ttl)
	assert.Contains(t, c.releaseURL, "github.com")
	assert.Contains(t, c.releaseURL, "issy20/chat-grove")
	assert.NotNil(t, c.clock)
	assert.NotNil(t, c.env)
}

func TestOptions_SetFields(t *testing.T) {
	c := defaultConfig()
	doer := fakeDoer{}
	fs := persistencefs.NewMem()
	clk := func() time.Time { return time.Date(2026, 1, 1, 0, 0, 0, 0, time.UTC) }
	env := func(string) string { return "1" }

	WithHTTPDoer(doer)(&c)
	WithFS(fs)(&c)
	WithCacheDir("/custom")(&c)
	WithClock(clk)(&c)
	WithEnv(env)(&c)
	WithReleaseURL("https://example/api")(&c)
	WithTimeoutBackground(2 * time.Second)(&c)
	WithTimeoutSync(10 * time.Second)(&c)
	WithTTL(48 * time.Hour)(&c)

	assert.Equal(t, doer, c.httpDoer)
	assert.Same(t, fs, c.fs)
	assert.Equal(t, "/custom", c.cacheDir)
	assert.Equal(t, "https://example/api", c.releaseURL)
	assert.Equal(t, 2*time.Second, c.timeoutBG)
	assert.Equal(t, 10*time.Second, c.timeoutSync)
	assert.Equal(t, 48*time.Hour, c.ttl)
	assert.Equal(t, time.Date(2026, 1, 1, 0, 0, 0, 0, time.UTC), c.clock())
	assert.Equal(t, "1", c.env("anything"))
}

func TestNewChecker_AppliesDefaultsThenOptions(t *testing.T) {
	checker := NewChecker(WithTimeoutSync(7 * time.Second))
	assert.NotNil(t, checker)
	assert.Equal(t, 7*time.Second, checker.cfg.timeoutSync)
	// 他のフィールドはデフォルト
	assert.Equal(t, time.Second, checker.cfg.timeoutBG)
	assert.Equal(t, 24*time.Hour, checker.cfg.ttl)
}
