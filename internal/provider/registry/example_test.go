package registry_test

import (
	"context"
	"fmt"
	"net/http"
	"net/http/httptest"

	"github.com/issy20/chat-grove/internal/config"
	"github.com/issy20/chat-grove/internal/config/keychain"
	persistencefs "github.com/issy20/chat-grove/internal/persistence/fs"
	"github.com/issy20/chat-grove/internal/provider"
	"github.com/issy20/chat-grove/internal/provider/claude"
	"github.com/issy20/chat-grove/internal/provider/registry"
)

// Example_verify は registry.NewVerifier を config.Manager に注入し、
// `manager.Verify(ctx, "claude")` 経由で API キー検証を行う最小例を示す。
func Example_verify() {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("content-type", "application/json")
		_, _ = w.Write([]byte(`{"content":[{"type":"text","text":"ok"}]}`))
	}))
	defer srv.Close()

	mem := persistencefs.NewMem()
	mk := keychain.NewMem()
	_ = mk.Set("claude", "sk-ant-test")

	// claude を test サーバに向けるため Resolver を直接構築 (本番では
	// registry.Default(...) を使う)
	resolver := exampleResolver{mem: mem, mk: mk, srv: srv}

	mgr, err := config.New(
		config.WithBaseDir("/chat-grove"),
		config.WithFS(mem),
		config.WithKeychain(mk),
		config.WithVerifier(registry.NewVerifier(resolver)),
	)
	if err != nil {
		panic(err)
	}

	if err := mgr.Verify(context.Background(), "claude"); err != nil {
		fmt.Println("invalid")
	} else {
		fmt.Println("valid")
	}

	// Output:
	// valid
}

type exampleResolver struct {
	mem persistencefs.FS
	mk  keychain.Keychain
	srv *httptest.Server
}

func (e exampleResolver) Get(name string) (provider.Provider, error) {
	if name != "claude" {
		return nil, &provider.ProviderError{Provider: name, Code: provider.ErrUnknownProvider}
	}
	key, err := e.mk.Get(name)
	if err != nil {
		return nil, err
	}
	return claude.New(
		claude.WithAPIKey(key),
		claude.WithBaseURL(e.srv.URL),
		claude.WithHTTPDoer(e.srv.Client()),
	), nil
}
