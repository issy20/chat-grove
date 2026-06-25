package provider_test

import (
	"context"
	"fmt"
	"net/http"
	"net/http/httptest"

	"github.com/issy20/chat-grove/internal/provider"
	"github.com/issy20/chat-grove/internal/provider/claude"
)

// Example_chat は claude プロバイダーで Chat を呼ぶ典型的なフローを示す。
// テスト用に httptest サーバを使って実 API を叩かずに動作を検証する。
func Example_chat() {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("content-type", "application/json")
		_, _ = w.Write([]byte(`{"content":[{"type":"text","text":"hello, chat-grove!"}]}`))
	}))
	defer srv.Close()

	p := claude.New(
		claude.WithAPIKey("sk-ant-test"),
		claude.WithBaseURL(srv.URL),
		claude.WithHTTPDoer(srv.Client()),
	)

	resp, err := p.Chat(context.Background(), provider.ChatRequest{
		System: "You are concise.",
		Messages: []provider.Message{
			{Role: provider.RoleUser, Content: "say hello"},
		},
	})
	if err != nil {
		panic(err)
	}
	fmt.Println(p.Name(), ":", resp.Reply)

	// Output:
	// claude : hello, chat-grove!
}
