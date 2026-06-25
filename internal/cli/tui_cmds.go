package cli

import (
	"fmt"

	"github.com/spf13/cobra"
)

// errTUINotAvailable は TUIRunner 未注入時の sentinel。
var errTUINotAvailable = fmt.Errorf("TUI is not available in this build")

// requireTUI は c.tuiRunner が non-nil であることを保証する。
func requireTUI(c *config, cmd *cobra.Command) (TUIRunner, error) {
	if c.tuiRunner == nil {
		printErr(cmd.ErrOrStderr(), "TUI is not available in this build")
		return nil, errTUINotAvailable
	}
	return c.tuiRunner, nil
}

// newNewCmd は `chatgrove new` を構築する。新規セッションを TUI で開始。
func newNewCmd(c *config) *cobra.Command {
	return &cobra.Command{
		Use:   "new",
		Short: "新規セッションを TUI で開始する",
		Args:  cobra.NoArgs,
		RunE: func(cmd *cobra.Command, _ []string) error {
			tr, err := requireTUI(c, cmd)
			if err != nil {
				return err
			}
			if err := tr.Run(cmd.Context(), RunOpts{IsNew: true}); err != nil {
				printErr(cmd.ErrOrStderr(), "%v", err)
				return err
			}
			return nil
		},
	}
}

// newOpenCmd は `chatgrove open [<id>]` を構築する。
//   - 引数なし: ListSessions の先頭 (最新) を再開
//   - 引数 1 つ: 指定 ID を再開
func newOpenCmd(c *config) *cobra.Command {
	return &cobra.Command{
		Use:   "open [<id>]",
		Short: "既存のセッションを TUI で再開する (引数なしは最新)",
		Args:  cobra.MaximumNArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			tr, err := requireTUI(c, cmd)
			if err != nil {
				return err
			}
			var sessionID string
			if len(args) == 1 {
				sessionID = args[0]
			} else {
				repo, err := requireRepo(c, cmd)
				if err != nil {
					return err
				}
				list, err := repo.ListSessions()
				if err != nil {
					printErr(cmd.ErrOrStderr(), "%v", err)
					return err
				}
				if len(list) == 0 {
					err := fmt.Errorf("セッションがありません")
					printErr(cmd.ErrOrStderr(), "%v", err)
					return err
				}
				sessionID = list[0].ID // ListSessions は updatedAt 降順
			}
			if err := tr.Run(cmd.Context(), RunOpts{IsNew: false, SessionID: sessionID}); err != nil {
				printErr(cmd.ErrOrStderr(), "%v", err)
				return err
			}
			return nil
		},
	}
}
