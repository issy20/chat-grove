package cli

import (
	"bytes"
	"io"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	persistencefs "github.com/issy20/chat-grove/internal/persistence/fs"
	"github.com/issy20/chat-grove/internal/update"

	"github.com/spf13/cobra"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// makeCheckerWithUpgrade はキャッシュ済み (新版あり) の Checker を返す。
// HTTP は呼ばれない (TTL 内)。
func makeCheckerWithUpgrade(t *testing.T) *update.Checker {
	t.Helper()
	srv := httptest.NewServer(http.HandlerFunc(func(http.ResponseWriter, *http.Request) {
		t.Error("HTTP should not be called when cache is fresh")
	}))
	t.Cleanup(srv.Close)
	fs := persistencefs.NewMem()
	require.NoError(t, fs.MkdirAll("/cache", 0o700))
	ch := update.NewChecker(
		update.WithHTTPDoer(srv.Client()),
		update.WithFS(fs),
		update.WithCacheDir("/cache"),
		update.WithClock(func() time.Time { return time.Date(2026, 5, 13, 10, 0, 0, 0, time.UTC) }),
		update.WithEnv(func(string) string { return "" }),
		update.WithReleaseURL(srv.URL),
	)
	// 新しいバージョンが利用可能というキャッシュを事前書き込み
	require.NoError(t, fs.WriteFile(
		"/cache/update-check.json",
		[]byte(`{"latest":"2.0.0","checked_at":"2026-05-13T09:30:00Z"}`),
		0o600,
	))
	return ch
}

// fakeCmd は cobra.Command の最小ラッパ (Name と HasParent をテストで使う)。
func makeCmd(name string, hasParent bool) *cobra.Command {
	root := &cobra.Command{Use: "chatgrove"}
	if !hasParent {
		return root
	}
	sub := &cobra.Command{Use: name}
	root.AddCommand(sub)
	return sub
}

func TestBannerLine_NoChecker_ReturnsEmpty(t *testing.T) {
	c := &config{}
	out := bannerLine(c, makeCmd("config", true), alwaysTTY)
	assert.Equal(t, "", out)
}

func TestBannerLine_SuppressedSubcommand_ReturnsEmpty(t *testing.T) {
	ch := makeCheckerWithUpgrade(t)
	c := &config{buildInfo: BuildInfo{Version: "1.0.0"}, updateChecker: ch}
	for _, sub := range []string{"version", "update", "help", "completion"} {
		out := bannerLine(c, makeCmd(sub, true), alwaysTTY)
		assert.Equalf(t, "", out, "sub=%s should be suppressed", sub)
	}
}

func TestBannerLine_RootIsSuppressed(t *testing.T) {
	ch := makeCheckerWithUpgrade(t)
	c := &config{buildInfo: BuildInfo{Version: "1.0.0"}, updateChecker: ch}
	out := bannerLine(c, makeCmd("chatgrove", false), alwaysTTY)
	assert.Equal(t, "", out)
}

func TestBannerLine_NormalSubcommand_ReturnsMessage(t *testing.T) {
	ch := makeCheckerWithUpgrade(t)
	c := &config{buildInfo: BuildInfo{Version: "1.0.0"}, updateChecker: ch}
	out := bannerLine(c, makeCmd("config", true), alwaysTTY)
	assert.Contains(t, out, "2.0.0")
	assert.Contains(t, out, "⚠")
}

func TestBannerLine_NonTTY_ReturnsEmpty(t *testing.T) {
	ch := makeCheckerWithUpgrade(t)
	c := &config{buildInfo: BuildInfo{Version: "1.0.0"}, updateChecker: ch}
	out := bannerLine(c, makeCmd("config", true), neverTTY)
	assert.Equal(t, "", out)
}

func TestBannerLine_NoBannerMessage_ReturnsEmpty(t *testing.T) {
	// キャッシュが「同じ version」→ BannerMessage は ""
	srv := httptest.NewServer(http.HandlerFunc(func(http.ResponseWriter, *http.Request) {}))
	defer srv.Close()
	fs := persistencefs.NewMem()
	require.NoError(t, fs.MkdirAll("/cache", 0o700))
	require.NoError(t, fs.WriteFile(
		"/cache/update-check.json",
		[]byte(`{"latest":"1.0.0","checked_at":"2026-05-13T09:30:00Z"}`),
		0o600,
	))
	ch := update.NewChecker(
		update.WithHTTPDoer(srv.Client()),
		update.WithFS(fs),
		update.WithCacheDir("/cache"),
		update.WithEnv(func(string) string { return "" }),
		update.WithReleaseURL(srv.URL),
	)
	c := &config{buildInfo: BuildInfo{Version: "1.0.0"}, updateChecker: ch}
	out := bannerLine(c, makeCmd("config", true), alwaysTTY)
	assert.Equal(t, "", out)
}

func TestBannerLine_HelpFlagSuppresses(t *testing.T) {
	ch := makeCheckerWithUpgrade(t)
	c := &config{buildInfo: BuildInfo{Version: "1.0.0"}, updateChecker: ch}
	cmd := makeCmd("config", true)
	cmd.Flags().Bool("help", false, "show help")
	require.NoError(t, cmd.Flags().Set("help", "true"))
	out := bannerLine(c, cmd, alwaysTTY)
	assert.Equal(t, "", out)
}

func TestAttachBanner_WritesToStderr(t *testing.T) {
	ch := makeCheckerWithUpgrade(t)
	var stderr bytes.Buffer
	cmd := NewRootCmd(
		WithStdout(io.Discard),
		WithStderr(&stderr),
		WithBuildInfo(BuildInfo{Version: "1.0.0"}),
		WithUpdateChecker(ch),
	)
	// テスト用に attachBanner を「常に TTY」で再仕込み
	attachBanner(cmd, &config{
		buildInfo:     BuildInfo{Version: "1.0.0"},
		updateChecker: ch,
		stderr:        &stderr,
	}, alwaysTTY)
	// version は抑制対象なので別のサブコマンドを使う
	cmd.SetArgs([]string{"sessions"})
	_ = cmd.Execute() // sessions は repo 未注入だがバナー判定までは届く
	assert.Contains(t, stderr.String(), "2.0.0")
}

// alwaysTTY / neverTTY は isTTY のテスト用スタブ。
func alwaysTTY(io.Writer) bool { return true }
func neverTTY(io.Writer) bool  { return false }
