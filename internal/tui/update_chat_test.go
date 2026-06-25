package tui

import (
	"context"
	"errors"
	"testing"

	configpkg "github.com/issy20/chat-grove/internal/config"
	"github.com/issy20/chat-grove/internal/domain"
	persistencefs "github.com/issy20/chat-grove/internal/persistence/fs"
	"github.com/issy20/chat-grove/internal/provider"

	tea "github.com/charmbracelet/bubbletea"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// makeChatTestModel は provider 付きの Model を返す (chat フローテスト用)。
func makeChatTestModel(t *testing.T, p provider.Provider) Model {
	t.Helper()
	mgr := newTestConfigManager(t)
	repo := newTestRepo(t)
	s := newDeterministicSession(t, "無題")
	return newModel(context.Background(), p, repo, mgr, makeTestModel(t).clock, nil, s, "sess", "")
}

func TestUpdate_ChatSend_DispatchesChatCmd(t *testing.T) {
	p := &providerStub{reply: provider.ChatResponse{Reply: "ok"}}
	m := makeChatTestModel(t, p)

	m, cmd := submitInput(t, m, "hello")
	require.NotNil(t, cmd, "chat 送信時は cmd が返る")
	assert.Equal(t, "", m.input.Value())
	assert.NotZero(t, m.pending.ChatToken)
	assert.Equal(t, "hello", m.pending.UserInput)
}

func TestUpdate_ChatReply_AppendsAssistant(t *testing.T) {
	p := &providerStub{reply: provider.ChatResponse{Reply: "world"}}
	m := makeChatTestModel(t, p)
	m, _ = submitInput(t, m, "hello")
	tok := m.pending.ChatToken

	m, _ = updateModel(t, m, chatReplyMsg{Token: tok, Resp: provider.ChatResponse{Reply: "world"}})

	msgs := m.session.CurrentNode().Messages()
	require.Len(t, msgs, 2)
	assert.Equal(t, "hello", msgs[0].Content)
	assert.Equal(t, "world", msgs[1].Content)
	assert.Zero(t, m.pending.ChatToken)
}

func TestUpdate_ChatReply_FirstTurn_SetsSessionTitle(t *testing.T) {
	p := &providerStub{}
	m := makeChatTestModel(t, p)
	m, _ = submitInput(t, m, "ML 学びたい")
	tok := m.pending.ChatToken

	m, _ = updateModel(t, m, chatReplyMsg{
		Token: tok,
		Resp:  provider.ChatResponse{Reply: "...", SessionTitle: "機械学習"},
	})
	assert.Equal(t, "機械学習", m.session.Title())
}

func TestUpdate_ChatReply_StaleTokenIgnored(t *testing.T) {
	p := &providerStub{}
	m := makeChatTestModel(t, p)
	m, _ = submitInput(t, m, "hello")
	tok := m.pending.ChatToken

	// 古い (token=999) は無視される
	m, _ = updateModel(t, m, chatReplyMsg{Token: 999, Resp: provider.ChatResponse{Reply: "stale"}})
	assert.Equal(t, 0, len(m.session.CurrentNode().Messages()))
	assert.Equal(t, tok, m.pending.ChatToken, "pending は維持される")
}

func TestUpdate_ChatError_ResetsPending(t *testing.T) {
	p := &providerStub{}
	m := makeChatTestModel(t, p)
	m, _ = submitInput(t, m, "hello")
	tok := m.pending.ChatToken

	m, _ = updateModel(t, m, chatErrorMsg{Token: tok, Err: errors.New("network")})
	assert.Zero(t, m.pending.ChatToken)
	assert.Equal(t, "", m.pending.UserInput)
	assert.Equal(t, flashError, m.flash.Level)
	assert.Len(t, m.session.CurrentNode().Messages(), 0, "user msg は append されていない")
}

func TestUpdate_AutoSummary_TriggeredOnNodeMove_WhenAutoTrue(t *testing.T) {
	// Summary.Auto=true (default) で provider 付き
	p := &providerStub{reply: provider.ChatResponse{Reply: "要約"}}
	mgr, err := configpkg.New(
		configpkg.WithBaseDir("/v"),
		configpkg.WithFS(persistencefs.NewMem()),
	)
	require.NoError(t, err)
	repo := newTestRepo(t)
	s := newDeterministicSession(t, "Root")
	// 元ノードに messages を append
	_ = s.CurrentNode().AppendMessage(domain.RoleUser, "hello")
	_ = s.CurrentNode().AppendMessage(domain.RoleAssistant, "hi")

	m := newModel(context.Background(), p, repo, mgr, makeTestModel(t).clock, nil, s, "sess", "")

	// /dive 直前に maybeTriggerAutoSummary が動くことを確認
	m2, cmd := m.maybeTriggerAutoSummary()
	require.NotNil(t, cmd, "messages があれば cmd が返る")
	require.Contains(t, m2.pending.SummaryTokens, s.Root().ID())
}

func TestUpdate_AutoSummary_NotTriggeredWhenAutoFalse(t *testing.T) {
	p := &providerStub{}
	mgr, err := configpkg.New(
		configpkg.WithBaseDir("/v"),
		configpkg.WithFS(persistencefs.NewMem()),
	)
	require.NoError(t, err)
	require.NoError(t, mgr.SetSummaryAuto(false))

	repo := newTestRepo(t)
	s := newDeterministicSession(t, "Root")
	_ = s.CurrentNode().AppendMessage(domain.RoleUser, "hi")

	m := newModel(context.Background(), p, repo, mgr, makeTestModel(t).clock, nil, s, "sess", "")
	_, cmd := m.maybeTriggerAutoSummary()
	assert.Nil(t, cmd)
}

func TestUpdate_AutoSummary_NotTriggeredWhenNoMessages(t *testing.T) {
	p := &providerStub{}
	mgr := newTestConfigManager(t)
	repo := newTestRepo(t)
	s := newDeterministicSession(t, "Root")
	m := newModel(context.Background(), p, repo, mgr, makeTestModel(t).clock, nil, s, "sess", "")
	_, cmd := m.maybeTriggerAutoSummary()
	assert.Nil(t, cmd)
}

func TestUpdate_ManualSummarize_TriggeredRegardlessOfAuto(t *testing.T) {
	p := &providerStub{}
	mgr, err := configpkg.New(
		configpkg.WithBaseDir("/v"),
		configpkg.WithFS(persistencefs.NewMem()),
	)
	require.NoError(t, err)
	require.NoError(t, mgr.SetSummaryAuto(false))

	repo := newTestRepo(t)
	s := newDeterministicSession(t, "Root")
	_ = s.CurrentNode().AppendMessage(domain.RoleUser, "hi")
	m := newModel(context.Background(), p, repo, mgr, makeTestModel(t).clock, nil, s, "sess", "")

	// /summarize 経由
	m.input.SetValue("/summarize")
	_, cmd := updateModel(t, m, tea.KeyMsg{Type: tea.KeyEnter})
	assert.NotNil(t, cmd)
}

func TestUpdate_SummaryDone_SetsSummary(t *testing.T) {
	p := &providerStub{}
	mgr := newTestConfigManager(t)
	repo := newTestRepo(t)
	s := newDeterministicSession(t, "Root")
	rootID := s.Root().ID()

	m := newModel(context.Background(), p, repo, mgr, makeTestModel(t).clock, nil, s, "sess", "")
	// pending token を仕込んでおく (本来は maybeTriggerAutoSummary がセット)
	m.pending.SummaryTokens[rootID] = 42

	m, _ = updateModel(t, m, summaryDoneMsg{Token: 42, Target: rootID, Text: "ルート要約"})
	assert.Equal(t, "ルート要約", m.session.Root().Summary())
	assert.NotContains(t, m.pending.SummaryTokens, rootID)
}

func TestUpdate_SummaryError_FlashWarn(t *testing.T) {
	m := makeChatTestModel(t, &providerStub{})
	rootID := m.session.Root().ID()
	m.pending.SummaryTokens[rootID] = 5
	m, _ = updateModel(t, m, summaryErrorMsg{Token: 5, Target: rootID, Err: errors.New("boom")})
	assert.Equal(t, flashWarn, m.flash.Level)
	assert.Contains(t, m.flash.Text, "要約失敗")
}

func TestUpdate_SaveError_FlashWarn(t *testing.T) {
	m := makeChatTestModel(t, &providerStub{})
	m, _ = updateModel(t, m, saveErrorMsg{Token: 1, Err: errors.New("disk full")})
	assert.Equal(t, flashWarn, m.flash.Level)
	assert.Contains(t, m.flash.Text, "自動保存失敗")
}

func TestUpdate_FlashExpire_ClearsFlash(t *testing.T) {
	m := makeChatTestModel(t, &providerStub{})
	m = m.flashWarn("dummy")
	require.NotEmpty(t, m.flash.Text)
	m, _ = updateModel(t, m, flashExpireMsg{})
	assert.Empty(t, m.flash.Text)
	assert.Equal(t, flashNone, m.flash.Level)
}
