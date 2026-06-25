package gemini

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/url"

	"github.com/issy20/chat-grove/internal/provider"
)

const (
	providerName   = "gemini"
	defaultBaseURL = "https://generativelanguage.googleapis.com"
	defaultModel   = "gemini-2.5-pro"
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

// New は gemini プロバイダーを生成する。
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

// Chat は POST /v1beta/models/{model}:generateContent?key=... を呼ぶ。
func (c *client) Chat(ctx context.Context, req provider.ChatRequest) (provider.ChatResponse, error) {
	if req.GenerateTitle {
		req.System = provider.AppendTitleInstruction(req.System)
	}
	model := req.Model
	if model == "" {
		model = c.model
	}

	body, err := c.doGenerate(ctx, model, c.apiKey, toRequest(req))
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

// Verify は GET /v1beta/models?key=... で疎通確認する。
func (c *client) Verify(ctx context.Context, apiKey string) error {
	u := c.baseURL + "/v1beta/models?key=" + url.QueryEscape(apiKey)
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, u, nil)
	if err != nil {
		return c.wrapErr(0, provider.ErrNetwork, err.Error())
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

// doGenerate は実際の HTTP 呼び出し + デコードを行う。
func (c *client) doGenerate(ctx context.Context, model, apiKey string, body generateContentRequest) (generateContentResponse, error) {
	raw, err := json.Marshal(body)
	if err != nil {
		return generateContentResponse{}, c.wrapErr(0, provider.ErrMalformedResponse,
			fmt.Sprintf("marshal request: %v", err))
	}
	u := fmt.Sprintf("%s/v1beta/models/%s:generateContent?key=%s",
		c.baseURL, url.PathEscape(model), url.QueryEscape(apiKey))

	req, err := http.NewRequestWithContext(ctx, http.MethodPost, u, bytes.NewReader(raw))
	if err != nil {
		return generateContentResponse{}, c.wrapErr(0, provider.ErrNetwork, err.Error())
	}
	req.Header.Set("content-type", "application/json")

	resp, err := c.http.Do(req)
	if err != nil {
		if ctxErr := ctx.Err(); ctxErr != nil {
			return generateContentResponse{}, ctxErr
		}
		return generateContentResponse{}, c.wrapErr(0, provider.ErrNetwork, err.Error())
	}
	defer resp.Body.Close()
	respBytes, err := io.ReadAll(resp.Body)
	if err != nil {
		return generateContentResponse{}, c.wrapErr(resp.StatusCode, provider.ErrNetwork,
			fmt.Sprintf("read body: %v", err))
	}
	if code := provider.ClassifyStatus(resp.StatusCode); code != nil {
		return generateContentResponse{}, c.wrapErr(resp.StatusCode, code, extractErrorMessage(respBytes))
	}
	var decoded generateContentResponse
	if err := json.Unmarshal(respBytes, &decoded); err != nil {
		return generateContentResponse{}, c.wrapErr(resp.StatusCode, provider.ErrMalformedResponse,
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
