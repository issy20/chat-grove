package cli

import (
	"errors"
	"fmt"
	"text/tabwriter"

	"github.com/spf13/cobra"

	"github.com/issy20/chat-grove/internal/persistence"
)

// errNoRepository は repo 未注入時の sentinel。
var errNoRepository = fmt.Errorf("repository is not configured")

// requireRepo は c.repo が non-nil であることを保証する。
func requireRepo(c *config, cmd *cobra.Command) (persistence.Repository, error) {
	if c.repo == nil {
		printErr(cmd.ErrOrStderr(), "repository is not configured (build issue)")
		return nil, errNoRepository
	}
	return c.repo, nil
}

// newSessionsCmd は `chatgrove sessions` 親コマンド (引数なしで一覧表示)。
func newSessionsCmd(c *config) *cobra.Command {
	cmd := &cobra.Command{
		Use:   "sessions",
		Short: "セッション一覧と削除",
		Args:  cobra.NoArgs,
		RunE: func(cmd *cobra.Command, _ []string) error {
			repo, err := requireRepo(c, cmd)
			if err != nil {
				return err
			}
			return runSessionsList(cmd, repo)
		},
	}
	cmd.AddCommand(newSessionsRmCmd(c))
	return cmd
}

// runSessionsList は ListSessions の結果を tabwriter で 3 カラム表示する。
func runSessionsList(cmd *cobra.Command, repo persistence.Repository) error {
	list, err := repo.ListSessions()
	if err != nil {
		printErr(cmd.ErrOrStderr(), "%v", err)
		return err
	}
	if len(list) == 0 {
		printRaw(cmd.OutOrStdout(), "セッションがありません\n")
		return nil
	}
	tw := tabwriter.NewWriter(cmd.OutOrStdout(), 0, 0, 2, ' ', 0)
	fmt.Fprintln(tw, "ID\tTitle\tUpdated")
	for _, s := range list {
		fmt.Fprintf(tw, "%s\t%s\t%s\n", s.ID, s.Title, s.UpdatedAt.Format("2006-01-02 15:04"))
	}
	return tw.Flush()
}

// newSessionsRmCmd は `chatgrove sessions rm <id>` または `chatgrove sessions rm --all` を構築する。
func newSessionsRmCmd(c *config) *cobra.Command {
	var all bool
	cmd := &cobra.Command{
		Use:   "rm <id>",
		Short: "セッションを削除する",
		Args:  cobra.MaximumNArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			repo, err := requireRepo(c, cmd)
			if err != nil {
				return err
			}
			if all {
				return runSessionsRmAll(cmd, repo)
			}
			if len(args) != 1 {
				err := fmt.Errorf("session id required (or pass --all)")
				printErr(cmd.ErrOrStderr(), "%v", err)
				return err
			}
			return runSessionsRmOne(cmd, repo, args[0])
		},
	}
	cmd.Flags().BoolVar(&all, "all", false, "全セッションを削除する")
	return cmd
}

// runSessionsRmOne は単一セッションを削除する。
func runSessionsRmOne(cmd *cobra.Command, repo persistence.Repository, id string) error {
	if err := repo.DeleteSession(id); err != nil {
		var nfe *persistence.NotFoundError
		if errors.As(err, &nfe) {
			printErr(cmd.ErrOrStderr(), "セッションが見つかりません: %s", id)
		} else {
			printErr(cmd.ErrOrStderr(), "%v", err)
		}
		return err
	}
	printOK(cmd.OutOrStdout(), "セッション %s を削除しました", id)
	return nil
}

// runSessionsRmAll は全セッションを削除する。失敗があっても継続し集約報告する。
func runSessionsRmAll(cmd *cobra.Command, repo persistence.Repository) error {
	list, err := repo.ListSessions()
	if err != nil {
		printErr(cmd.ErrOrStderr(), "%v", err)
		return err
	}
	if len(list) == 0 {
		printOK(cmd.OutOrStdout(), "削除対象のセッションはありません")
		return nil
	}
	var failed []string
	for _, s := range list {
		if err := repo.DeleteSession(s.ID); err != nil {
			failed = append(failed, s.ID)
			printErr(cmd.ErrOrStderr(), "削除失敗: %s: %v", s.ID, err)
		}
	}
	success := len(list) - len(failed)
	if len(failed) > 0 {
		printErr(cmd.ErrOrStderr(), "%d 件成功、%d 件失敗", success, len(failed))
		return fmt.Errorf("%d 件の削除に失敗しました", len(failed))
	}
	printOK(cmd.OutOrStdout(), "%d 件削除しました", success)
	return nil
}
