package cli

import (
	"errors"
	"fmt"
	"sort"
	"text/tabwriter"

	"github.com/spf13/cobra"

	configpkg "github.com/issy20/chat-grove/internal/config"
	providerpkg "github.com/issy20/chat-grove/internal/provider"
)

// errNoConfigManager は cfgMgr が未注入時に返す sentinel。
// 実用上 main.go が必ず注入するので、テスト便宜のためのガード。
var errNoConfigManager = fmt.Errorf("config manager is not configured")

// requireCfgMgr は c.cfgMgr が non-nil であることを保証する。
// nil なら stderr に出してエラーを返す。
func requireCfgMgr(c *config, cmd *cobra.Command) (*configpkg.Manager, error) {
	if c.cfgMgr == nil {
		printErr(cmd.ErrOrStderr(), "config manager is not configured (build issue)")
		return nil, errNoConfigManager
	}
	return c.cfgMgr, nil
}

// newConfigCmd は `chatgrove config` の親コマンドを構築する。
// 自身は何もせず、サブコマンドを AddCommand する。
func newConfigCmd(c *config) *cobra.Command {
	cmd := &cobra.Command{
		Use:   "config",
		Short: "設定値の取得・変更・検証",
	}
	cmd.AddCommand(newConfigGetCmd(c))
	cmd.AddCommand(newConfigSetCmd(c))
	cmd.AddCommand(newConfigUnsetCmd(c))
	cmd.AddCommand(newConfigVerifyCmd(c))
	return cmd
}

// newConfigVerifyCmd は `chatgrove config verify apikey.<provider>` を構築する。
// API キーが実プロバイダーに対して有効か Verifier 経由で問い合わせる。
func newConfigVerifyCmd(c *config) *cobra.Command {
	return &cobra.Command{
		Use:   "verify <key>",
		Short: "API キーが実プロバイダーで有効か検証する",
		Args:  cobra.ExactArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			mgr, err := requireCfgMgr(c, cmd)
			if err != nil {
				return err
			}
			pk, perr := parseDottedKey(args[0])
			if perr != nil {
				printErr(cmd.ErrOrStderr(), "%v", perr)
				return perr
			}
			if pk.target != targetAPIKey {
				err := fmt.Errorf("verify is only supported for apikey.<provider> keys")
				printErr(cmd.ErrOrStderr(), "%v", err)
				return err
			}

			err = mgr.Verify(cmd.Context(), pk.provider)
			if err == nil {
				printOK(cmd.OutOrStdout(), "%s APIキーは有効です", pk.provider)
				return nil
			}
			renderVerifyError(cmd.ErrOrStderr(), pk.provider, err)
			return err
		},
	}
}

// renderVerifyError は Verify が返したエラーを sentinel ごとに人間可読な
// メッセージに変換して stderr に出力する。
func renderVerifyError(w fmtWriter, provider string, err error) {
	switch {
	case errors.Is(err, providerpkg.ErrAuth):
		var pe *providerpkg.ProviderError
		if errors.As(err, &pe) && pe.StatusCode > 0 {
			printErr(w, "%s APIキーが無効です (%d Unauthorized)", provider, pe.StatusCode)
			return
		}
		printErr(w, "%s APIキーが無効です", provider)
	case errors.Is(err, providerpkg.ErrRateLimit):
		printErr(w, "レート制限が発生しています (しばらく待って再実行してください)")
	case errors.Is(err, providerpkg.ErrNetwork):
		printErr(w, "ネットワークエラー: %s", extractErrMessage(err))
	case errors.Is(err, providerpkg.ErrServer):
		printErr(w, "サーバエラー: %s", extractErrMessage(err))
	case errors.Is(err, providerpkg.ErrMalformedResponse):
		printErr(w, "プロバイダーから不正なレスポンスを受信しました")
	case errors.Is(err, providerpkg.ErrUnknownProvider):
		printErr(w, "未知のプロバイダー: %s", provider)
	case errors.Is(err, configpkg.ErrKeyNotSet):
		printErr(w, "APIキーが設定されていません (chatgrove config set apikey.PROVIDER VALUE で設定してください)")
	case errors.Is(err, configpkg.ErrVerifierNotConfigured):
		printErr(w, "Verifier が未設定です (内部エラー)")
	default:
		printErr(w, "%s", err.Error())
	}
}

