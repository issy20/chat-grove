package cli

import (
	"fmt"
	"strings"

	"github.com/issy20/chat-grove/internal/domain"
)

// markdownOpts は formatSessionMarkdown の挙動オプション。
type markdownOpts struct {
	IncludeLog bool // true で会話ログ (you/ai) を含める
}

// formatSessionMarkdown は Session を Markdown 文字列に整形する pure 関数。
// SPECIFICATION.md「エクスポート (Markdown)」セクションに準拠。
//
// 構造:
//
//	# <root.title>
//	> <root.summary>          ← summary が non-empty のみ
//
//	**メモ**: <root.memo>      ← memo が non-empty のみ
//
//	### 会話ログ              ← messages があり IncludeLog=true のみ
//	**you**: ...
//	**ai**: ...
//
//	## <child.title>
//	... (再帰)
//
// 階層レベルは深さ + 1 を heading レベルに対応 (root=#, 子=##, 孫=###)。
// 出力は決定的。
func formatSessionMarkdown(s *domain.Session, opts markdownOpts) string {
	var b strings.Builder
	writeNodeMarkdown(&b, s, s.Root(), 1, opts)
	return b.String()
}

// writeNodeMarkdown はノード 1 つを書き出し、子を再帰的に処理する。
func writeNodeMarkdown(b *strings.Builder, s *domain.Session, n *domain.Node, depth int, opts markdownOpts) {
	heading := strings.Repeat("#", depth)
	fmt.Fprintf(b, "%s %s\n", heading, n.Title())

	if sum := n.Summary(); sum != "" {
		fmt.Fprintf(b, "> %s\n", sum)
	}

	if memo := n.Memo(); memo != "" {
		b.WriteString("\n")
		fmt.Fprintf(b, "**メモ**: %s\n", memo)
	}

	msgs := n.Messages()
	if opts.IncludeLog && len(msgs) > 0 {
		b.WriteString("\n")
		for _, m := range msgs {
			label := "ai"
			if m.Role == domain.RoleUser {
				label = "you"
			}
			fmt.Fprintf(b, "**%s**: %s\n", label, m.Content)
		}
	}

	// 子ノードを再帰的に出力
	children, err := s.Children(n.ID())
	if err != nil {
		return // root が見つからない等の異常時は黙って中断 (pure 関数として error を返さない)
	}
	for _, c := range children {
		b.WriteString("\n")
		writeNodeMarkdown(b, s, c, depth+1, opts)
	}
}
