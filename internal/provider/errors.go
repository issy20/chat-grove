package provider

import (
	"errors"
	"fmt"
)

// プロバイダーレイヤが返す sentinel エラー。
// 上位レイヤは [errors.Is] でこれらを判定できる。
var (
	ErrAuth              = errors.New("provider: authentication failed")
	ErrRateLimit         = errors.New("provider: rate limit exceeded")
	ErrServer            = errors.New("provider: server error")
	ErrNetwork           = errors.New("provider: network error")
	ErrMalformedResponse = errors.New("provider: malformed response")
	ErrUnknownProvider   = errors.New("provider: unknown provider")
)

// ProviderError は HTTP 呼び出しに伴うエラーをラップする型。
//
//   - Provider:   "claude" / "openai" / "gemini" / "openaicompat" / 未知名
//   - Code:       上記 sentinel のいずれか (Unwrap 対象)
//   - StatusCode: HTTP ステータス。ネットワーク前段のエラーは 0
//   - Message:    ユーザ向けの追加情報 (API キー本体は含めない)
type ProviderError struct {
	Provider   string
	Code       error
	StatusCode int
	Message    string
}

// Error は人間可読な 1 行表現を返す。API キー本体は格納しない設計のため
// このメッセージをそのままログに出しても安全。
func (e *ProviderError) Error() string {
	if e.StatusCode > 0 {
		return fmt.Sprintf("provider %q: %s (status %d): %s",
			e.Provider, e.Code.Error(), e.StatusCode, e.Message)
	}
	return fmt.Sprintf("provider %q: %s: %s", e.Provider, e.Code.Error(), e.Message)
}

// Unwrap は [errors.Is] / [errors.As] が Code に到達できるようにする。
func (e *ProviderError) Unwrap() error { return e.Code }

// ClassifyStatus は HTTP ステータスコードを sentinel エラーに変換する。
//
//   - 2xx        → nil
//   - 401 / 403  → [ErrAuth]
//   - 429        → [ErrRateLimit]
//   - 5xx + その他 4xx → [ErrServer]
//
// 本関数は HTTP レスポンス本文を読まないため、呼び出し側は別途
// ボディからメッセージを抽出して [ProviderError.Message] に格納する。
func ClassifyStatus(status int) error {
	switch {
	case status >= 200 && status < 300:
		return nil
	case status == 401 || status == 403:
		return ErrAuth
	case status == 429:
		return ErrRateLimit
	default:
		return ErrServer
	}
}
