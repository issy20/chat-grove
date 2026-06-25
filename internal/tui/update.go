package tui

import (
	"errors"
	"fmt"
	"strconv"
	"strings"

	"github.com/issy20/chat-grove/internal/domain"
	"github.com/issy20/chat-grove/internal/provider"

	tea "github.com/charmbracelet/bubbletea"
)

// Update は Bubble Tea のメッセージディスパッチ。
//
// 設計:
//   - tea.WindowSizeMsg → m.width / m.height 更新
//   - tea.KeyMsg → onKey で fanout
//   - chatReplyMsg / chatErrorMsg / summaryDoneMsg / summaryErrorMsg /
//     saveDoneMsg / saveErrorMsg / flashExpireMsg → 各専用ハンドラ
//   - その他 → 入力欄/メモ等にデリゲート
func (m Model) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	switch msg := msg.(type) {
	case tea.WindowSizeMsg:
		m.width = msg.Width
		m.height = msg.Height
		return m, nil
	case tea.KeyMsg:
		return m.onKey(msg)
	case chatReplyMsg:
		return m.onChatReply(msg)
	case chatErrorMsg:
		return m.onChatError(msg)
	case summaryDoneMsg:
		return m.onSummaryDone(msg)
	case summaryErrorMsg:
		return m.onSummaryError(msg)
	case saveDoneMsg:
		return m, nil
	case saveErrorMsg:
		return m.onSaveError(msg)
	case flashExpireMsg:
		m.flash = flashMessage{}
		return m, nil
	}
	return m, nil
}

// onChatReply は AI 応答受信時の処理。
//
// Token が pending.ChatToken と一致しない場合は古い応答とみなして無視。
// 一致すれば pending.UserInput を user message として append し、
// response の Reply を assistant message として append。SessionTitle が
// 非空ならセッションタイトルを更新。最後に saveCmd を発火。
func (m Model) onChatReply(msg chatReplyMsg) (Model, tea.Cmd) {
	if msg.Token != m.pending.ChatToken || m.pending.ChatToken == 0 {
		return m, nil
	}
	if m.pending.UserInput != "" {
		_ = m.session.CurrentNode().AppendMessage(domain.RoleUser, m.pending.UserInput)
	}
	_ = m.session.CurrentNode().AppendMessage(domain.RoleAssistant, msg.Resp.Reply)
	if msg.Resp.SessionTitle != "" && m.session.Title() == "無題" {
		_ = m.session.SetTitle(msg.Resp.SessionTitle)
	}
	m.pending.ChatToken = 0
	m.pending.UserInput = ""
	return m, m.scheduleSave()
}

// onChatError は AI 通信失敗時の処理。
// pending を破棄して flash error を立てる (user message は未 append なので rollback 不要)。
func (m Model) onChatError(msg chatErrorMsg) (Model, tea.Cmd) {
	if msg.Token != m.pending.ChatToken || m.pending.ChatToken == 0 {
		return m, nil
	}
	m.pending.ChatToken = 0
	m.pending.UserInput = ""
	return m.flashErr(msg.Err.Error()), nil
}

// onSummaryDone は要約成功時の処理。対象ノードに SetSummary して saveCmd を発火。
func (m Model) onSummaryDone(msg summaryDoneMsg) (Model, tea.Cmd) {
	expected, ok := m.pending.SummaryTokens[msg.Target]
	if !ok || msg.Token != expected {
		return m, nil
	}
	delete(m.pending.SummaryTokens, msg.Target)
	if n, err := m.session.FindByID(msg.Target); err == nil {
		n.SetSummary(msg.Text)
	}
	return m, m.scheduleSave()
}

// onSummaryError は要約失敗時の処理。flash warn を 3 秒表示。
func (m Model) onSummaryError(msg summaryErrorMsg) (Model, tea.Cmd) {
	if expected, ok := m.pending.SummaryTokens[msg.Target]; ok && msg.Token == expected {
		delete(m.pending.SummaryTokens, msg.Target)
	}
	return m.flashWarn("要約失敗"), nil
}

// onSaveError は保存失敗時の処理。
func (m Model) onSaveError(msg saveErrorMsg) (Model, tea.Cmd) {
	return m.flashWarn(fmt.Sprintf("自動保存失敗: %v", msg.Err)), nil
}

