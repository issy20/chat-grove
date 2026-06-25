package cli

import (
	"bytes"
	"net/http"
	"net/http/httptest"
	"testing"

	persistencefs "github.com/issy20/chat-grove/internal/persistence/fs"
	"github.com/issy20/chat-grove/internal/update"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func makeCheckerForCLI(t *testing.T, srv *httptest.Server) *update.Checker {
	t.Helper()
	fs := persistencefs.NewMem()
	require.NoError(t, fs.MkdirAll("/cache", 0o700))
	return update.NewChecker(
		update.WithHTTPDoer(srv.Client()),
		update.WithFS(fs),
		update.WithCacheDir("/cache"),
		update.WithEnv(func(string) string { return "" }),
		update.WithReleaseURL(srv.URL),
	)
}

func TestUpdateCmd_DevBuild_ShowsDevMessage(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(http.ResponseWriter, *http.Request) {
		t.Error("HTTP should not be called for dev builds")
	}))
	defer srv.Close()

	var stdout bytes.Buffer
	cmd := NewRootCmd(
		WithStdout(&stdout),
		WithBuildInfo(BuildInfo{Version: "dev"}),
		WithUpdateChecker(makeCheckerForCLI(t, srv)),
	)
	cmd.SetArgs([]string{"update"})
	require.NoError(t, cmd.Execute())
	assert.Contains(t, stdout.String(), "開発ビルド")
}

func TestUpdateCmd_UpToDate_ShowsOK(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		_, _ = w.Write([]byte(`{"tag_name":"v1.0.0"}`))
	}))
	defer srv.Close()

	var stdout bytes.Buffer
	cmd := NewRootCmd(
		WithStdout(&stdout),
		WithBuildInfo(BuildInfo{Version: "1.0.0"}),
		WithUpdateChecker(makeCheckerForCLI(t, srv)),
	)
	cmd.SetArgs([]string{"update"})
	require.NoError(t, cmd.Execute())
	out := stdout.String()
	assert.Contains(t, out, "✓")
	assert.Contains(t, out, "最新")
	assert.Contains(t, out, "1.0.0")
}

func TestUpdateCmd_NewerAvailable_ShowsUpdateMessage(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		_, _ = w.Write([]byte(`{"tag_name":"v2.0.0"}`))
	}))
	defer srv.Close()

	var stdout bytes.Buffer
	cmd := NewRootCmd(
		WithStdout(&stdout),
		WithBuildInfo(BuildInfo{Version: "1.0.0"}),
		WithUpdateChecker(makeCheckerForCLI(t, srv)),
	)
	cmd.SetArgs([]string{"update"})
	require.NoError(t, cmd.Execute())
	out := stdout.String()
	assert.Contains(t, out, "現在: 1.0.0")
	assert.Contains(t, out, "最新: 2.0.0")
	assert.Contains(t, out, "brew upgrade chat-grove")
	assert.Contains(t, out, "npm install -g chat-grove")
	assert.Contains(t, out, "releases/tag/v2.0.0")
}

func TestUpdateCmd_HTTPError_ReturnsFailure(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusInternalServerError)
	}))
	defer srv.Close()

	var stderr bytes.Buffer
	cmd := NewRootCmd(
		WithStderr(&stderr),
		WithBuildInfo(BuildInfo{Version: "1.0.0"}),
		WithUpdateChecker(makeCheckerForCLI(t, srv)),
	)
	cmd.SetArgs([]string{"update"})
	err := cmd.Execute()
	assert.Error(t, err)
	assert.Contains(t, stderr.String(), "アップデート情報を取得できませんでした")
}

func TestUpdateCmd_CheckerNotConfigured_Error(t *testing.T) {
	var stderr bytes.Buffer
	cmd := NewRootCmd(
		WithStderr(&stderr),
		WithBuildInfo(BuildInfo{Version: "1.0.0"}),
		// updateChecker 未注入
	)
	cmd.SetArgs([]string{"update"})
	err := cmd.Execute()
	assert.Error(t, err)
}
