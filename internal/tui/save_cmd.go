package tui

import (
	"github.com/issy20/chat-grove/internal/domain"
	"github.com/issy20/chat-grove/internal/persistence"

	tea "github.com/charmbracelet/bubbletea"
)

// saveCmd は repo.SaveSession を非同期で実行する tea.Cmd を返す。
//
// snapshot は呼び出し時点の Session ポインタ。本 TUI は単一 goroutine から
// Update が走り、Update 中のみ Session を mutate するため、deep copy しなくても
// 安全 (cmd 実行中は Update は次のメッセージを待っており Session は不変)。
//
// 結果は saveDoneMsg / saveErrorMsg として Update に届く。token は dedup 用。
func saveCmd(repo persistence.Repository, sessionID string, snapshot *domain.Session, token uint64) tea.Cmd {
	return func() tea.Msg {
		if err := repo.SaveSession(sessionID, snapshot); err != nil {
			return saveErrorMsg{Token: token, Err: err}
		}
		return saveDoneMsg{Token: token}
	}
}