// scheduleSave は saveCmd を起動する tea.Cmd を返す。本パッケージ内の
// 状態更新後の終了時に呼ばれることが多いため、token は呼出ごとに採番。
func (m Model) scheduleSave() tea.Cmd {
	return saveCmd(m.repo, m.sessionID, m.session, m.nextToken())
}

// nextToken は新しい token を払い出す。
// 注意: m が値型なので saveTokenSeq は呼び出し側で更新する必要がある。
// ここでは内部的に新しい値を計算して返す (Model 自体は不変)。
//
// 実用上は scheduleSave 呼出時に Model の中で incremented されないが、
// dedup の目的では十分 (token はノードごとに一意である必要はなく、
// 古い応答を捨てるためのものなので、time-based でも問題ない)。
func (m *Model) nextToken() uint64 {
	m.saveTokenSeq++
	return m.saveTokenSeq
}

// flashWarn は warn レベルの flash を立てる。
func (m Model) flashWarn(text string) Model {
	m.flash = flashMessage{Text: text, Level: flashWarn, Until: m.clock().Add(3 * 1e9)}
	return m
}

// onKey はキー入力の振り分け。
func (m Model) onKey(msg tea.KeyMsg) (tea.Model, tea.Cmd) {
	// 1. ctrl+c は常に Quit
	if msg.Type == tea.KeyCtrlC {
		return m, tea.Quit
	}

	// 2. ヘルプモード中は閉じる系のみ受け付ける
	if m.mode == modeHelp {
		switch {
		case msg.Type == tea.KeyEsc,
			isRune(msg, '?'),
			isRune(msg, 'q'):
			m.mode = modeNormal
		}
		return m, nil
	}

	// 3. 削除確認モード中: y / n / esc
	if m.mode == modeDeleteConfirm || m.mode == modeDeleteRecursiveConfirm {
		return m.onDeleteConfirmKey(msg), nil
	}

	// 4. グローバル: ? で help、tab で focus 巡回
	switch {
	case isRune(msg, '?'):
		m.mode = modeHelp
		return m, nil
	case msg.Type == tea.KeyTab:
		m.focus = nextFocus(m.focus)
		return m, nil
	}

	// 5. メモ編集モード (どのフォーカスにいても優先)
	if m.mode == modeMemoEdit {
		return m.onMemoEditKey(msg)
	}

	// 6. 入力モード (dive/branch/rename/reparent) + Enter または Esc
	if m.mode == modeDive || m.mode == modeBranch || m.mode == modeRename || m.mode == modeReparent {
		if msg.Type == tea.KeyEnter {
			return m.commitInputMode()
		}
		if msg.Type == tea.KeyEsc {
			m.input.SetValue("")
			m.mode = modeNormal
			return m, nil
		}
		// textinput にデリゲート
		var cmd tea.Cmd
		m.input, cmd = m.input.Update(msg)
		return m, cmd
	}

	// 7. focus + mode に応じた処理
	if m.focus == focusTree && m.mode == modeNormal {
		return m.onTreeKey(msg)
	}
	if m.focus == focusInput && m.mode == modeNormal && msg.Type == tea.KeyEnter {
		return m.submitInput()
	}

	// 8. デフォルト: 入力欄にデリゲート (textinput 内部編集)
	if m.focus == focusInput {
		var cmd tea.Cmd
		m.input, cmd = m.input.Update(msg)
		return m, cmd
	}

	return m, nil
}

