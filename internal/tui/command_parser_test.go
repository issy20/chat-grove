package tui

import (
	"testing"

	"github.com/stretchr/testify/assert"
)

func TestParseInput_TableDriven(t *testing.T) {
	cases := []struct {
		name string
		in   string
		want parsedCmd
	}{
		// チャット
		{"plain text", "こんにちは", parsedCmd{Kind: cmdNone, Arg: "こんにちは"}},
		{"plain text with surrounding spaces", "  hello  ", parsedCmd{Kind: cmdNone, Arg: "hello"}},
		{"empty input", "  ", parsedCmd{Kind: cmdNone, Arg: ""}},
		{"empty string", "", parsedCmd{Kind: cmdNone, Arg: ""}},

		// /dive
		{"dive", "/dive 線形回帰", parsedCmd{Kind: cmdDive, Arg: "線形回帰"}},
		{"dive multi-space arg", "/dive   foo  bar  ", parsedCmd{Kind: cmdDive, Arg: "foo  bar"}},
		{"dive no arg", "/dive", parsedCmd{Kind: cmdDive, Arg: ""}},
		{"dive only spaces after", "/dive   ", parsedCmd{Kind: cmdDive, Arg: ""}},

		// /branch
		{"branch", "/branch foo", parsedCmd{Kind: cmdBranch, Arg: "foo"}},
		{"branch no arg", "/branch", parsedCmd{Kind: cmdBranch, Arg: ""}},

		// /up /root /summarize /memo
		{"up", "/up", parsedCmd{Kind: cmdUp, Arg: ""}},
		{"root", "/root", parsedCmd{Kind: cmdRoot, Arg: ""}},
		{"summarize", "/summarize", parsedCmd{Kind: cmdSummarize, Arg: ""}},
		{"memo", "/memo", parsedCmd{Kind: cmdMemo, Arg: ""}},

		// /goto
		{"goto title", "/goto 機械学習", parsedCmd{Kind: cmdGoto, Arg: "機械学習"}},
		{"goto id", "/goto 5", parsedCmd{Kind: cmdGoto, Arg: "5"}},
		{"goto no arg", "/goto", parsedCmd{Kind: cmdGoto, Arg: ""}},

		// /rename
		{"rename", "/rename 新タイトル", parsedCmd{Kind: cmdRename, Arg: "新タイトル"}},
		{"rename no arg", "/rename", parsedCmd{Kind: cmdRename, Arg: ""}},

		// /delete
		{"delete", "/delete", parsedCmd{Kind: cmdDelete, Arg: ""}},
		{"delete recursive", "/delete --recursive", parsedCmd{Kind: cmdDeleteRecursive, Arg: ""}},
		{"delete recursive extra spaces", "/delete   --recursive  ", parsedCmd{Kind: cmdDeleteRecursive, Arg: ""}},
		{"delete with extra arg", "/delete foo", parsedCmd{Kind: cmdDelete, Arg: ""}},

		// /reparent (tree ペインの r キーで使う)
		{"reparent", "/reparent 親", parsedCmd{Kind: cmdReparent, Arg: "親"}},

		// 未知 / 不正
		{"unknown", "/foo", parsedCmd{Kind: cmdUnknown, Arg: "foo"}},
		{"slash only", "/", parsedCmd{Kind: cmdUnknown, Arg: ""}},
		{"slash with space", "/ foo", parsedCmd{Kind: cmdUnknown, Arg: "foo"}},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			got := parseInput(tc.in)
			assert.Equal(t, tc.want, got)
		})
	}
}
