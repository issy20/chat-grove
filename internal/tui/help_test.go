package tui

import (
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"
)

func TestRenderHelp_ContainsAllCommands(t *testing.T) {
	out := renderHelp(120, 40, defaultKeymap())
	for _, cmd := range []string{
		"/dive", "/branch", "/up", "/root", "/goto",
		"/summarize", "/memo", "/rename", "/delete",
	} {
		assert.Contains(t, out, cmd, "missing command %s", cmd)
	}
}

func TestRenderHelp_ContainsKeyNames(t *testing.T) {
	out := renderHelp(120, 40, defaultKeymap())
	for _, key := range []string{"Tab", "?", "Ctrl+C", "Enter"} {
		assert.Contains(t, out, key)
	}
}

func TestRenderHelp_RendersWithoutError(t *testing.T) {
	out := renderHelp(80, 24, defaultKeymap())
	lines := strings.Split(out, "\n")
	// 出力は非空
	assert.Greater(t, len(lines), 1)
	assert.NotEmpty(t, out)
}

func TestView_HelpMode_RendersHelpOverlay(t *testing.T) {
	m := makeTestModel(t)
	m.width = 120
	m.height = 40
	m.mode = modeHelp
	out := m.View()
	assert.Contains(t, out, "chat-grove — ヘルプ")
	assert.Contains(t, out, "/dive")
}