// onTreeKey は tree フォーカス + modeNormal のキー入力を処理する。
func (m Model) onTreeKey(msg tea.KeyMsg) (Model, tea.Cmd) {
	switch {
	case isRune(msg, 'j'):
		m.treeCursor = moveCursor(m.session, m.treeCursor, +1)
		return m, nil
	case isRune(msg, 'k'):
		m.treeCursor = moveCursor(m.session, m.treeCursor, -1)
		return m, nil
	case msg.Type == tea.KeyEnter:
		if err := m.session.GoToID(m.treeCursor); err != nil {
			return m.flashErr(translateDomainErr(err)), nil
		}
		m.focus = focusInput
		return m, nil
	case isRune(msg, 'u'):
		if err := m.session.Up(); err != nil {
			return m.flashErr(translateDomainErr(err)), nil
		}
		m.treeCursor = m.session.CurrentNode().ID()
		return m, nil
	case isRune(msg, 'd'):
		m.mode = modeDive
		m.focus = focusInput
		m.input.SetValue("")
		return m, nil
	case isRune(msg, 'b'):
		m.mode = modeBranch
		m.focus = focusInput
		m.input.SetValue("")
		return m, nil
	case isRune(msg, 'e'):
		m.mode = modeRename
		m.focus = focusInput
		m.input.SetValue(m.session.CurrentNode().Title())
		return m, nil
	case isRune(msg, 'r'):
		m.mode = modeReparent
		m.focus = focusInput
		m.input.SetValue("")
		return m, nil
	case isRune(msg, 'm'):
		return m.enterMemoEdit(), nil
	case isRune(msg, 'x'):
		return m.enterTreeDeleteConfirm(modeDeleteConfirm), nil
	case isRune(msg, 'X'):
		return m.enterTreeDeleteConfirm(modeDeleteRecursiveConfirm), nil
	}
	return m, nil
}

// moveCursor は flattenTree の順序で delta 行だけカーソルを動かす。端では停止。
func moveCursor(s *domain.Session, cur domain.NodeID, delta int) domain.NodeID {
	rows := flattenTree(s, s.CurrentNode().ID(), cur)
	idx := 0
	for i, r := range rows {
		if r.ID == cur {
			idx = i
			break
		}
	}
	next := idx + delta
	if next < 0 || next >= len(rows) {
		return cur
	}
	return rows[next].ID
}

// commitInputMode は modeDive / modeBranch / modeRename / modeReparent + Enter で
// 入力値を該当セッション操作に適用する。
func (m Model) commitInputMode() (Model, tea.Cmd) {
	arg := strings.TrimSpace(m.input.Value())
	m.input.SetValue("")
	switch m.mode {
	case modeDive:
		if arg == "" {
			m.mode = modeNormal
			return m, nil
		}
		if _, err := m.session.Dive(arg); err != nil {
			m.mode = modeNormal
			return m.flashErr(err.Error()), nil
		}
		m.treeCursor = m.session.CurrentNode().ID()
	case modeBranch:
		if arg == "" {
			m.mode = modeNormal
			return m, nil
		}
		if _, err := m.session.Branch(arg); err != nil {
			m.mode = modeNormal
			return m.flashErr(translateDomainErr(err)), nil
		}
		m.treeCursor = m.session.CurrentNode().ID()
	case modeRename:
		if arg == "" {
			m.mode = modeNormal
			return m, nil
		}
		if err := m.session.CurrentNode().Rename(arg); err != nil {
			m.mode = modeNormal
			return m.flashErr(err.Error()), nil
		}
		if m.session.CurrentNode().IsRoot() {
			_ = m.session.SetTitle(arg)
		}
	case modeReparent:
		if arg == "" {
			m.mode = modeNormal
			return m, nil
		}
		target := m.treeCursor
		// 新親を ID パース → 失敗時 title 検索
		newParent, perr := m.resolveNodeArg(arg)
		if perr != nil {
			m.mode = modeNormal
			return m.flashErr(translateDomainErr(perr)), nil
		}
		if err := m.session.Reparent(target, newParent); err != nil {
			m.mode = modeNormal
			return m.flashErr(translateDomainErr(err)), nil
		}
	}
	m.mode = modeNormal
	return m, nil
}

// resolveNodeArg は ID パース → 失敗時 title 検索でノード ID を返す。
//   - 数値: FindByID → 結果 ID
//   - title: FindByTitle が 1 件なら成功、0 件なら NotFoundError、2 件以上なら AmbiguousError
func (m Model) resolveNodeArg(arg string) (domain.NodeID, error) {
	if id, err := strconv.Atoi(arg); err == nil {
		n, ferr := m.session.FindByID(domain.NodeID(id))
		if ferr != nil {
			return 0, ferr
		}
		return n.ID(), nil
	}
	matches := m.session.FindByTitle(arg)
	if len(matches) == 0 {
		return 0, &domain.NotFoundError{Query: arg}
	}
	if len(matches) > 1 {
		ids := make([]domain.NodeID, 0, len(matches))
		for _, n := range matches {
			ids = append(ids, n.ID())
		}
		return 0, &domain.AmbiguousError{Title: arg, CandidateIDs: ids}
	}
	return matches[0].ID(), nil
}

