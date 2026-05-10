package provider

import "context"

// summaryInstruction は [Summarize] が system prompt として送信する固定文言。
// 100〜200 字 / 箇条書き禁止 / 敬体不要 を指示。
const summaryInstruction = "次の会話を 100〜200 字で要約してください。箇条書きは使わず、敬体 (です・ます調) も不要です。要点のみを散文で記述してください。"

// Summarize は messages を要約した文字列を返す。
//
//   - messages 空 → "" を返し、Provider は呼び出さない
//   - 通常 → 共通の要約指示を system prompt に入れて p.Chat を 1 回呼び、応答をそのまま返す
//   - p のエラーはそのまま伝播
//
// 本関数は内部状態を持たないため goroutine から並行呼び出し可能。
// (ただし渡す Provider 実装の並行性は実装次第)
func Summarize(ctx context.Context, p Provider, messages []Message) (string, error) {
	if len(messages) == 0 {
		return "", nil
	}
	resp, err := p.Chat(ctx, ChatRequest{
		System:   summaryInstruction,
		Messages: messages,
	})
	if err != nil {
		return "", err
	}
	return resp.Reply, nil
}
