package domain

// Role は会話メッセージの発話主体を表す。
// 有効な値は RoleUser または RoleAssistant のみ。
type Role string

const (
	RoleUser      Role = "user"
	RoleAssistant Role = "assistant"
)

// Valid は Role が許可された値かを返す。
func (r Role) Valid() bool {
	switch r {
	case RoleUser, RoleAssistant:
		return true
	default:
		return false
	}
}

// Message は会話の1ターンを表す値オブジェクト。
// 直接構築するのではなく NewMessage を経由してバリデーションを通すこと。
type Message struct {
	Role    Role
	Content string
}

// NewMessage は Role のバリデーションを行いながら Message を生成する。
// Role が不正な場合は ErrInvalidRole を返す。
func NewMessage(role Role, content string) (Message, error) {
	if !role.Valid() {
		return Message{}, ErrInvalidRole
	}
	return Message{Role: role, Content: content}, nil
}