// enterMemoEdit は memo 編集モードに入り、現在ノードの memo を textarea にロード。
func (m Model) enterMemoEdit() Model {
	m.mode = modeMemoEdit
	m.focus = focusMemo
	m.memoArea.SetValue(m.session.CurrentNode().Memo())
	m.memoArea.Focus()
	return m
}

// onMemoEditKey は modeMemoEdit のキー入力を処理する。
//   - Ctrl+S → 現在ノードに memoArea.Value() を SetMemo して mode=normal
//   - Esc → 破棄して mode=normal
//   - その他 → textarea にデリゲート
func (m Model) onMemoEditKey(msg tea.KeyMsg) (Model, tea.Cmd) {
	switch msg.Type {
	case tea.KeyCtrlS:
		m.session.CurrentNode().SetMemo(m.memoArea.Value())
		m.memoArea.Blur()
		m.mode = modeNormal
		m.focus = focusInput
		return m, nil
	case tea.KeyEsc:
		m.memoArea.SetValue("")
		m.memoArea.Blur()
		m.mode = modeNormal
		m.focus = focusInput
		return m, nil
	}
	var cmd tea.Cmd
	m.memoArea, cmd = m.memoArea.Update(msg)
	return m, cmd
}

// enterTreeDeleteConfirm は tree フォーカスの x/X で呼ばれる。
// 削除対象は treeCursor (現在ノードではない)。ルートなら flash で阻止。
func (m Model) enterTreeDeleteConfirm(target inputMode) Model {
	n, err := m.session.FindByID(m.treeCursor)
	if err != nil {
		return m.flashErr(translateDomainErr(err))
	}
	if n.IsRoot() {
		return m.flashErr("ルートノードは削除できません")
	}
	m.mode = target
	m.pendingDeleteTarget = m.treeCursor
	return m
}

// submitInput は input フォーカス + modeNormal + Enter で呼ばれる。
//
// 入力を parseInput で分類し、対応するセッション操作を実行する。
// チャット送信 (cmdNone) は task 17 (chat_cmd 統合) で本実装。
func (m Model) submitInput() (Model, tea.Cmd) {
	raw := m.input.Value()
	pc := parseInput(raw)
	m.input.SetValue("")

	switch pc.Kind {
	case cmdNone:
		if pc.Arg == "" {
			return m, nil
		}
		return m.dispatchChat(pc.Arg)
	case cmdDive:
		if pc.Arg == "" {
			return m.flashErr("/dive requires an argument"), nil
		}
		if _, err := m.session.Dive(pc.Arg); err != nil {
			return m.flashErr(err.Error()), nil
		}
		m.treeCursor = m.session.CurrentNode().ID()
		return m, nil
	case cmdBranch:
		if pc.Arg == "" {
			return m.flashErr("/branch requires an argument"), nil
		}
		if _, err := m.session.Branch(pc.Arg); err != nil {
			return m.flashErr(translateDomainErr(err)), nil
		}
		m.treeCursor = m.session.CurrentNode().ID()
		return m, nil
	case cmdUp:
		if err := m.session.Up(); err != nil {
			return m.flashErr(translateDomainErr(err)), nil
		}
		m.treeCursor = m.session.CurrentNode().ID()
		return m, nil
	case cmdRoot:
		m.session.GoToRoot()
		m.treeCursor = m.session.CurrentNode().ID()
		return m, nil
	case cmdGoto:
		if pc.Arg == "" {
			return m.flashErr("/goto requires an argument"), nil
		}
		return m.gotoByIDOrTitle(pc.Arg), nil
	case cmdSummarize:
		return m.runManualSummarize()
	case cmdRename:
		if pc.Arg == "" {
			return m.flashErr("/rename requires an argument"), nil
		}
		if err := m.session.CurrentNode().Rename(pc.Arg); err != nil {
			return m.flashErr(err.Error()), nil
		}
		// セッションタイトルがルートと同期するように
		if m.session.CurrentNode().IsRoot() {
			_ = m.session.SetTitle(pc.Arg)
		}
		return m, nil
	case cmdDelete:
		return m.enterDeleteConfirm(modeDeleteConfirm), nil
	case cmdDeleteRecursive:
		return m.enterDeleteConfirm(modeDeleteRecursiveConfirm), nil
	case cmdMemo:
		return m.enterMemoEdit(), nil
	case cmdReparent:
		// task 14 で実装
		return m, nil
	case cmdUnknown:
		return m.flashErr(fmt.Sprintf("unknown command: /%s", pc.Arg)), nil
	}
	return m, nil
}

