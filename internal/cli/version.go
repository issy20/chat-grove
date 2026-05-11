package cli

import (
	"runtime"

	"github.com/spf13/cobra"
)

// devVersion は WithVersion 未注入時 (= 開発ビルド) のデフォルト表示。
const devVersion = "dev"

// versionString は c.version か "dev" を返す内部ヘルパ。
func versionString(c *config) string {
	if c.version == "" {
		return devVersion
	}
	return c.version
}

// newVersionCmd は `veer version` サブコマンドを構築する。
//
// 通常出力: バージョン文字列 1 行のみ
// --verbose: + Go バージョン / GOOS / GOARCH を付加した複数行
func newVersionCmd(c *config) *cobra.Command {
	var verbose bool
	cmd := &cobra.Command{
		Use:   "version",
		Short: "veer のバージョンを表示する",
		Args:  cobra.NoArgs,
		RunE: func(cmd *cobra.Command, _ []string) error {
			v := versionString(c)
			if !verbose {
				printRaw(cmd.OutOrStdout(), "%s\n", v)
				return nil
			}
			printRaw(cmd.OutOrStdout(), "version: %s\n", v)
			printRaw(cmd.OutOrStdout(), "go:      %s\n", runtime.Version())
			printRaw(cmd.OutOrStdout(), "os/arch: %s/%s\n", runtime.GOOS, runtime.GOARCH)
			return nil
		},
	}
	cmd.Flags().BoolVarP(&verbose, "verbose", "v", false, "Go バージョンと OS/Arch も表示")
	return cmd
}
