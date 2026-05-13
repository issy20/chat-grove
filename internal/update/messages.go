package update

import "fmt"

// BuildUpdateMessage は `veer update` コマンドの本文を生成する純粋関数。
//
// フォーマット:
//
//	現在: <current>
//	最新: <latest>
//	更新:
//	  brew upgrade veer
//	  npm install -g veer
//	  https://github.com/<owner>/<repo>/releases/tag/v<latest>
//
// SPECIFICATION.md の「コマンド設計」セクションに準拠。
func BuildUpdateMessage(current, latest, owner, repo string) string {
	return fmt.Sprintf(
		"現在: %s\n"+
			"最新: %s\n"+
			"更新:\n"+
			"  brew upgrade veer\n"+
			"  npm install -g veer\n"+
			"  https://github.com/%s/%s/releases/tag/v%s\n",
		current, latest, owner, repo, latest,
	)
}
