package domain

import (
	"errors"
	"fmt"
	"strings"
)

// ドメイン層が返す sentinel エラー。
// 上位レイヤは errors.Is でこれらを判定できる。
var (
	ErrInvalidTitle  = errors.New("domain: title must not be empty")
	ErrInvalidRole   = errors.New("domain: invalid message role")
	ErrNotFound      = errors.New("domain: node not found")
	ErrAmbiguous     = errors.New("domain: title is ambiguous")
	ErrRootForbidden        = errors.New("domain: operation not allowed on root")
	ErrAlreadyAtRoot        = errors.New("domain: already at root")
	ErrInconsistentSnapshot = errors.New("domain: snapshot is inconsistent")
	ErrInvalidReparent      = errors.New("domain: invalid reparent operation")
)

// NotFoundError は検索系操作（FindByID / GoToTitle 等）で対象が見つからなかった
// 場合に返されるラップ型。Query には検索文字列、Suggestions には候補となるノードの
// タイトル一覧が入る。errors.Is(err, ErrNotFound) で判定可能。
type NotFoundError struct {
	Query       string
	Suggestions []string
}

func (e *NotFoundError) Error() string {
	if len(e.Suggestions) == 0 {
		return fmt.Sprintf("domain: not found: %s", e.Query)
	}
	return fmt.Sprintf("domain: not found: %s (suggestions: %s)",
		e.Query, strings.Join(e.Suggestions, ", "))
}

func (e *NotFoundError) Unwrap() error { return ErrNotFound }

// AmbiguousError は GoToTitle などタイトルベースの操作で同名ノードが
// 複数見つかった場合に返されるラップ型。Title は検索文字列、CandidateIDs は
// マッチしたノードの ID 一覧。errors.Is(err, ErrAmbiguous) で判定可能。
type AmbiguousError struct {
	Title        string
	CandidateIDs []NodeID
}

func (e *AmbiguousError) Error() string {
	ids := make([]string, len(e.CandidateIDs))
	for i, id := range e.CandidateIDs {
		ids[i] = fmt.Sprintf("%d", id)
	}
	return fmt.Sprintf("domain: ambiguous title %q (candidates: %s)",
		e.Title, strings.Join(ids, ", "))
}

func (e *AmbiguousError) Unwrap() error { return ErrAmbiguous }
