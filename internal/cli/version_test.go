package cli

import (
	"bytes"
	"runtime"
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestVersion_PrintsInjectedVersion(t *testing.T) {
	var stdout bytes.Buffer
	cmd := NewRootCmd(WithStdout(&stdout), WithVersion("1.2.3"))
	cmd.SetArgs([]string{"version"})
	require.NoError(t, cmd.Execute())
	assert.Equal(t, "1.2.3\n", stdout.String())
}

func TestVersion_DefaultDevWhenEmpty(t *testing.T) {
	var stdout bytes.Buffer
	cmd := NewRootCmd(WithStdout(&stdout))
	cmd.SetArgs([]string{"version"})
	require.NoError(t, cmd.Execute())
	assert.Equal(t, "dev\n", stdout.String())
}

func TestVersion_VerboseIncludesRuntimeInfo(t *testing.T) {
	var stdout bytes.Buffer
	cmd := NewRootCmd(WithStdout(&stdout), WithVersion("1.2.3"))
	cmd.SetArgs([]string{"version", "--verbose"})
	require.NoError(t, cmd.Execute())
	out := stdout.String()
	assert.Contains(t, out, "1.2.3")
	assert.Contains(t, out, runtime.Version())
	assert.Contains(t, out, runtime.GOOS)
	assert.Contains(t, out, runtime.GOARCH)
	// 複数行出力
	assert.GreaterOrEqual(t, strings.Count(out, "\n"), 3)
}

func TestRootVersionFlag_PrintsSameAsVersionCommand(t *testing.T) {
	var stdout bytes.Buffer
	cmd := NewRootCmd(WithStdout(&stdout), WithVersion("9.9.9"))
	cmd.SetArgs([]string{"--version"})
	require.NoError(t, cmd.Execute())
	assert.Contains(t, stdout.String(), "9.9.9")
}

func TestVersion_BuildInfo_PrioritizedOverWithVersion(t *testing.T) {
	var stdout bytes.Buffer
	cmd := NewRootCmd(
		WithStdout(&stdout),
		WithVersion("legacy"),
		WithBuildInfo(BuildInfo{Version: "1.2.3"}),
	)
	cmd.SetArgs([]string{"version"})
	require.NoError(t, cmd.Execute())
	assert.Equal(t, "1.2.3\n", stdout.String())
}

func TestVersion_VerboseShowsBuildInfo(t *testing.T) {
	var stdout bytes.Buffer
	cmd := NewRootCmd(
		WithStdout(&stdout),
		WithBuildInfo(BuildInfo{Version: "1.2.3", Commit: "abc1234", BuildDate: "2026-05-13"}),
	)
	cmd.SetArgs([]string{"version", "--verbose"})
	require.NoError(t, cmd.Execute())
	out := stdout.String()
	assert.Contains(t, out, "version:    1.2.3")
	assert.Contains(t, out, "commit:     abc1234")
	assert.Contains(t, out, "built:      2026-05-13")
	assert.Contains(t, out, "go:")
	assert.Contains(t, out, "os/arch:")
}

func TestVersion_VerboseWithoutBuildInfo_ShowsUnknown(t *testing.T) {
	var stdout bytes.Buffer
	cmd := NewRootCmd(WithStdout(&stdout))
	cmd.SetArgs([]string{"version", "--verbose"})
	require.NoError(t, cmd.Execute())
	out := stdout.String()
	assert.Contains(t, out, "version:    dev")
	assert.Contains(t, out, "commit:     unknown")
	assert.Contains(t, out, "built:      unknown")
}
