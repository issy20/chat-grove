package claude

import "github.com/issy20/chat-grove/internal/provider"

// messagesRequest は POST /v1/messages のリクエストボディ。
type messagesRequest struct {
	Model     string             `json:"model"`
	MaxTokens int                `json:"max_tokens"`
	System    string             `json:"system,omitempty"`
	Messages  []anthropicMessage `json:"messages"`
}

// anthropicMessage は Anthropic 形式の 1 メッセージ。content はテキスト
// (本 spec ではマルチモーダル非対応)。
type anthropicMessage struct {
	Role    string `json:"role"`
	Content string `json:"content"`
}

// messagesResponse は POST /v1/messages のレスポンス。
type messagesResponse struct {
	Content    []contentBlock `json:"content"`
	StopReason string         `json:"stop_reason"`
}

// contentBlock は Anthropic レスポンスの 1 ブロック (text のみ扱う)。
type contentBlock struct {
	Type string `json:"type"`
	Text string `json:"text"`
}

// errorBody は Anthropic のエラーレスポンス本体。
//
// 例: {"type":"error","error":{"type":"authentication_error","message":"invalid x-api-key"}}
type errorBody struct {
	Type  string `json:"type"`
	Error struct {
		Type    string `json:"type"`
		Message string `json:"message"`
	} `json:"error"`
}

// toRequest は共通 ChatRequest を Anthropic 形式に変換する。
func toRequest(req provider.ChatRequest, defaultModel string, defaultMaxTokens int) messagesRequest {
	model := req.Model
	if model == "" {
		model = defaultModel
	}
	maxTokens := req.MaxTokens
	if maxTokens == 0 {
		maxTokens = defaultMaxTokens
	}
	msgs := make([]anthropicMessage, 0, len(req.Messages))
	for _, m := range req.Messages {
		msgs = append(msgs, anthropicMessage{Role: m.Role, Content: m.Content})
	}
	return messagesRequest{
		Model:     model,
		MaxTokens: maxTokens,
		System:    req.System,
		Messages:  msgs,
	}
}

// fromResponse は Anthropic レスポンスから本文テキストを連結する。
// 複数 content ブロックがある場合は順に連結 (text 以外は無視)。
func fromResponse(r messagesResponse) string {
	var s string
	for _, c := range r.Content {
		if c.Type == "text" {
			s += c.Text
		}
	}
	return s
}
