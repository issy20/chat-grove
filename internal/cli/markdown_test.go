package cli

import (
	"strings"
	"testing"

	"github.com/issy20/chat-grove/internal/domain"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// buildSession は test 用 session を構築する。タイトルだけのルート。
func buildSession(t *testing.T, title string) *domain.Session {
	t.Helper()
	s, err := domain.NewSession(title)
	require.NoError(t, err)
	return s
}

func TestFormatSessionMarkdown_RootOnly(t *testing.T) {
	s := buildSession(t, "機械学習")
	got := formatSessionMarkdown(s, markdownOpts{IncludeLog: true})
	assert.True(t, strings.HasPrefix(got, "# 機械学習\n"))
}

func TestFormatSessionMarkdown_RootWithSummary(t *testing.T) {
	s := buildSession(t, "ML")
	s.Root().SetSummary("ML 全般")
	got := formatSessionMarkdown(s, markdownOpts{IncludeLog: true})
	assert.Contains(t, got, "# ML")
	assert.Contains(t, got, "> ML 全般")
}

func TestFormatSessionMarkdown_RootWithMemo(t *testing.T) {
	s := buildSession(t, "ML")
	s.Root().SetMemo("重要な観点")
	got := formatSessionMarkdown(s, markdownOpts{IncludeLog: true})
	assert.Contains(t, got, "**メモ**: 重要な観点")
}

func TestFormatSessionMarkdown_NoMemo_LineOmitted(t *testing.T) {
	s := buildSession(t, "ML")
	got := formatSessionMarkdown(s, markdownOpts{IncludeLog: true})
	assert.NotContains(t, got, "**メモ**")
}

func TestFormatSessionMarkdown_MessagesIncluded(t *testing.T) {
	s := buildSession(t, "ML")
	require.NoError(t, s.Root().AppendMessage(domain.RoleUser, "教師あり学習とは？"))
	require.NoError(t, s.Root().AppendMessage(domain.RoleAssistant, "データにラベルを..."))
	got := formatSessionMarkdown(s, markdownOpts{IncludeLog: true})
	assert.Contains(t, got, "**you**: 教師あり学習とは？")
	assert.Contains(t, got, "**ai**: データにラベルを...")
}

func TestFormatSessionMarkdown_NoLogFlag(t *testing.T) {
	s := buildSession(t, "ML")
	require.NoError(t, s.Root().AppendMessage(domain.RoleUser, "u"))
	require.NoError(t, s.Root().AppendMessage(domain.RoleAssistant, "a"))
	got := formatSessionMarkdown(s, markdownOpts{IncludeLog: false})
	assert.NotContains(t, got, "**you**")
	assert.NotContains(t, got, "**ai**")
}

func TestFormatSessionMarkdown_HierarchyLevels(t *testing.T) {
	s := buildSession(t, "親")
	_, err := s.Dive("子A")
	require.NoError(t, err)
	_, err = s.Dive("孫A1")
	require.NoError(t, err)
	got := formatSessionMarkdown(s, markdownOpts{IncludeLog: true})
	assert.Contains(t, got, "# 親")
	assert.Contains(t, got, "## 子A")
	assert.Contains(t, got, "### 孫A1")
}

func TestFormatSessionMarkdown_EmptyMessages_NoLogSection(t *testing.T) {
	s := buildSession(t, "ML")
	got := formatSessionMarkdown(s, markdownOpts{IncludeLog: true})
	assert.NotContains(t, got, "**you**")
	assert.NotContains(t, got, "**ai**")
}

func TestFormatSessionMarkdown_Deterministic(t *testing.T) {
	s := buildSession(t, "Test")
	s.Root().SetSummary("S")
	s.Root().SetMemo("M")
	require.NoError(t, s.Root().AppendMessage(domain.RoleUser, "u1"))
	a := formatSessionMarkdown(s, markdownOpts{IncludeLog: true})
	b := formatSessionMarkdown(s, markdownOpts{IncludeLog: true})
	assert.Equal(t, a, b)
}
