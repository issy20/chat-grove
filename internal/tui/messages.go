package tui

import (
	"github.com/issy20/chat-grove/internal/domain"
	"github.com/issy20/chat-grove/internal/provider"
)

// chatReplyMsg は chatCmd が成功したときに返す tea.Msg。
//
// Token は発行時の値と Update 受信時の Model.pending.ChatToken を比較し、
// 古い (キャンセル済みの) 応答を判別して破棄するのに使う。
type chatReplyMsg struct {
	Token uint64
	Resp  provider.ChatResponse
}

// chatErrorMsg は chatCmd が失敗 (HTTP エラー / ctx キャンセル等) したときに返す tea.Msg。
type chatErrorMsg struct {
	Token uint64
	Err   error
}

// summaryDoneMsg は summaryCmd が成功したときに返す tea.Msg。
//
// Target は要約を書き込むべきノード ID。Update は対象ノードの SetSummary を呼ぶ。
type summaryDoneMsg struct {
	Token  uint64
	Target domain.NodeID
	Text   string
}

// summaryErrorMsg は summaryCmd が失敗したときに返す tea.Msg。
type summaryErrorMsg struct {
	Token  uint64
	Target domain.NodeID
	Err    error
}

// saveDoneMsg は saveCmd が成功したときに返す tea.Msg。
//
// 成功は無音 (UI には何も表示しない)。Token は dedup 用。
type saveDoneMsg struct {
	Token uint64
}

// saveErrorMsg は saveCmd が失敗したときに返す tea.Msg。
type saveErrorMsg struct {
	Token uint64
	Err   error
}

// flashExpireMsg は flash メッセージの自動消去用 tea.Msg (tea.Tick から発行)。
type flashExpireMsg struct{}
