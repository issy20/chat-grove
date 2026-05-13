package cli

import (
	"fmt"
	"io"
	"os"

	"github.com/spf13/cobra"
)

// suppressedSubcommands は起動バナーを抑制するサブコマンド名の集合。
//
// バナーが二重に出るのを避けたり、スクリプト用途で煩わしくならないように、
// version / update / help / completion など「情報出力系」「自己参照系」コマンドは
// 出さない。
var suppressedSubcommands = map[string]bool{
	"version":    true,
	"update":     true,
	"help":       true,
	"completion": true,
}

// attachBanner は root コマンドに PersistentPreRunE を仕込み、各サブコマンド
// 実行直前に必要ならバナーを stderr に出力する。
//
// isTTY が nil なら [defaultIsTTY] を使う。テストでは独自実装を渡せる。
func attachBanner(root *cobra.Command, c *config, isTTY func(io.Writer) bool) {
	if isTTY == nil {
		isTTY = defaultIsTTY
	}
	root.PersistentPreRunE = func(cmd *cobra.Command, args []string) error {
		if msg := bannerLine(c, cmd, isTTY); msg != "" {
			fmt.Fprintln(cmd.ErrOrStderr(), msg)
		}
		return nil
	}
}

// bannerLine は表示すべきバナー文字列を返す pure 関数。
//
// 抑制条件のいずれかに該当すれば "" を返す:
//   - updateChecker 未注入
//   - サブコマンド名が suppressedSubcommands に含まれる (root も含む)
//   - --help / -h フラグ付き呼び出し
//   - stderr が非 TTY
//   - Checker.BannerMessage が "" を返す (env / dev / 同じ・古い / 破損 等)
func bannerLine(c *config, cmd *cobra.Command, isTTY func(io.Writer) bool) string {
	if c.updateChecker == nil {
		return ""
	}
	if isSuppressedCmd(cmd) {
		return ""
	}
	if helpFlagSet(cmd) {
		return ""
	}
	if !isTTY(cmd.ErrOrStderr()) {
		return ""
	}
	return c.updateChecker.BannerMessage(c.buildInfo.Version)
}

// isSuppressedCmd は cmd の Name() が抑制対象かを判定する。
// 引数なしの root 実行 (= help と等価) も抑制する。
func isSuppressedCmd(cmd *cobra.Command) bool {
	if !cmd.HasParent() {
		return true
	}
	return suppressedSubcommands[cmd.Name()]
}

// helpFlagSet は --help / -h フラグが立っているかを判定する。
func helpFlagSet(cmd *cobra.Command) bool {
	if f := cmd.Flag("help"); f != nil && f.Changed {
		return true
	}
	return false
}

// defaultIsTTY は writer がターミナルかを判定するデフォルト実装。
//
// 簡易判定: writer が *os.File でかつ Stat().Mode に ModeCharDevice が立っていれば
// TTY とみなす。bytes.Buffer 等は false。
func defaultIsTTY(w io.Writer) bool {
	f, ok := w.(*os.File)
	if !ok {
		return false
	}
	info, err := f.Stat()
	if err != nil {
		return false
	}
	return (info.Mode() & os.ModeCharDevice) != 0
}