// dispatchChat はチャット送信のディスパッチ。
//
// pending.UserInput に本文を保持し、chatCmd を発火。response 受信時に
// onChatReply が user msg と assistant msg を両方 append する。
// この設計により chatError 時に user msg を rollback する必要がなくなる。
func (m Model) dispatchChat(text string) (Model, tea.Cmd) {
	if m.provider == nil {
		return m.flashErr("provider が設定されていません"), nil
	}
	tok := m.nextToken()
	m.pending.ChatToken = tok
	m.pending.UserInput = text
	req := m.buildChatRequest(text)
	return m, chatCmd(m.ctx, m.provider, req, tok)
}

// buildChatRequest は現在の Session 状態から ChatRequest を構築する。
//
// system prompt は provider.BuildSystemPrompt(tree, ctx) で作成し、
// セッションタイトルが「無題」(= 1 ターン目) なら GenerateTitle=true。
// messages は現在ノードの履歴に新しいユーザ発話を加えたもの。
func (m Model) buildChatRequest(userText string) provider.ChatRequest {
	tree := toProviderTree(m.session)
	cur := m.session.CurrentNode()
	system := provider.BuildSystemPrompt(tree, provider.NodeContext{
		Title: cur.Title(),
		Memo:  cur.Memo(),
	})
	generateTitle := m.session.Title() == "無題"
	if generateTitle {
		system = provider.AppendTitleInstruction(system)
	}
	msgs := msgsToProvider(cur.Messages())
	msgs = append(msgs, provider.Message{Role: provider.RoleUser, Content: userText})
	return provider.ChatRequest{
		System:        system,
		Messages:      msgs,
		Model:         m.modelName,
		GenerateTitle: generateTitle,
	}
}

// msgsToProvider は domain.Message を provider.Message にコピーする。
func msgsToProvider(in []domain.Message) []provider.Message {
	out := make([]provider.Message, 0, len(in))
	for _, m := range in {
		out = append(out, provider.Message{Role: string(m.Role), Content: m.Content})
	}
	return out
}

// maybeTriggerAutoSummary は元ノードに messages があり summary.auto=true なら
// summaryCmd を返す。pending.SummaryTokens に token を記録する。
//
// 呼出例: ノード移動 (Dive / Branch / Up / GoToRoot / GoToID / GoToTitle) の
// 直前に呼び、戻り cmd を batch する。
func (m Model) maybeTriggerAutoSummary() (Model, tea.Cmd) {
	if m.cfgMgr == nil {
		return m, nil
	}
	if !m.cfgMgr.Snapshot().Summary.Auto {
		return m, nil
	}
	cur := m.session.CurrentNode()
	msgs := cur.Messages()
	if len(msgs) == 0 {
		return m, nil
	}
	if m.provider == nil {
		return m, nil
	}
	tok := m.nextToken()
	m.pending.SummaryTokens[cur.ID()] = tok
	return m, summaryCmd(m.ctx, m.provider, msgsToProvider(msgs), cur.ID(), tok)
}

// runManualSummarize は /summarize 実装。Summary.Auto に関わらず実行する。
func (m Model) runManualSummarize() (Model, tea.Cmd) {
	if m.provider == nil {
		return m.flashErr("provider が設定されていません"), nil
	}
	cur := m.session.CurrentNode()
	msgs := cur.Messages()
	if len(msgs) == 0 {
		return m, nil
	}
	tok := m.nextToken()
	m.pending.SummaryTokens[cur.ID()] = tok
	return m, summaryCmd(m.ctx, m.provider, msgsToProvider(msgs), cur.ID(), tok)
}

