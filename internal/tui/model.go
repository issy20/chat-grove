package tui

import (
	"context"
	"time"

	configpkg "github.com/issy20/chat-grove/internal/config"
	"github.com/issy20/chat-grove/internal/domain"
	"github.com/issy20/chat-grove/internal/persistence"
	"github.com/issy20/chat-grove/internal/provider"

	"github.com/charmbracelet/bubbles/textarea"
	"github.com/charmbracelet/bubbles/textinput"
	tea "github.com/charmbracelet/bubbletea"
)

// pendingState は進行中の非同期 cmd の dedup 用 token を保持する。
//
// Token=0 は idle。chat / save 各 1 個、summary はノード ID ごと。
// UserInput はチャット送信中の本文 (response 受信時に append)。
type pendingState struct {
	ChatToken     uint64
	UserInput     string
	SummaryTokens map[domain.NodeID]uint64
}

// flashMessage は chat ペイン下部に一時表示するメッセージ。
type flashMessage struct {
	Text  string
	Level flashLevel
	Until time.Time
}

// Model は TUI の単一状態源 (Bubble Tea 規約)。
type Model struct {
	// 不変依存 (Runner から注入)
	provider provider.Provider
	repo     persistence.Repository
	cfgMgr   *configpkg.Manager
	clock    func() time.Time
	idGen    domain.IDGenerator
	keymap   keymap

	// セッション状態
	session   *domain.Session
	sessionID string
	modelName string

	// UI 状態
	width, height int
	focus         focusPane
	mode          inputMode
	treeCursor    domain.NodeID
	chatScroll    int
	input         textinput.Model
	memoArea      textarea.Model

	// 進行中の状態
	pending      pendingState
	flash        flashMessage
	saveTokenSeq uint64

	// 削除対象 ID (modeDeleteConfirm/modeDeleteRecursiveConfirm 中の対象)
	pendingDeleteTarget domain.NodeID

	// ctx はキャンセル経路用 (parent から継承)
	ctx context.Context
}

// newModel は Model を構築する。Bubble Tea プログラム起動前に Runner.Run が呼ぶ。
func newModel(
	ctx context.Context,
	p provider.Provider,
	repo persistence.Repository,
	cfgMgr *configpkg.Manager,
	clock func() time.Time,
	idGen domain.IDGenerator,
	session *domain.Session,
	sessionID, modelName string,
) Model {
	in := textinput.New()
	in.Prompt = "> "
	in.Placeholder = "メッセージを入力..."
	in.Focus()

	memo := textarea.New()
	memo.Placeholder = "メモを入力..."

	return Model{
		provider:   p,
		repo:       repo,
		cfgMgr:     cfgMgr,
		clock:      clock,
		idGen:      idGen,
		keymap:     defaultKeymap(),
		session:    session,
		sessionID:  sessionID,
		modelName:  modelName,
		focus:      focusInput,
		mode:       modeNormal,
		treeCursor: session.Root().ID(),
		input:      in,
		memoArea:   memo,
		pending:    pendingState{SummaryTokens: map[domain.NodeID]uint64{}},
		ctx:        ctx,
	}
}

// Init は Bubble Tea のエントリ。textinput のカーソル点滅を開始するだけで、
// 初期 SaveSession 等は Runner.Run が起動前に同期で実行する設計。
func (m Model) Init() tea.Cmd {
	return textinput.Blink
}

