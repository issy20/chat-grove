package persistence

import (
	"time"

	"github.com/issy20/chat-grove/internal/domain"
)

// docVersion は session.json / node_*.json のスキーマバージョン。
// 互換性のないスキーマ変更が必要になったらインクリメントする。
const docVersion = 1

// sessionDoc は session.json の JSON 表現。
type sessionDoc struct {
	Version   int       `json:"version"`
	ID        string    `json:"id"`
	Title     string    `json:"title"`
	RootID    int       `json:"rootId"`
	CurrentID int       `json:"currentId"`
	CreatedAt time.Time `json:"createdAt"`
	UpdatedAt time.Time `json:"updatedAt"`
}

// nodeDoc は node_<NodeID>.json の JSON 表現。
type nodeDoc struct {
	Version     int          `json:"version"`
	ID          int          `json:"id"`
	Title       string       `json:"title"`
	Summary     string       `json:"summary,omitempty"`
	Memo        string       `json:"memo,omitempty"`
	Messages    []messageDoc `json:"messages,omitempty"`
	ParentID    int          `json:"parentId"`
	ChildrenIDs []int        `json:"childrenIds,omitempty"`
	CreatedAt   time.Time    `json:"createdAt"`
}

// messageDoc は会話ターンの JSON 表現。
type messageDoc struct {
	Role    string `json:"role"`
	Content string `json:"content"`
}

// toSessionDoc は domain.Session を sessionDoc に変換する。
// id / createdAt / updatedAt は呼び出し側 (Repository) が決定する。
func toSessionDoc(s *domain.Session, id string, createdAt, updatedAt time.Time) sessionDoc {
	return sessionDoc{
		Version:   docVersion,
		ID:        id,
		Title:     s.Title(),
		RootID:    int(s.Root().ID()),
		CurrentID: int(s.CurrentNode().ID()),
		CreatedAt: createdAt,
		UpdatedAt: updatedAt,
	}
}

// toNodeDoc は domain.Node を nodeDoc に変換する。
func toNodeDoc(n *domain.Node) nodeDoc {
	msgs := n.Messages()
	mdocs := make([]messageDoc, len(msgs))
	for i, m := range msgs {
		mdocs[i] = messageDoc{Role: string(m.Role), Content: m.Content}
	}
	childIDs := n.ChildrenIDs()
	cids := make([]int, len(childIDs))
	for i, id := range childIDs {
		cids[i] = int(id)
	}
	return nodeDoc{
		Version:     docVersion,
		ID:          int(n.ID()),
		Title:       n.Title(),
		Summary:     n.Summary(),
		Memo:        n.Memo(),
		Messages:    mdocs,
		ParentID:    int(n.ParentID()),
		ChildrenIDs: cids,
		CreatedAt:   n.CreatedAt(),
	}
}

// fromMessageDoc は messageDoc を domain.Message に変換する。
// Role が不正なら domain.NewMessage 経由で domain.ErrInvalidRole を返す。
func fromMessageDoc(md messageDoc) (domain.Message, error) {
	return domain.NewMessage(domain.Role(md.Role), md.Content)
}

// fromNodeDoc は nodeDoc を domain.NodeSnapshot に変換する。
// メッセージのいずれかが不正な role を持つ場合はエラーを返す。
func fromNodeDoc(nd nodeDoc) (domain.NodeSnapshot, error) {
	msgs := make([]domain.Message, len(nd.Messages))
	for i, md := range nd.Messages {
		m, err := fromMessageDoc(md)
		if err != nil {
			return domain.NodeSnapshot{}, err
		}
		msgs[i] = m
	}
	cids := make([]domain.NodeID, len(nd.ChildrenIDs))
	for i, id := range nd.ChildrenIDs {
		cids[i] = domain.NodeID(id)
	}
	return domain.NodeSnapshot{
		ID:          domain.NodeID(nd.ID),
		Title:       nd.Title,
		Summary:     nd.Summary,
		Memo:        nd.Memo,
		Messages:    msgs,
		ParentID:    domain.NodeID(nd.ParentID),
		ChildrenIDs: cids,
		CreatedAt:   nd.CreatedAt,
	}, nil
}

// fromSessionDoc は sessionDoc と先に変換済みの NodeSnapshot 群を組み合わせて
// domain.SessionSnapshot を作る。Restore に渡す素材となる。
func fromSessionDoc(sd sessionDoc, snaps []domain.NodeSnapshot) domain.SessionSnapshot {
	return domain.SessionSnapshot{
		Title:     sd.Title,
		RootID:    domain.NodeID(sd.RootID),
		CurrentID: domain.NodeID(sd.CurrentID),
		Nodes:     snaps,
	}
}