// extractErrMessage は ProviderError があればその Message を、なければ Error() を返す。
func extractErrMessage(err error) string {
	var pe *providerpkg.ProviderError
	if errors.As(err, &pe) && pe.Message != "" {
		return pe.Message
	}
	return err.Error()
}

// newConfigUnsetCmd は `chatgrove config unset apikey.<provider>` を構築する。
// apikey.X 以外の dotted key は明示的に拒否する (provider / model / summary 等は set でのみ操作)。
func newConfigUnsetCmd(c *config) *cobra.Command {
	return &cobra.Command{
		Use:   "unset <key>",
		Short: "API キーを削除する (apikey.<provider> のみ)",
		Args:  cobra.ExactArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			mgr, err := requireCfgMgr(c, cmd)
			if err != nil {
				return err
			}
			pk, perr := parseDottedKey(args[0])
			if perr != nil {
				printErr(cmd.ErrOrStderr(), "%v", perr)
				return perr
			}
			if pk.target != targetAPIKey {
				err := fmt.Errorf("unset is only supported for apikey.<provider> keys")
				printErr(cmd.ErrOrStderr(), "%v", err)
				return err
			}
			if err := mgr.UnsetAPIKey(pk.provider); err != nil {
				printErr(cmd.ErrOrStderr(), "%v", err)
				return err
			}
			printOK(cmd.OutOrStdout(), "APIキー (apikey.%s) を削除しました", pk.provider)
			return nil
		},
	}
}

// newConfigSetCmd は `chatgrove config set <key> <value>` を構築する。
// dotted key を parseDottedKey で解釈し、対応する Manager メソッドへ委譲。
func newConfigSetCmd(c *config) *cobra.Command {
	return &cobra.Command{
		Use:   "set <key> <value>",
		Short: "設定値を変更する (dotted key)",
		Args:  cobra.ExactArgs(2),
		RunE: func(cmd *cobra.Command, args []string) error {
			mgr, err := requireCfgMgr(c, cmd)
			if err != nil {
				return err
			}
			return runConfigSetDispatch(cmd, mgr, args[0], args[1])
		},
	}
}

// runConfigSetDispatch は parseDottedKey の結果に応じて Manager を呼び分ける。
// エラーは printErr で stderr に書いてから error として返す (上位で exit 1)。
func runConfigSetDispatch(cmd *cobra.Command, mgr *configpkg.Manager, key, value string) error {
	pk, err := parseDottedKey(key)
	if err != nil {
		printErr(cmd.ErrOrStderr(), "%v", err)
		return err
	}

	switch pk.target {
	case targetProvider:
		if err := mgr.SetProvider(value); err != nil {
			printErr(cmd.ErrOrStderr(), "%v", err)
			return err
		}
		printOK(cmd.OutOrStdout(), "プロバイダーを %s に設定しました", value)

	case targetAPIKey:
		out, err := mgr.SetAPIKey(pk.provider, value)
		if err != nil {
			printErr(cmd.ErrOrStderr(), "%v", err)
			return err
		}
		if out.UsedKeychain {
			printOK(cmd.OutOrStdout(), "APIキーをキーチェーンに保存しました")
		} else if out.FallbackUsed {
			printWarn(cmd.OutOrStdout(), "キーチェーンが利用できません: %s", out.Reason)
			printRaw(cmd.OutOrStdout(), "  ~/.config/chat-grove/config.json に保存しました (パーミッション: 600)\n")
		}

	case targetModel:
		if err := updateProviderField(mgr, pk.provider, func(pc *configpkg.ProviderConfig) {
			pc.Model = value
		}); err != nil {
			printErr(cmd.ErrOrStderr(), "%v", err)
			return err
		}
		printOK(cmd.OutOrStdout(), "%s のモデルを %s に設定しました", pk.provider, value)

	case targetCustomEndpoint:
		if err := updateProviderField(mgr, "custom", func(pc *configpkg.ProviderConfig) {
			pc.Endpoint = value
		}); err != nil {
			printErr(cmd.ErrOrStderr(), "%v", err)
			return err
		}
		printOK(cmd.OutOrStdout(), "custom のエンドポイントを設定しました")

	case targetCustomModel:
		if err := updateProviderField(mgr, "custom", func(pc *configpkg.ProviderConfig) {
			pc.Model = value
		}); err != nil {
			printErr(cmd.ErrOrStderr(), "%v", err)
			return err
		}
		printOK(cmd.OutOrStdout(), "custom のモデルを %s に設定しました", value)

	case targetSummaryAuto:
		v, perr := parseBoolStrict(value)
		if perr != nil {
			printErr(cmd.ErrOrStderr(), "%v", perr)
			return perr
		}
		if err := mgr.SetSummaryAuto(v); err != nil {
			printErr(cmd.ErrOrStderr(), "%v", err)
			return err
		}
		printOK(cmd.OutOrStdout(), "summary.auto を %t に設定しました", v)

	default:
		err := fmt.Errorf("unsupported key for set: %q", key)
		printErr(cmd.ErrOrStderr(), "%v", err)
		return err
	}
	return nil
}

