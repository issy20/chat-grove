package gemini

import "github.com/issy20/chat-grove/internal/provider"

// generateContentRequest は POST /v1beta/models/{model}:generateContent のボディ。
type generateContentRequest struct {
	Contents          []geminiContent `json:"contents"`
	SystemInstruction *geminiContent  `json:"systemInstruction,omitempty"`
}

// geminiContent は Gemini 形式の 1 ターン (user / model)。
type geminiContent struct {
	Role  string       `json:"role,omitempty"`
	Parts []geminiPart `json:"parts"`
}

type geminiPart struct {
	Text string `json:"text"`
}

// generateContentResponse は generateContent のレスポンス。
type generateContentResponse struct {
	Candidates []candidate `json:"candidates"`
}

type candidate struct {
	Content geminiContent `json:"content"`
}

// errorBody は Gemini のエラーレスポンス。
//
// 例: {"error":{"code":401,"message":"API key not valid","status":"UNAUTHENTICATED"}}
type errorBody struct {
	Error struct {
		Code    int    `json:"code"`
		Message string `json:"message"`
		Status  string `json:"status"`
	} `json:"error"`
}

// roleToGemini は provider.Role を Gemini の role に変換する。
//
//   - "user"      → "user"
//   - "assistant" → "model"
//   - その他       → そのまま (Gemini が validate)
func roleToGemini(r string) string {
	if r == provider.RoleAssistant {
		return "model"
	}
	return r
}

// toRequest は ChatRequest を Gemini 形式に変換する。
// System は systemInstruction フィールドに、それ以外は contents に。
func toRequest(req provider.ChatRequest) generateContentRequest {
	contents := make([]geminiContent, 0, len(req.Messages))
	for _, m := range req.Messages {
		contents = append(contents, geminiContent{
			Role:  roleToGemini(m.Role),
			Parts: []geminiPart{{Text: m.Content}},
		})
	}
	r := generateContentRequest{Contents: contents}
	if req.System != "" {
		r.SystemInstruction = &geminiContent{
			Parts: []geminiPart{{Text: req.System}},
		}
	}
	return r
}

// fromResponse は最初の candidate の最初の part のテキストを返す。
// 候補が空 / parts が空 / text が空の場合は "" を返す。
func fromResponse(r generateContentResponse) string {
	if len(r.Candidates) == 0 || len(r.Candidates[0].Content.Parts) == 0 {
		return ""
	}
	var s string
	for _, p := range r.Candidates[0].Content.Parts {
		s += p.Text
	}
	return s
}
