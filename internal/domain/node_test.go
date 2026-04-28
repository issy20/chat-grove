package domain

import (
	"errors"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

var fixedTime = time.Date(2026, 1, 1, 0, 0, 0, 0, time.UTC)

func TestNewNode_Success(t *testing.T) {
	n, err := newNode(1, nilParentID, "root", fixedTime)

	require.NoError(t, err)
	assert.Equal(t, NodeID(1), n.ID())
	assert.Equal(t, NodeID(0), n.ParentID())
	assert.Equal(t, "root", n.Title())
	assert.Equal(t, "", n.Summary())
	assert.Equal(t, "", n.Memo())
	assert.Equal(t, fixedTime, n.CreatedAt())
	assert.NotNil(t, n.Messages(), "Messages() must not be nil")
	assert.Empty(t, n.Messages())
	assert.NotNil(t, n.ChildrenIDs(), "ChildrenIDs() must not be nil")
	assert.Empty(t, n.ChildrenIDs())
}

func TestNewNode_InvalidTitle(t *testing.T) {
	cases := []struct {
		name  string
		title string
	}{
		{"empty string", ""},
		{"single space", " "},
		{"multiple spaces", "   "},
		{"tab and newline", "\t\n"},
		{"mixed whitespace", " \t \n "},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			n, err := newNode(1, nilParentID, tc.title, fixedTime)
			require.Error(t, err)
			assert.Nil(t, n)
			assert.True(t, errors.Is(err, ErrInvalidTitle),
				"error should wrap ErrInvalidTitle, got: %v", err)
		})
	}
}

func TestNewNode_TitlePreservedAsIs(t *testing.T) {
	// 表示層の責務として trim はしない（要件確認）
	n, err := newNode(1, nilParentID, "  has padding  ", fixedTime)
	require.NoError(t, err)
	assert.Equal(t, "  has padding  ", n.Title())
}

func TestNode_IsRoot(t *testing.T) {
	root, err := newNode(1, nilParentID, "root", fixedTime)
	require.NoError(t, err)
	child, err := newNode(2, NodeID(1), "child", fixedTime)
	require.NoError(t, err)

	assert.True(t, root.IsRoot())
	assert.False(t, child.IsRoot())
}

func TestNode_MessagesReturnsCopy(t *testing.T) {
	n, err := newNode(1, nilParentID, "root", fixedTime)
	require.NoError(t, err)

	// 内部状態に直接 Message を仕込む（テスト内なので非公開フィールドにアクセス可能）
	n.messages = []Message{{Role: RoleUser, Content: "original"}}

	got := n.Messages()
	require.Len(t, got, 1)

	// 戻り値を変更
	got[0] = Message{Role: RoleAssistant, Content: "tampered"}
	got = append(got, Message{Role: RoleUser, Content: "added"})

	// 元の Node は変わっていないこと
	assert.Equal(t, "original", n.messages[0].Content,
		"mutating returned slice should not affect Node's internal state")
	assert.Len(t, n.messages, 1, "appending to returned slice should not grow Node's internal slice")
}

func TestNode_ChildrenIDsReturnsCopy(t *testing.T) {
	n, err := newNode(1, nilParentID, "root", fixedTime)
	require.NoError(t, err)

	n.childrenIDs = []NodeID{2, 3, 4}

	got := n.ChildrenIDs()
	require.Equal(t, []NodeID{2, 3, 4}, got)

	got[0] = 99
	got = append(got, 100)

	assert.Equal(t, []NodeID{2, 3, 4}, n.childrenIDs,
		"mutating returned slice should not affect Node's internal childrenIDs")
}

func TestNode_Rename_Success(t *testing.T) {
	n, err := newNode(1, nilParentID, "old", fixedTime)
	require.NoError(t, err)

	err = n.Rename("new")
	require.NoError(t, err)
	assert.Equal(t, "new", n.Title())
}

func TestNode_Rename_PreservesValueAsIs(t *testing.T) {
	n, err := newNode(1, nilParentID, "old", fixedTime)
	require.NoError(t, err)

	err = n.Rename("  trimmed  ")
	require.NoError(t, err)
	assert.Equal(t, "  trimmed  ", n.Title(), "Rename should not trim the saved value")
}

func TestNode_Rename_InvalidTitle(t *testing.T) {
	cases := []struct {
		name     string
		newTitle string
	}{
		{"empty", ""},
		{"single space", " "},
		{"multiple whitespace", " \t\n "},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			n, err := newNode(1, nilParentID, "original", fixedTime)
			require.NoError(t, err)

			err = n.Rename(tc.newTitle)
			require.Error(t, err)
			assert.True(t, errors.Is(err, ErrInvalidTitle),
				"error should wrap ErrInvalidTitle, got: %v", err)
			assert.Equal(t, "original", n.Title(), "title must remain unchanged on error")
		})
	}
}