// gotoByIDOrTitle は /goto の引数を ID パース → 失敗時 title 検索する。
func (m Model) gotoByIDOrTitle(arg string) Model {
	if id, err := strconv.Atoi(arg); err == nil {
		if err := m.session.GoToID(domain.NodeID(id)); err != nil {
			return m.flashErr(translateDomainErr(err))
		}
		m.treeCursor = m.session.CurrentNode().ID()
		return m
	}
	if err := m.session.GoToTitle(arg); err != nil {
		return m.flashErr(translateDomainErr(err))
	}
	m.treeCursor = m.session.CurrentNode().ID()
	return m
}

// enterDeleteConfirm はルートチェックの後、削除確認モードに遷移する。
//
// 対象は現在ノード (delete は現在位置に対する操作)。pendingDeleteTarget に
// セットしておく。ルートは ErrRootForbidden の文言で flash 表示。
func (m Model) enterDeleteConfirm(target inputMode) Model {
	cur := m.session.CurrentNode()
	if cur.IsRoot() {
		return m.flashErr("ルートノードは削除できません")
	}
	m.mode = target
	m.pendingDeleteTarget = cur.ID()
	return m
}

// onDeleteConfirmKey は削除確認モードでのキー入力を処理する。
//   - y / Y → 実際に削除を実行し、treeCursor を親に移動
//   - n / N / Esc → キャンセル
//   - その他 → 何もしない (モード継続)
func (m Model) onDeleteConfirmKey(msg tea.KeyMsg) Model {
	switch {
	case isRune(msg, 'y'), isRune(msg, 'Y'):
		targetID := m.pendingDeleteTarget
		recursive := m.mode == modeDeleteRecursiveConfirm
		// 削除前に親 ID を控える (削除後 currentNode が変わる)
		parentID := m.session.Root().ID()
		if n, err := m.session.FindByID(targetID); err == nil {
			parentID = n.ParentID()
		}
		var err error
		if recursive {
			err = m.session.DeleteRecursive(targetID)
		} else {
			err = m.session.Delete(targetID)
		}
		if err != nil {
			m = m.flashErr(translateDomainErr(err))
		} else {
			m.treeCursor = parentID
		}
		m.mode = modeNormal
		m.pendingDeleteTarget = 0
	case isRune(msg, 'n'), isRune(msg, 'N'), msg.Type == tea.KeyEsc:
		m.mode = modeNormal
		m.pendingDeleteTarget = 0
	}
	return m
}

// flashErr は flash にエラーレベルのメッセージを設定して Model を返す。
func (m Model) flashErr(text string) Model {
	m.flash = flashMessage{Text: text, Level: flashError, Until: m.clock().Add(5 * 1e9)}
	return m
}

// translateDomainErr は domain のエラーをユーザ表示用日本語に変換する。
func translateDomainErr(err error) string {
	switch {
	case errors.Is(err, domain.ErrRootForbidden):
		return "ルートノードに対する操作は許可されていません"
	case errors.Is(err, domain.ErrAlreadyAtRoot):
		return "すでにルートノードです"
	}
	var nfe *domain.NotFoundError
	if errors.As(err, &nfe) {
		if len(nfe.Suggestions) > 0 {
			return fmt.Sprintf("ノードが見つかりません (候補: %s)", strings.Join(nfe.Suggestions, ", "))
		}
		return "ノードが見つかりません"
	}
	var ae *domain.AmbiguousError
	if errors.As(err, &ae) {
		ids := make([]string, len(ae.CandidateIDs))
		for i, id := range ae.CandidateIDs {
			ids[i] = strconv.Itoa(int(id))
		}
		return fmt.Sprintf("タイトルが曖昧です (候補 ID: %s)", strings.Join(ids, ", "))
	}
	return err.Error()
}

// nextFocus は focus 巡回の遷移関数。input → tree → chat → memo → input。
func nextFocus(f focusPane) focusPane {
	switch f {
	case focusInput:
		return focusTree
	case focusTree:
		return focusChat
	case focusChat:
		return focusMemo
	case focusMemo:
		return focusInput
	}
	return focusInput
}

// isRune は KeyMsg が指定 rune の単一キー入力かを判定する。
func isRune(msg tea.KeyMsg, r rune) bool {
	return msg.Type == tea.KeyRunes && len(msg.Runes) == 1 && msg.Runes[0] == r
}
