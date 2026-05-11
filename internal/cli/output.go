package cli

import (
	"fmt"
	"io"
)

// printOK は成功メッセージを `✓ <msg>\n` 形式で出力する。
// テストは bytes.Buffer を w に渡して内容を検証する。
func printOK(w io.Writer, format string, args ...any) {
	fmt.Fprintf(w, "✓ "+format+"\n", args...)
}

// printErr はエラーメッセージを `✗ <msg>\n` 形式で出力する。
// 通常は cmd.ErrOrStderr() を w に渡す。
func printErr(w io.Writer, format string, args ...any) {
	fmt.Fprintf(w, "✗ "+format+"\n", args...)
}

// printWarn は警告メッセージを `⚠ <msg>\n` 形式で出力する。
// 例: API キーをキーチェーンに保存できず config.json にフォールバックした場合。
func printWarn(w io.Writer, format string, args ...any) {
	fmt.Fprintf(w, "⚠ "+format+"\n", args...)
}

// printRaw はシンボルも改行も付けずに整形出力する。
// 改行が必要な呼び出し側はフォーマット文字列に \n を含める。
func printRaw(w io.Writer, format string, args ...any) {
	fmt.Fprintf(w, format, args...)
}
