package claude

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"

	"github.com/issy20/chat-grove/internal/provider"
)

const (
	providerName        = "claude"
	defaultBaseURL      = "https://api.anthropic.com"
	defaultModel        = "claude-sonnet-4-6"
	defaultMaxTokens    = 4096
	anthropicVersion    = "2023-06-01"
	verifyMessageMaxTok = 1
)

// client は Anthropic Messages API へのクライアント。非公開。
type client struct {
	apiKey  string
	model   string
	http    provider.HTTPDoer
	baseURL string
}

// Option は [New] の挙動を変更する Functional Option。
type Option func(*client)

// WithAPIKey は API キーを設定する。Chat / Verify には必須。
func WithAPIKey(k string) Option { return func(c *client) { c.apiKey = k } }

// WithModel は使用モデル名を上書きする (空なら [defaultModel])。
func WithModel(m string) Option { return func(c *client) { c.model = m } }

// WithHTTPDoer は HTTP クライアントを差し替える。テスト時に httptest クライアントを注入する用途。
func WithHTTPDoer(d provider.HTTPDoer) Option { return func(c *client) { c.http = d } }

// WithBaseURL はエンドポイント基底 URL を上書きする (テスト用)。
func WithBaseURL(u string) Option { return func(c *client) { c.baseURL = u } }

// New は claude プロバイダーを生成する。
//
// 必須: WithAPIKey。省略時は実際のリクエストで 401 が返る。
// HTTPDoer 未指定時は [provider.NewHTTPClient] を内部で生成。
func New(opts ...Option) provider.Provider {
	c := &client{
		model:   defaultModel,
		baseURL: defaultBaseURL,
	}
	for _, opt := range opts {
		opt(c)
	}
	if c.http == nil {
		c.http = provider.NewHTTPClient()
	}
	return c
}

// Name は "claude" を返す。
func (c *client) Name() string { return providerName }

// Chat は POST /v1/messages を呼んで応答を返す。
//
// GenerateTitle=true のとき system prompt 末尾に title 抽出指示を追記し、
// 応答から [TITLE: ...] 行を取り出して [provider.ChatResponse.SessionTitle]
// にセットする (抽出失敗は致命傷扱いしない)。
func (c *client) Chat(ctx context.Context, req provider.ChatRequest) (provider.ChatResponse, error) {
	if req.GenerateTitle {
		req.System = provider.AppendTitleInstruction(req.System)
	}

	body, err := c.doMessages(ctx, toRequest(req, c.model, defaultMaxTokens))
	if err != nil {
		return provider.ChatResponse{}, err
	}

	reply := fromResponse(body)
	resp := provider.ChatResponse{Reply: reply}
	if req.GenerateTitle {
		resp.Reply, resp.SessionTitle = provider.ExtractTitle(reply)
	}
	return resp, nil
}

// Verify は最小トークンで POST /v1/messages を叩き、API キーの有効性を確認する。
// 成功 → nil、失敗 → *provider.ProviderError。
func (c *client) Verify(ctx context.Context, apiKey string) error {
	probe := *c
	probe.apiKey = apiKey
	_, err := probe.doMessages(ctx, messagesRequest{
		Model:     c.model,
		MaxTokens: verifyMessageMaxTok,
		Messages:  []anthropicMessage{{Role: provider.RoleUser, Content: "ping"}},
	})
	return err
}

// doMessages は実際の HTTP 呼び出し + レスポンスデコードを行う共通ヘルパ。
func (c *client) doMessages(ctx context.Context, body messagesRequest) (messagesResponse, error) {
	raw, err := json.Marshal(body)
	if err != nil {
		return messagesResponse{}, c.wrapErr(0, provider.ErrMalformedResponse,
			fmt.Sprintf("marshal request: %v", err))
	}

	req, err := http.NewRequestWithContext(ctx, http.MethodPost,
		c.baseURL+"/v1/messages", bytes.NewReader(raw))
	if err != nil {
		return messagesResponse{}, c.wrapErr(0, provider.ErrNetwork, err.Error())
	}
	req.Header.Set("content-type", "application/json")
	req.Header.Set("x-api-key", c.apiKey)
	req.Header.Set("anthropic-version", anthropicVersion)

	resp, err := c.http.Do(req)
	if err != nil {
		// context キャンセルはそのまま伝播 (ProviderError でラップしない)
		if ctxErr := ctx.Err(); ctxErr != nil {
			return messagesResponse{}, ctxErr
		}
		return messagesResponse{}, c.wrapErr(0, provider.ErrNetwork, err.Error())
	}
	defer resp.Body.Close()

	respBytes, err := io.ReadAll(resp.Body)
	if err != nil {
		return messagesResponse{}, c.wrapErr(resp.StatusCode, provider.ErrNetwork,
			fmt.Sprintf("read body: %v", err))
	}

	if code := provider.ClassifyStatus(resp.StatusCode); code != nil {
		msg := extractErrorMessage(respBytes)
		return messagesResponse{}, c.wrapErr(resp.StatusCode, code, msg)
	}

	var decoded messagesResponse
	if err := json.Unmarshal(respBytes, &decoded); err != nil {
		return messagesResponse{}, c.wrapErr(resp.StatusCode, provider.ErrMalformedResponse,
			truncate(string(respBytes), 200))
	}
	return decoded, nil
}

// wrapErr は ProviderError を生成する内部ショートカット。
func (c *client) wrapErr(status int, code error, msg string) error {
	return &provider.ProviderError{
		Provider:   providerName,
		Code:       code,
		StatusCode: status,
		Message:    msg,
	}
}

// extractErrorMessage はエラーレスポンス本文からメッセージを取り出す。
// パース失敗 / フォーマット不一致時は本文の先頭 200 文字を返す。
func extractErrorMessage(b []byte) string {
	var e errorBody
	if err := json.Unmarshal(b, &e); err == nil && e.Error.Message != "" {
		return e.Error.Message
	}
	return truncate(string(b), 200)
}

func truncate(s string, n int) string {
	if len(s) <= n {
		return s
	}
	return s[:n] + "..."
}

// 静的アサート (compile-time): client が provider.Provider を満たす
var _ provider.Provider = (*client)(nil)
