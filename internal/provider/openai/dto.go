package openai

import "github.com/issy20/chat-grove/internal/provider"

// chatCompletionRequest は POST /v1/chat/completions のリクエストボディ。
type chatCompletionRequest struct {
	Model     string       `json:"model"`
	MaxTokens int          `json:"max_tokens,omitempty"`
	Messages  []oaiMessage `json:"messages"`
}

// oaiMessage は OpenAI 形式メッセージ。Role は "system" / "user" / "assistant"。
type oaiMessage struct {
	Role    string `json:"role"`
	Content string `json:"content"`
}

// chatCompletionResponse は POST /v1/chat/completions のレスポンス。
type chatCompletionResponse struct {
	Choices []choice `json:"choices"`
}

type choice struct {
	Message oaiMessage `json:"message"`
}

// errorBody は OpenAI のエラーレスポンス。
//
// 例: {"error":{"message":"...","type":"invalid_request_error","code":null}}
type errorBody struct {
	Error struct {
		Message string `json:"message"`
		Type    string `json:"type"`
	} `json:"error"`
}

// toRequest は ChatRequest を OpenAI 形式に変換する。
// System は messages 先頭に role="system" として挿入する。
func toRequest(req provider.ChatRequest, defaultModel string) chatCompletionRequest {
	model := req.Model
	if model == "" {
		model = defaultModel
	}
	msgs := make([]oaiMessage, 0, len(req.Messages)+1)
	if req.System != "" {
		msgs = append(msgs, oaiMessage{Role: "system", Content: req.System})
	}
	for _, m := range req.Messages {
		msgs = append(msgs, oaiMessage{Role: m.Role, Content: m.Content})
	}
	return chatCompletionRequest{
		Model:     model,
		MaxTokens: req.MaxTokens, // 0 なら omitempty で省略 → API 側のデフォルト
		Messages:  msgs,
	}
}

// fromResponse は choices[0].message.content を取り出す。
// choices が空のときは "" を返す。
func fromResponse(r chatCompletionResponse) string {
	if len(r.Choices) == 0 {
		return ""
	}
	return r.Choices[0].Message.Content
}
