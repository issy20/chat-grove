package cli

import (
	"runtime"

	"github.com/spf13/cobra"
)

// devVersion は WithVersion / WithBuildInfo 未注入時 (= 開発ビルド) のデフォルト表示。
const devVersion = "dev"

// unknownValue は BuildInfo の Commit / BuildDate 未注入時のデフォルト表示。
const unknownValue = "unknown"

// versionString は cli 全体の "現在のバージョン" を返す内部ヘルパ。
//
// 優先順:
//  1. c.buildInfo.Version が非空 → それを返す
//  2. c.version が非空 → それを返す (後方互換: WithVersion 単独使用)
//  3. どちらも空 → "dev"
func versionString(c *config) string {
	if c.buildInfo.Version != "" {
		return c.buildInfo.Version
	}
	if c.version != "" {
		return c.version
	}
	return devVersion
}

// fieldOrUnknown は s が空なら "unknown" を返す。
func fieldOrUnknown(s string) string {
	if s == "" {
		return unknownValue
	}
	return s
}

// newVersionCmd は `chatgrove version` サブコマンドを構築する。
//
// 通常出力: バージョン文字列 1 行のみ
// --verbose: + commit / buildDate / Go バージョン / GOOS / GOARCH を付加した複数行
func newVersionCmd(c *config) *cobra.Command {
	var verbose bool
	cmd := &cobra.Command{
		Use:   "version",
		Short: "chat-grove のバージョンを表示する",
		Args:  cobra.NoArgs,
		RunE: func(cmd *cobra.Command, _ []string) error {
			v := versionString(c)
			if !verbose {
				printRaw(cmd.OutOrStdout(), "%s\n", v)
				return nil
			}
			printRaw(cmd.OutOrStdout(), "version:    %s\n", v)
			printRaw(cmd.OutOrStdout(), "commit:     %s\n", fieldOrUnknown(c.buildInfo.Commit))
			printRaw(cmd.OutOrStdout(), "built:      %s\n", fieldOrUnknown(c.buildInfo.BuildDate))
			printRaw(cmd.OutOrStdout(), "go:         %s\n", runtime.Version())
			printRaw(cmd.OutOrStdout(), "os/arch:    %s/%s\n", runtime.GOOS, runtime.GOARCH)
			return nil
		},
	}
	cmd.Flags().BoolVarP(&verbose, "verbose", "v", false, "commit / built / Go バージョン / OS/Arch も表示")
	return cmd
}
