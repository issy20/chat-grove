package openaicompat

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"strings"

	"github.com/issy20/chat-grove/internal/provider"
)

const providerName = "openaicompat"

type client struct {
	endpoint string // 必須
	apiKey   string // 空可 (Ollama 等)
	model    string // 必須
	http     provider.HTTPDoer
}

// Option は [New] の挙動を変更する Functional Option。
type Option func(*client)

// WithEndpoint は接続先のベース URL を設定する (例: "https://api.groq.com/openai/v1")。
// 末尾スラッシュは有無どちらでもよい。
func WithEndpoint(u string) Option { return func(c *client) { c.endpoint = u } }

// WithAPIKey は API キーを設定する。空のとき Authorization ヘッダは送信しない
// (Ollama などの認証不要環境向け)。
func WithAPIKey(k string) Option { return func(c *client) { c.apiKey = k } }

// WithModel は使用モデル名を設定する。
func WithModel(m string) Option { return func(c *client) { c.model = m } }

// WithHTTPDoer は HTTP クライアントを差し替える (テスト用)。
func WithHTTPDoer(d provider.HTTPDoer) Option { return func(c *client) { c.http = d } }

// New は OpenAI 互換プロバイダーを生成する。
// WithEndpoint / WithModel は必須 (省略時は空のまま、Chat 呼び出し時に意味的に失敗する可能性あり)。
func New(opts ...Option) provider.Provider {
	c := &client{}
	for _, opt := range opts {
		opt(c)
	}
	if c.http == nil {
		c.http = provider.NewHTTPClient()
	}
	return c
}

func (c *client) Name() string { return providerName }

// joinPath は endpoint の末尾スラッシュ有無を正規化して path を結合する。
func joinPath(endpoint, path string) string {
	return strings.TrimRight(endpoint, "/") + "/" + strings.TrimLeft(path, "/")
}

// Chat は POST {endpoint}/chat/completions を呼ぶ。
func (c *client) Chat(ctx context.Context, req provider.ChatRequest) (provider.ChatResponse, error) {
	if req.GenerateTitle {
		req.System = provider.AppendTitleInstruction(req.System)
	}

	body, err := c.doChat(ctx, toRequest(req, c.model))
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

// Verify は GET {endpoint}/models で疎通確認する。
func (c *client) Verify(ctx context.Context, apiKey string) error {
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, joinPath(c.endpoint, "models"), nil)
	if err != nil {
		return c.wrapErr(0, provider.ErrNetwork, err.Error())
	}
	if apiKey != "" {
		req.Header.Set("Authorization", "Bearer "+apiKey)
	}
	resp, err := c.http.Do(req)
	if err != nil {
		if ctxErr := ctx.Err(); ctxErr != nil {
			return ctxErr
		}
		return c.wrapErr(0, provider.ErrNetwork, err.Error())
	}
	defer resp.Body.Close()
	respBytes, _ := io.ReadAll(resp.Body)
	if code := provider.ClassifyStatus(resp.StatusCode); code != nil {
		return c.wrapErr(resp.StatusCode, code, extractErrorMessage(respBytes))
	}
	return nil
}

func (c *client) doChat(ctx context.Context, body chatCompletionRequest) (chatCompletionResponse, error) {
	raw, err := json.Marshal(body)
	if err != nil {
		return chatCompletionResponse{}, c.wrapErr(0, provider.ErrMalformedResponse,
			fmt.Sprintf("marshal request: %v", err))
	}
	req, err := http.NewRequestWithContext(ctx, http.MethodPost,
		joinPath(c.endpoint, "chat/completions"), bytes.NewReader(raw))
	if err != nil {
		return chatCompletionResponse{}, c.wrapErr(0, provider.ErrNetwork, err.Error())
	}
	req.Header.Set("content-type", "application/json")
	if c.apiKey != "" {
		req.Header.Set("Authorization", "Bearer "+c.apiKey)
	}

	resp, err := c.http.Do(req)
	if err != nil {
		if ctxErr := ctx.Err(); ctxErr != nil {
			return chatCompletionResponse{}, ctxErr
		}
		return chatCompletionResponse{}, c.wrapErr(0, provider.ErrNetwork, err.Error())
	}
	defer resp.Body.Close()
	respBytes, err := io.ReadAll(resp.Body)
	if err != nil {
		return chatCompletionResponse{}, c.wrapErr(resp.StatusCode, provider.ErrNetwork,
			fmt.Sprintf("read body: %v", err))
	}
	if code := provider.ClassifyStatus(resp.StatusCode); code != nil {
		return chatCompletionResponse{}, c.wrapErr(resp.StatusCode, code, extractErrorMessage(respBytes))
	}
	var decoded chatCompletionResponse
	if err := json.Unmarshal(respBytes, &decoded); err != nil {
		return chatCompletionResponse{}, c.wrapErr(resp.StatusCode, provider.ErrMalformedResponse,
			truncate(string(respBytes), 200))
	}
	return decoded, nil
}

func (c *client) wrapErr(status int, code error, msg string) error {
	return &provider.ProviderError{Provider: providerName, Code: code, StatusCode: status, Message: msg}
}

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

var _ provider.Provider = (*client)(nil)
