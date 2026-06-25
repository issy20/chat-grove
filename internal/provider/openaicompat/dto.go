package openaicompat

import "github.com/issy20/chat-grove/internal/provider"

// chatCompletionRequest は POST /chat/completions のリクエストボディ。
// OpenAI と同形式だが、本パッケージの独立性を保つため意図的にコピー定義。
type chatCompletionRequest struct {
	Model     string       `json:"model"`
	MaxTokens int          `json:"max_tokens,omitempty"`
	Messages  []oaiMessage `json:"messages"`
}

type oaiMessage struct {
	Role    string `json:"role"`
	Content string `json:"content"`
}

type chatCompletionResponse struct {
	Choices []choice `json:"choices"`
}

type choice struct {
	Message oaiMessage `json:"message"`
}

// errorBody は OpenAI と同型。プロバイダーごとに微妙に違うフィールドが
// あるが、ここでは message だけ取り出せれば十分。
type errorBody struct {
	Error struct {
		Message string `json:"message"`
	} `json:"error"`
}

// toRequest は ChatRequest を OpenAI 互換形式に変換する。
// System は messages 先頭に role="system" として挿入する。
func toRequest(req provider.ChatRequest, model string) chatCompletionRequest {
	msgs := make([]oaiMessage, 0, len(req.Messages)+1)
	if req.System != "" {
		msgs = append(msgs, oaiMessage{Role: "system", Content: req.System})
	}
	for _, m := range req.Messages {
		msgs = append(msgs, oaiMessage{Role: m.Role, Content: m.Content})
	}
	if req.Model != "" {
		model = req.Model
	}
	return chatCompletionRequest{
		Model:     model,
		MaxTokens: req.MaxTokens,
		Messages:  msgs,
	}
}

// fromResponse は choices[0].message.content を取り出す。
func fromResponse(r chatCompletionResponse) string {
	if len(r.Choices) == 0 {
		return ""
	}
	return r.Choices[0].Message.Content
}