func TestNode_SetMemo(t *testing.T) {
	cases := []struct {
		name string
		text string
	}{
		{"plain text", "優先"},
		{"empty clears", ""},
		{"multiline", "line1\nline2"},
		{"unicode", "日本語🎌"},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			n, err := newNode(1, nilParentID, "root", fixedTime)
			require.NoError(t, err)
			n.memo = "before"

			n.SetMemo(tc.text)

			assert.Equal(t, tc.text, n.Memo())
		})
	}
}

func TestNode_SetSummary(t *testing.T) {
	cases := []struct {
		name string
		text string
	}{
		{"plain text", "要約"},
		{"empty clears", ""},
		{"multiline", "line1\nline2"},
		{"unicode", "日本語🎌"},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			n, err := newNode(1, nilParentID, "root", fixedTime)
			require.NoError(t, err)
			n.summary = "before"

			n.SetSummary(tc.text)

			assert.Equal(t, tc.text, n.Summary())
		})
	}
}

func TestNode_AppendMessage_Success(t *testing.T) {
	n, err := newNode(1, nilParentID, "root", fixedTime)
	require.NoError(t, err)

	require.NoError(t, n.AppendMessage(RoleUser, "hi"))
	require.NoError(t, n.AppendMessage(RoleAssistant, "hello"))

	got := n.Messages()
	require.Len(t, got, 2)
	assert.Equal(t, Message{Role: RoleUser, Content: "hi"}, got[0])
	assert.Equal(t, Message{Role: RoleAssistant, Content: "hello"}, got[1])
}

func TestNode_AppendMessage_EmptyContentAllowed(t *testing.T) {
	n, err := newNode(1, nilParentID, "root", fixedTime)
	require.NoError(t, err)

	err = n.AppendMessage(RoleUser, "")
	require.NoError(t, err)
	assert.Len(t, n.Messages(), 1)
	assert.Equal(t, "", n.Messages()[0].Content)
}

func TestNode_AppendMessage_InvalidRole(t *testing.T) {
	cases := []struct {
		name string
		role Role
	}{
		{"empty", Role("")},
		{"system", Role("system")},
		{"capitalized", Role("User")},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			n, err := newNode(1, nilParentID, "root", fixedTime)
			require.NoError(t, err)
			n.messages = []Message{{Role: RoleUser, Content: "existing"}}

			err = n.AppendMessage(tc.role, "x")
			require.Error(t, err)
			assert.True(t, errors.Is(err, ErrInvalidRole),
				"error should wrap ErrInvalidRole, got: %v", err)
			assert.Len(t, n.messages, 1, "messages must remain unchanged on error")
			assert.Equal(t, "existing", n.messages[0].Content)
		})
	}
}

func TestNode_AppendMessage_PreservesOrder(t *testing.T) {
	n, err := newNode(1, nilParentID, "root", fixedTime)
	require.NoError(t, err)

	const total = 100
	for i := 0; i < total; i++ {
		role := RoleUser
		if i%2 == 1 {
			role = RoleAssistant
		}
		require.NoError(t, n.AppendMessage(role, "msg"))
	}

	got := n.Messages()
	require.Len(t, got, total)
	for i, m := range got {
		expectedRole := RoleUser
		if i%2 == 1 {
			expectedRole = RoleAssistant
		}
		assert.Equal(t, expectedRole, m.Role, "order broken at index %d", i)
	}
}

func TestNode_GettersCoverAllFields(t *testing.T) {
	// 9個のgetter (ID/Title/Summary/Memo/Messages/ParentID/ChildrenIDs/CreatedAt/IsRoot) が
	// 期待通りに値を返すことをまとめて確認
	n, err := newNode(7, NodeID(3), "学習", fixedTime)
	require.NoError(t, err)
	n.summary = "要約テキスト"
	n.memo = "メモテキスト"

	assert.Equal(t, NodeID(7), n.ID())
	assert.Equal(t, "学習", n.Title())
	assert.Equal(t, "要約テキスト", n.Summary())
	assert.Equal(t, "メモテキスト", n.Memo())
	assert.Equal(t, NodeID(3), n.ParentID())
	assert.Equal(t, fixedTime, n.CreatedAt())
	assert.False(t, n.IsRoot())
	assert.Empty(t, n.Messages())
	assert.Empty(t, n.ChildrenIDs())
}
