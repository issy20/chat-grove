package cli_test

import (
	"bytes"
	"fmt"

	"github.com/issy20/chat-grove/internal/cli"
	configpkg "github.com/issy20/chat-grove/internal/config"
	"github.com/issy20/chat-grove/internal/config/keychain"
	persistencefs "github.com/issy20/chat-grove/internal/persistence/fs"
)

// Example_configGet は memfs + memkc に既存設定を入れて
// `chatgrove config get` を実行するフローを Output コメント付きで示す。
func Example_configGet() {
	mem := persistencefs.NewMem()
	mk := keychain.NewMem()
	_ = mk.Set("claude", "sk-ant-1234567890abcd")

	mgr, err := configpkg.New(
		configpkg.WithBaseDir("/example"),
		configpkg.WithFS(mem),
		configpkg.WithKeychain(mk),
	)
	if err != nil {
		panic(err)
	}
	_ = mgr.SetProvider("claude")

	var stdout bytes.Buffer
	cmd := cli.NewRootCmd(
		cli.WithConfigManager(mgr),
		cli.WithStdout(&stdout),
	)
	cmd.SetArgs([]string{"config", "get"})
	if err := cmd.Execute(); err != nil {
		panic(err)
	}
	fmt.Print(stdout.String())

	// Output:
	// provider:       claude
	// apikey.claude:  sk-ant...abcd  (keychain)
	// apikey.gemini:  (未設定)
	// apikey.openai:  (未設定)
	// summary.auto:   true
}
