package cli

import (
	"bytes"
	"strings"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestNewRootCmd_ReturnsCommandWithUseChatgrove(t *testing.T) {
	cmd := NewRootCmd()
	require.NotNil(t, cmd)
	assert.Equal(t, "chatgrove", cmd.Use)
	assert.NotEmpty(t, cmd.Short, "Short description should be set")
}

func TestNewRootCmd_SilencesErrorsAndUsage(t *testing.T) {
	cmd := NewRootCmd()
	assert.True(t, cmd.SilenceErrors, "SilenceErrors must be true (we render our own errors)")
	assert.True(t, cmd.SilenceUsage, "SilenceUsage must be true (don't dump usage on every error)")
}

func TestWithStdoutWithStderr_AppliedToCommand(t *testing.T) {
	var stdout, stderr bytes.Buffer
	cmd := NewRootCmd(WithStdout(&stdout), WithStderr(&stderr))
	assert.Same(t, &stdout, cmd.OutOrStdout())
	assert.Same(t, &stderr, cmd.ErrOrStderr())
}

func TestExecute_HelpReturnsNilAndPrintsUse(t *testing.T) {
	var stdout, stderr bytes.Buffer
	cmd := NewRootCmd(WithStdout(&stdout), WithStderr(&stderr))
	cmd.SetArgs([]string{"--help"})
	require.NoError(t, cmd.Execute())
	out := stdout.String()
	assert.Contains(t, out, "chatgrove", "help output should mention command name")
}

func TestExecute_UnknownCommandReturnsError(t *testing.T) {
	var stdout, stderr bytes.Buffer
	cmd := NewRootCmd(WithStdout(&stdout), WithStderr(&stderr))
	cmd.SetArgs([]string{"definitely-not-a-real-command"})
	err := cmd.Execute()
	require.Error(t, err)
	assert.True(t, strings.Contains(err.Error(), "unknown command") ||
		strings.Contains(err.Error(), "definitely-not-a-real-command"))
}

func TestNewRootCmd_NoArgs_ShowsHelp(t *testing.T) {
	// 引数なしの chatgrove 実行はヘルプ表示 (TUI 自動起動はしない)
	var stdout bytes.Buffer
	cmd := NewRootCmd(WithStdout(&stdout))
	cmd.SetArgs([]string{})
	require.NoError(t, cmd.Execute())
	assert.NotEmpty(t, stdout.String())
}

func TestAllOptions_ModifyInternalConfig(t *testing.T) {
	var c config
	WithConfigManager(nil)(&c) // Manager 注入は nil 受容 (型シグネチャ確認)
	WithRepository(nil)(&c)
	WithTUIRunner(nil)(&c)
	WithStdout(&bytes.Buffer{})(&c)
	WithStderr(&bytes.Buffer{})(&c)
	clk := func() time.Time { return time.Time{} }
	WithClock(clk)(&c)
	WithVersion("1.2.3")(&c)

	assert.Equal(t, "1.2.3", c.version)
	assert.NotNil(t, c.stdout)
	assert.NotNil(t, c.stderr)
	assert.NotNil(t, c.clock)
}

func TestDefaultConfig_HasNonNilStdoutStderrClock(t *testing.T) {
	c := defaultConfig()
	assert.NotNil(t, c.stdout)
	assert.NotNil(t, c.stderr)
	assert.NotNil(t, c.clock)
	// clock が呼べる
	assert.False(t, c.clock().IsZero())
}
