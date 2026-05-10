package provider

import (
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"
)

// --- AppendTitleInstruction ---

func TestAppendTitleInstruction_EmptyBase(t *testing.T) {
	got := AppendTitleInstruction("")
	assert.NotEmpty(t, got)
	assert.Contains(t, got, "[TITLE:")
}

func TestAppendTitleInstruction_PrependsExisting(t *testing.T) {
	got := AppendTitleInstruction("既存のシステムプロンプト")
	assert.True(t, strings.HasPrefix(got, "既存のシステムプロンプト"))
	assert.Contains(t, got, "\n\n", "既存と指示の間に空行")
	assert.Contains(t, got, "[TITLE:")
	assert.Contains(t, got, "32") // 32 文字制限の言及
}

// --- ExtractTitle ---

func TestExtractTitle_Table(t *testing.T) {
	cases := []struct {
		name        string
		input       string
		wantClean   string
		wantTitle   string
	}{
		{
			name:      "trailing tag with title",
			input:     "本文。\n[TITLE: 機械学習]",
			wantClean: "本文。",
			wantTitle: "機械学習",
		},
		{
			name:      "no tag",
			input:     "本文だけ。",
			wantClean: "本文だけ。",
			wantTitle: "",
		},
		{
			name:      "empty title",
			input:     "本文。\n[TITLE: ]",
			wantClean: "本文。",
			wantTitle: "",
		},
		{
			name:      "title too long",
			input:     "本文。\n[TITLE: " + strings.Repeat("あ", 33) + "]",
			wantClean: "本文。\n[TITLE: " + strings.Repeat("あ", 33) + "]",
			wantTitle: "",
		},
		{
			name:      "title exactly 32 chars",
			input:     "本文。\n[TITLE: " + strings.Repeat("a", 32) + "]",
			wantClean: "本文。",
			wantTitle: strings.Repeat("a", 32),
		},
		{
			name:      "title with newline inside",
			input:     "本文。\n[TITLE: 改行\n含み]",
			wantClean: "本文。\n[TITLE: 改行\n含み]",
			wantTitle: "",
		},
		{
			name:      "trailing whitespace trimmed",
			input:     "本文。\n[TITLE:   タイトル   ]",
			wantClean: "本文。",
			wantTitle: "タイトル",
		},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			gotClean, gotTitle := ExtractTitle(tc.input)
			assert.Equal(t, tc.wantClean, gotClean, "cleaned reply")
			assert.Equal(t, tc.wantTitle, gotTitle, "title")
		})
	}
}

func TestExtractTitle_TagInMiddleNotMatched(t *testing.T) {
	// [TITLE: ...] が末尾以外にある場合はマッチしない (本文中の偶発的出現を保護)
	in := "本文 [TITLE: なにか] 続き。"
	clean, title := ExtractTitle(in)
	assert.Equal(t, in, clean)
	assert.Empty(t, title)
}
