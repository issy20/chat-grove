package cli

import (
	"bytes"
	"testing"

	configpkg "github.com/issy20/chat-grove/internal/config"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func runConfigUnset(t *testing.T, mgr *configpkg.Manager, args ...string) (stdout, stderr string, err error) {
	t.Helper()
	var so, se bytes.Buffer
	cmd := NewRootCmd(WithStdout(&so), WithStderr(&se), WithConfigManager(mgr))
	cmd.SetArgs(append([]string{"config", "unset"}, args...))
	err = cmd.Execute()
	return so.String(), se.String(), err
}

func TestConfigUnset_RemovesAPIKey(t *testing.T) {
	mgr, _, mk := newTestCfgMgr(t)
	require.NoError(t, mk.Set("claude", "sk-1234567890"))
	stdout, _, err := runConfigUnset(t, mgr, "apikey.claude")
	require.NoError(t, err)
	assert.Contains(t, stdout, "✓")
	_, getErr := mk.Get("claude")
	assert.Error(t, getErr) // ErrNotInKeychain
}

func TestConfigUnset_NeverSet_IsIdempotent(t *testing.T) {
	mgr, _, _ := newTestCfgMgr(t)
	stdout, _, err := runConfigUnset(t, mgr, "apikey.never")
	require.NoError(t, err)
	assert.Contains(t, stdout, "✓")
}

func TestConfigUnset_ProviderRejected(t *testing.T) {
	mgr, _, _ := newTestCfgMgr(t)
	_, stderr, err := runConfigUnset(t, mgr, "provider")
	require.Error(t, err)
	assert.Contains(t, stderr, "✗")
}

func TestConfigUnset_SummaryAutoRejected(t *testing.T) {
	mgr, _, _ := newTestCfgMgr(t)
	_, stderr, err := runConfigUnset(t, mgr, "summary.auto")
	require.Error(t, err)
	assert.Contains(t, stderr, "✗")
}

func TestConfigUnset_InvalidKeySyntax(t *testing.T) {
	mgr, _, _ := newTestCfgMgr(t)
	_, stderr, err := runConfigUnset(t, mgr, "foo.bar")
	require.Error(t, err)
	assert.Contains(t, stderr, "✗")
}

func TestConfigUnset_MissingArg(t *testing.T) {
	mgr, _, _ := newTestCfgMgr(t)
	_, _, err := runConfigUnset(t, mgr)
	require.Error(t, err)
}

func TestConfigUnset_NoCfgMgr(t *testing.T) {
	var so, se bytes.Buffer
	cmd := NewRootCmd(WithStdout(&so), WithStderr(&se))
	cmd.SetArgs([]string{"config", "unset", "apikey.claude"})
	err := cmd.Execute()
	require.Error(t, err)
}
