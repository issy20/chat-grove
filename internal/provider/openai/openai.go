package openai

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
	providerName   = "openai"
	defaultBaseURL = "https://api.openai.com"
	defaultModel   = "gpt-4o"
)

type client struct {
	apiKey  string
	model   string
	http    provider.HTTPDoer
	baseURL string
}

// Option は [New] の挙動を変更する Functional Option。
type Option func(*client)

func WithAPIKey(k string) Option              { return func(c *client) { c.apiKey = k } }
func WithModel(m string) Option               { return func(c *client) { c.model = m } }
func WithHTTPDoer(d provider.HTTPDoer) Option { return func(c *client) { c.http = d } }
func WithBaseURL(u string) Option             { return func(c *client) { c.baseURL = u } }

// New は openai プロバイダーを生成する。HTTPDoer 未指定時は [provider.NewHTTPClient] を使う。
func New(opts ...Option) provider.Provider {
	c := &client{model: defaultModel, baseURL: defaultBaseURL}
	for _, opt := range opts {
		opt(c)
	}
	if c.http == nil {
		c.http = provider.NewHTTPClient()
	}
	return c
}

func (c *client) Name() string { return providerName }

// Chat は POST /v1/chat/completions を呼ぶ。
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

// Verify は GET /v1/models で疎通確認する。
func (c *client) Verify(ctx context.Context, apiKey string) error {
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, c.baseURL+"/v1/models", nil)
	if err != nil {
		return c.wrapErr(0, provider.ErrNetwork, err.Error())
	}
	req.Header.Set("Authorization", "Bearer "+apiKey)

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

// doChat は実 HTTP 呼び出し + デコードの共通ヘルパ。
func (c *client) doChat(ctx context.Context, body chatCompletionRequest) (chatCompletionResponse, error) {
	raw, err := json.Marshal(body)
	if err != nil {
		return chatCompletionResponse{}, c.wrapErr(0, provider.ErrMalformedResponse,
			fmt.Sprintf("marshal request: %v", err))
	}
	req, err := http.NewRequestWithContext(ctx, http.MethodPost,
		c.baseURL+"/v1/chat/completions", bytes.NewReader(raw))
	if err != nil {
		return chatCompletionResponse{}, c.wrapErr(0, provider.ErrNetwork, err.Error())
	}
	req.Header.Set("content-type", "application/json")
	req.Header.Set("Authorization", "Bearer "+c.apiKey)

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
