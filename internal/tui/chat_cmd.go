package tui

import (
	"context"

	"github.com/issy20/chat-grove/internal/provider"

	tea "github.com/charmbracelet/bubbletea"
)

// chatCmd は provider.Chat を非同期で実行する tea.Cmd を返す。
//
// 戻り値の tea.Cmd を Bubble Tea が呼ぶと別 goroutine で p.Chat(ctx, req) が
// 実行され、結果は chatReplyMsg / chatErrorMsg として Update に届く。
//
// token は dedup 用: Update は受信時に Model.pending.ChatToken と比較し、
// キャンセル後の遅延応答を破棄する。
func chatCmd(ctx context.Context, p provider.Provider, req provider.ChatRequest, token uint64) tea.Cmd {
	return func() tea.Msg {
		resp, err := p.Chat(ctx, req)
		if err != nil {
			return chatErrorMsg{Token: token, Err: err}
		}
		return chatReplyMsg{Token: token, Resp: resp}
	}
}
