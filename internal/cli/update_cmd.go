package cli

import (
	"fmt"

	"github.com/spf13/cobra"

	"github.com/issy20/chat-grove/internal/update"
)

// repoOwner / repoName は `chatgrove update` の出力で使う GitHub リポジトリ情報。
// 将来差し替え可能にする場合は WithRepo Option を追加するが、現状は固定。
const (
	repoOwner = "issy20"
	repoName  = "chat-grove"
)

// newUpdateCmd は `chatgrove update` サブコマンドを構築する。
//
//   - updateChecker 未注入 → エラー (本番では起こらない防衛)
//   - buildInfo.Version が dev → 開発ビルド向けメッセージ
//   - CheckSync で latest 取得 → BuildUpdateMessage で案内出力
//   - エラー時は stderr に簡潔な日本語メッセージ + 終了コード 1
func newUpdateCmd(c *config) *cobra.Command {
	return &cobra.Command{
		Use:   "update",
		Short: "新しいバージョンの有無を確認する",
		Args:  cobra.NoArgs,
		RunE: func(cmd *cobra.Command, _ []string) error {
			if c.updateChecker == nil {
				err := fmt.Errorf("update checker is not configured")
				printErr(cmd.ErrOrStderr(), "%v", err)
				return err
			}
			current := c.buildInfo.Version
			if update.IsDev(current) {
				printRaw(cmd.OutOrStdout(),
					"開発ビルドを使用中です (version=%s)。リリース版は GitHub Releases (https://github.com/%s/%s/releases) から入手してください。\n",
					currentForDisplay(current), repoOwner, repoName)
				return nil
			}

			result, err := c.updateChecker.CheckSync(cmd.Context())
			if err != nil {
				printErr(cmd.ErrOrStderr(), "アップデート情報を取得できませんでした: %v", err)
				return err
			}

			if update.CompareSemver(current, result.Latest) >= 0 {
				printOK(cmd.OutOrStdout(), "chat-grove は最新です (%s)", current)
				return nil
			}

			printRaw(cmd.OutOrStdout(), "%s", update.BuildUpdateMessage(current, result.Latest, repoOwner, repoName))
			return nil
		},
	}
}

// currentForDisplay は dev ビルドの表示用ヘルパ。空文字は "dev" に正規化。
func currentForDisplay(v string) string {
	if v == "" {
		return "dev"
	}
	return v
}
