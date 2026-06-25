package update

import (
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"
)

func TestBuildUpdateMessage_ContainsAllElements(t *testing.T) {
	out := BuildUpdateMessage("1.0.0", "1.1.0", "issy20", "chat-grove")
	assert.Contains(t, out, "現在: 1.0.0")
	assert.Contains(t, out, "最新: 1.1.0")
	assert.Contains(t, out, "brew upgrade chat-grove")
	assert.Contains(t, out, "npm install -g chat-grove")
	assert.Contains(t, out, "https://github.com/issy20/chat-grove/releases/tag/v1.1.0")
}

func TestBuildUpdateMessage_TagURLContainsLatest(t *testing.T) {
	out := BuildUpdateMessage("0.9.0", "2.0.0", "owner", "repo")
	assert.Contains(t, out, "https://github.com/owner/repo/releases/tag/v2.0.0")
}

func TestBuildUpdateMessage_HasUpdateLabel(t *testing.T) {
	out := BuildUpdateMessage("1.0.0", "1.1.0", "issy20", "chat-grove")
	lines := strings.Split(strings.TrimSpace(out), "\n")
	// 「更新:」 セクションが含まれる
	hasUpdate := false
	for _, line := range lines {
		if strings.Contains(line, "更新:") {
			hasUpdate = true
			break
		}
	}
	assert.True(t, hasUpdate)
}
