package persistence

import (
	"errors"
	"fmt"
)

// 永続化レイヤが返す sentinel エラー。
// 上位レイヤは [errors.Is] でこれらを判定できる。
var (
	ErrNotFound  = errors.New("persistence: session not found")
	ErrCorrupted = errors.New("persistence: session data corrupted")
	ErrInvalidID = errors.New("persistence: invalid session ID")
	ErrIO        = errors.New("persistence: io error")
)

// NotFoundError は LoadSession / DeleteSession で対象セッションが見つからなかった
// 場合に返されるラップ型。errors.Is(err, ErrNotFound) で判定可能。
type NotFoundError struct {
	SessionID string
}

func (e *NotFoundError) Error() string {
	return fmt.Sprintf("persistence: session not found: %s", e.SessionID)
}

func (e *NotFoundError) Unwrap() error { return ErrNotFound }

// CorruptedError は LoadSession 時にデータの破損や整合性違反が検出された
// 場合に返されるラップ型。errors.Is(err, ErrCorrupted) で判定可能。
type CorruptedError struct {
	SessionID string
	Reason    string
}

func (e *CorruptedError) Error() string {
	return fmt.Sprintf("persistence: session %s corrupted: %s", e.SessionID, e.Reason)
}

func (e *CorruptedError) Unwrap() error { return ErrCorrupted }

// InvalidIDError は SessionID にパストラバーサル文字が含まれる等で
// バリデーション失敗した場合に返されるラップ型。
// errors.Is(err, ErrInvalidID) で判定可能。
type InvalidIDError struct {
	ID string
}

func (e *InvalidIDError) Error() string {
	return fmt.Sprintf("persistence: invalid session id: %q", e.ID)
}

func (e *InvalidIDError) Unwrap() error { return ErrInvalidID }
