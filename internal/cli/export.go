package cli

import (
	"errors"

	"github.com/spf13/cobra"

	"github.com/issy20/chat-grove/internal/persistence"
)

// newExportCmd は `chatgrove export <id>` を構築する。
// LoadSession → formatSessionMarkdown → stdout。
func newExportCmd(c *config) *cobra.Command {
	var noLog bool
	cmd := &cobra.Command{
		Use:   "export <id>",
		Short: "セッションを Markdown で出力する",
		Args:  cobra.ExactArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			repo, err := requireRepo(c, cmd)
			if err != nil {
				return err
			}
			s, err := repo.LoadSession(args[0])
			if err != nil {
				var nfe *persistence.NotFoundError
				if errors.As(err, &nfe) {
					printErr(cmd.ErrOrStderr(), "セッションが見つかりません: %s", args[0])
				} else {
					printErr(cmd.ErrOrStderr(), "%v", err)
				}
				return err
			}
			out := formatSessionMarkdown(s, markdownOpts{IncludeLog: !noLog})
			printRaw(cmd.OutOrStdout(), "%s", out)
			return nil
		},
	}
	cmd.Flags().BoolVar(&noLog, "no-log", false, "会話ログを除外し要約とメモのみ出力する")
	return cmd
}
