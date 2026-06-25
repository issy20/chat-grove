package persistence

import (
	"encoding/json"
	"errors"
	"strings"
	"testing"
	"time"

	"github.com/issy20/chat-grove/internal/domain"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

var dtoTime = time.Date(2026, 5, 5, 10, 0, 0, 0, time.UTC)

func TestToNodeDoc_BasicFields(t *testing.T) {
	s, err := domain.NewSession("root",
		domain.WithClock(func() time.Time { return dtoTime }),
		domain.WithIDGenerator(makeSeq()),
	)
	require.NoError(t, err)

	nd := toNodeDoc(s.Root())
	assert.Equal(t, 1, nd.Version)
	assert.Equal(t, 1, nd.ID)
	assert.Equal(t, "root", nd.Title)
	assert.Equal(t, 0, nd.ParentID)
	assert.Empty(t, nd.Messages)
	assert.Empty(t, nd.ChildrenIDs)
	assert.Equal(t, dtoTime, nd.CreatedAt)
}

func TestToSessionDoc_BasicFields(t *testing.T) {
	s, err := domain.NewSession("title",
		domain.WithClock(func() time.Time { return dtoTime }),
		domain.WithIDGenerator(makeSeq()),
	)
	require.NoError(t, err)

	created := dtoTime
	updated := dtoTime.Add(time.Hour)
	sd := toSessionDoc(s, "2026-05-05_abcd1234", created, updated)

	assert.Equal(t, 1, sd.Version)
	assert.Equal(t, "2026-05-05_abcd1234", sd.ID)
	assert.Equal(t, "title", sd.Title)
	assert.Equal(t, 1, sd.RootID)
	assert.Equal(t, 1, sd.CurrentID)
	assert.Equal(t, created, sd.CreatedAt)
	assert.Equal(t, updated, sd.UpdatedAt)
}

func TestNodeDoc_JSONOmitEmpty(t *testing.T) {
	// 空 messages / 空 childrenIDs は省略され、parentId=0 は省略されない
	s, err := domain.NewSession("root",
		domain.WithClock(func() time.Time { return dtoTime }),
		domain.WithIDGenerator(makeSeq()),
	)
	require.NoError(t, err)

	nd := toNodeDoc(s.Root())
	data, err := json.Marshal(nd)
	require.NoError(t, err)

	str := string(data)
	assert.Contains(t, str, `"parentId":0`, "parentId must always be serialized")
	assert.NotContains(t, str, `"messages"`, "empty messages should be omitted")
	assert.NotContains(t, str, `"childrenIds"`, "empty childrenIds should be omitted")
	assert.NotContains(t, str, `"summary"`, "empty summary should be omitted")
	assert.NotContains(t, str, `"memo"`, "empty memo should be omitted")
}

func TestNodeDoc_JSONIncludesPopulatedFields(t *testing.T) {
	s, err := domain.NewSession("root",
		domain.WithClock(func() time.Time { return dtoTime }),
		domain.WithIDGenerator(makeSeq()),
	)
	require.NoError(t, err)
	s.Root().SetSummary("S")
	s.Root().SetMemo("M")
	require.NoError(t, s.Root().AppendMessage(domain.RoleUser, "hi"))
	_, err = s.Dive("child")
	require.NoError(t, err)

	nd := toNodeDoc(s.Root())
	data, err := json.Marshal(nd)
	require.NoError(t, err)

	str := string(data)
	assert.Contains(t, str, `"summary":"S"`)
	assert.Contains(t, str, `"memo":"M"`)
	assert.Contains(t, str, `"messages"`)
	assert.Contains(t, str, `"childrenIds"`)
}

func TestFromMessageDoc_Valid(t *testing.T) {
	md := messageDoc{Role: "user", Content: "hello"}
	got, err := fromMessageDoc(md)
	require.NoError(t, err)
	assert.Equal(t, domain.RoleUser, got.Role)
	assert.Equal(t, "hello", got.Content)
}

func TestFromMessageDoc_InvalidRole(t *testing.T) {
	md := messageDoc{Role: "invalid", Content: "x"}
	_, err := fromMessageDoc(md)
	require.Error(t, err)
	assert.True(t, errors.Is(err, domain.ErrInvalidRole))
}

func TestFromNodeDoc_FullFields(t *testing.T) {
	nd := nodeDoc{
		Version:     1,
		ID:          5,
		Title:       "n",
		Summary:     "s",
		Memo:        "m",
		Messages:    []messageDoc{{Role: "user", Content: "u"}, {Role: "assistant", Content: "a"}},
		ParentID:    3,
		ChildrenIDs: []int{6, 7},
		CreatedAt:   dtoTime,
	}
	snap, err := fromNodeDoc(nd)
	require.NoError(t, err)

	assert.Equal(t, domain.NodeID(5), snap.ID)
	assert.Equal(t, "n", snap.Title)
	assert.Equal(t, "s", snap.Summary)
	assert.Equal(t, "m", snap.Memo)
	require.Len(t, snap.Messages, 2)
	assert.Equal(t, domain.RoleUser, snap.Messages[0].Role)
	assert.Equal(t, domain.RoleAssistant, snap.Messages[1].Role)
	assert.Equal(t, domain.NodeID(3), snap.ParentID)
	assert.Equal(t, []domain.NodeID{6, 7}, snap.ChildrenIDs)
	assert.Equal(t, dtoTime, snap.CreatedAt)
}

func TestFromNodeDoc_PropagatesMessageError(t *testing.T) {
	nd := nodeDoc{
		ID:       1,
		Title:    "n",
		Messages: []messageDoc{{Role: "broken", Content: "x"}},
	}
	_, err := fromNodeDoc(nd)
	require.Error(t, err)
	assert.True(t, errors.Is(err, domain.ErrInvalidRole))
}

func TestFromSessionDoc_BuildsSnapshot(t *testing.T) {
	sd := sessionDoc{
		Version:   1,
		ID:        "abc",
		Title:     "T",
		RootID:    1,
		CurrentID: 2,
		CreatedAt: dtoTime,
		UpdatedAt: dtoTime,
	}
	snaps := []domain.NodeSnapshot{
		{ID: 1, Title: "root"},
		{ID: 2, Title: "c", ParentID: 1},
	}
	got := fromSessionDoc(sd, snaps)
	assert.Equal(t, "T", got.Title)
	assert.Equal(t, domain.NodeID(1), got.RootID)
	assert.Equal(t, domain.NodeID(2), got.CurrentID)
	assert.Equal(t, snaps, got.Nodes)
}

func TestRoundTrip_FullSession(t *testing.T) {
	// 元の Session を構築 → DTO 化 → JSON → デコード → Restore → 元と等価
	original, err := domain.NewSession("Round Trip",
		domain.WithClock(func() time.Time { return dtoTime }),
		domain.WithIDGenerator(makeSeq()),
	)
	require.NoError(t, err)
	original.Root().SetMemo("memo!")
	require.NoError(t, original.Root().AppendMessage(domain.RoleUser, "hi"))
	require.NoError(t, original.Root().AppendMessage(domain.RoleAssistant, "hello"))
	_, err = original.Dive("child1")
	require.NoError(t, err)
	original.GoToRoot()
	_, err = original.Dive("child2")
	require.NoError(t, err)

	// DTO 化
	sd := toSessionDoc(original, "id-1", dtoTime, dtoTime)
	nodeJSONs := make([][]byte, 0)
	require.NoError(t, original.Walk(func(n *domain.Node) error {
		nd := toNodeDoc(n)
		b, err := json.Marshal(nd)
		require.NoError(t, err)
		nodeJSONs = append(nodeJSONs, b)
		return nil
	}))
	sdBytes, err := json.Marshal(sd)
	require.NoError(t, err)

	// JSON → デコード
	var sdRestored sessionDoc
	require.NoError(t, json.Unmarshal(sdBytes, &sdRestored))
	snaps := make([]domain.NodeSnapshot, 0, len(nodeJSONs))
	for _, b := range nodeJSONs {
		var nd nodeDoc
		require.NoError(t, json.Unmarshal(b, &nd))
		snap, err := fromNodeDoc(nd)
		require.NoError(t, err)
		snaps = append(snaps, snap)
	}

	restored, err := domain.Restore(fromSessionDoc(sdRestored, snaps))
	require.NoError(t, err)

	// 等価性
	assert.Equal(t, original.Title(), restored.Title())
	assert.Equal(t, original.Root().Title(), restored.Root().Title())
	assert.Equal(t, original.Root().Memo(), restored.Root().Memo())
	assert.Equal(t, original.CurrentNode().ID(), restored.CurrentNode().ID())
	assert.Equal(t, len(original.Root().Messages()), len(restored.Root().Messages()))
	assert.Equal(t, original.Root().ChildrenIDs(), restored.Root().ChildrenIDs())
}

func TestNodeDoc_JSONFieldOrder(t *testing.T) {
	// json.Marshal の決定性: 構造体の宣言順がシリアライズ順になる
	nd := nodeDoc{
		Version: 1, ID: 1, Title: "t", ParentID: 0, CreatedAt: dtoTime,
	}
	data, err := json.Marshal(nd)
	require.NoError(t, err)
	str := string(data)
	// version は id より前
	assert.Less(t, strings.Index(str, `"version"`), strings.Index(str, `"id"`))
	// id は title より前
	assert.Less(t, strings.Index(str, `"id"`), strings.Index(str, `"title"`))
}

// makeSeq は連番 NodeID を返す IDGenerator (テスト用)。
func makeSeq() func() domain.NodeID {
	var c domain.NodeID
	return func() domain.NodeID {
		c++
		return c
	}
}
