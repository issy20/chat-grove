package provider

import "context"

// Role 定数: [Message.Role] に許可される値。
const (
	RoleUser      = "user"
	RoleAssistant = "assistant"
)

// Provider は AI プロバイダーへの統一ファサード。
//
// 実装は本パッケージのサブパッケージ (claude / openai / gemini /
// openaicompat) に存在する。利用者は [registry.Default] で取得した
// [Provider] を呼び出すだけで、どのプロバイダーかを意識せずに会話できる。
type Provider interface {
	// Chat はリクエストを送信し、応答とオプションのセッションタイトルを返す。
	// ctx のキャンセルで進行中の HTTP リクエストを中断する。
	Chat(ctx context.Context, req ChatRequest) (ChatResponse, error)
	// Name はプロバイダー識別名 (例: "claude") を返す。
	Name() string
}

// ChatRequest は [Provider.Chat] に渡すリクエストパラメータ。
//
// Model / MaxTokens は 0 値のとき各プロバイダーのデフォルトが使われる。
// GenerateTitle=true のときのみセッションタイトル抽出処理が走る (1 ターン目用)。
type ChatRequest struct {
	System        string
	Messages      []Message
	Model         string
	MaxTokens     int
	GenerateTitle bool
}

// ChatResponse は [Provider.Chat] の戻り値。
//
// SessionTitle は ChatRequest.GenerateTitle=true で、かつモデルが
// 期待形式でタイトルを返したときのみ非空。抽出失敗時は Reply のみが返る。
type ChatResponse struct {
	Reply        string
	SessionTitle string
}

// Message は会話 1 ターン分。Role は [RoleUser] / [RoleAssistant] のいずれか。
type Message struct {
	Role    string
	Content string
}
