package tui

import (
	"context"

	"github.com/issy20/chat-grove/internal/domain"
	"github.com/issy20/chat-grove/internal/provider"

	tea "github.com/charmbracelet/bubbletea"
)

// summaryCmd は provider.Summarize を非同期で実行する tea.Cmd を返す。
//
// 戻り値の tea.Cmd を Bubble Tea が呼ぶと別 goroutine で Summarize が実行され、
// 結果は summaryDoneMsg / summaryErrorMsg として Update に届く。
//
// target は要約を書き込むべきノード ID。Update は対象ノードに SetSummary を呼ぶ。
// token は dedup 用。
func summaryCmd(ctx context.Context, p provider.Provider, msgs []provider.Message, target domain.NodeID, token uint64) tea.Cmd {
	return func() tea.Msg {
		text, err := provider.Summarize(ctx, p, msgs)
		if err != nil {
			return summaryErrorMsg{Token: token, Target: target, Err: err}
		}
		return summaryDoneMsg{Token: token, Target: target, Text: text}
	}
}