// updateProviderField は既存 ProviderConfig を read-modify-write する。
// 新規エントリの場合は Type="openai-compat" で初期化。
func updateProviderField(mgr *configpkg.Manager, name string, mutate func(*configpkg.ProviderConfig)) error {
	snap := mgr.Snapshot()
	pc, ok := snap.Providers[name]
	if !ok {
		pc = configpkg.ProviderConfig{Type: "openai-compat"}
	}
	mutate(&pc)
	return mgr.SetProviderConfig(name, pc)
}

// parseBoolStrict は "true"/"false" のみ受理する (strconv.ParseBool より厳しい)。
// "1"/"0"/"yes"/"no" 等は拒否し UX を予測可能に保つ。
func parseBoolStrict(s string) (bool, error) {
	switch s {
	case "true":
		return true, nil
	case "false":
		return false, nil
	default:
		return false, fmt.Errorf("invalid bool value %q (use 'true' or 'false')", s)
	}
}

// newConfigGetCmd は `chatgrove config get` を構築する。
// Manager.Display() で取得した DisplayInfo を整形して stdout に出力。
func newConfigGetCmd(c *config) *cobra.Command {
	return &cobra.Command{
		Use:   "get",
		Short: "現在の設定値をマスク表示",
		Args:  cobra.NoArgs,
		RunE: func(cmd *cobra.Command, _ []string) error {
			mgr, err := requireCfgMgr(c, cmd)
			if err != nil {
				return err
			}
			di := mgr.Display()
			renderDisplay(cmd.OutOrStdout(), di)
			return nil
		},
	}
}

// renderDisplay は DisplayInfo を以下の形式で出力する:
//
//	provider: claude
//	apikey.claude:  sk-ant...wxyz  (keychain)
//	apikey.openai:  (未設定)
//	apikey.gemini:  AIza...4321    (config)
//	summary.auto:   true
//	providers.groq: type=openai-compat endpoint=... model=...
func renderDisplay(w fmtWriter, di configpkg.DisplayInfo) {
	tw := tabwriter.NewWriter(w, 0, 0, 2, ' ', 0)

	if di.Provider == "" {
		fmt.Fprintln(tw, "provider:\t(未設定)")
	} else {
		fmt.Fprintf(tw, "provider:\t%s\n", di.Provider)
	}

	// API キーをプロバイダー名でソートして決定的順に
	names := make([]string, 0, len(di.APIKeyStatus))
	for n := range di.APIKeyStatus {
		names = append(names, n)
	}
	sort.Strings(names)
	for _, n := range names {
		st := di.APIKeyStatus[n]
		if !st.Set {
			fmt.Fprintf(tw, "apikey.%s:\t(未設定)\n", n)
			continue
		}
		fmt.Fprintf(tw, "apikey.%s:\t%s\t(%s)\n", n, st.Masked, st.StorageType)
	}

	// summary
	fmt.Fprintf(tw, "summary.auto:\t%t\n", di.Summary.Auto)

	// カスタムプロバイダー (cfg.Providers)
	pnames := make([]string, 0, len(di.Providers))
	for n := range di.Providers {
		pnames = append(pnames, n)
	}
	sort.Strings(pnames)
	for _, n := range pnames {
		pc := di.Providers[n]
		fmt.Fprintf(tw, "providers.%s:\ttype=%s endpoint=%s model=%s\n",
			n, pc.Type, pc.Endpoint, pc.Model)
	}

	_ = tw.Flush()
}

// fmtWriter は io.Writer のエイリアス (本ファイル内の可読性向上用)。
type fmtWriter = interface {
	Write(p []byte) (n int, err error)
}
