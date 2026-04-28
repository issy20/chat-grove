package domain

import (
	"strings"
	"time"
)

// Node は知識ツリーの構成要素。自身の属性（タイトル・要約・メモ・会話ログ）の
// 管理に責任を持つ。親子関係は ParentID と ChildrenIDs (NodeID) で表現し、
// ノード参照の解決は集約ルートである Session の責務とする。
//
// Node は package-private なコンストラクタ newNode 経由でのみ生成される。
// すべてのフィールドは非公開で、公開されているのは getter と編集メソッドのみ。
type Node struct {
	id          NodeID
	title       string
	summary     string
	memo        string
	messages    []Message
	parentID    NodeID
	childrenIDs []NodeID
	createdAt   time.Time
}

// newNode は Node を生成する package-private コンストラクタ。
// title が空または空白のみの場合は ErrInvalidTitle を返す。
// 保存される title は trim されず、入力をそのまま保持する（trim は表示層の責務）。
func newNode(id NodeID, parentID NodeID, title string, createdAt time.Time) (*Node, error) {
	if strings.TrimSpace(title) == "" {
		return nil, ErrInvalidTitle
	}
	return &Node{
		id:          id,
		title:       title,
		parentID:    parentID,
		createdAt:   createdAt,
		messages:    []Message{},
		childrenIDs: []NodeID{},
	}, nil
}

// ID はノードの一意識別子を返す。
func (n *Node) ID() NodeID { return n.id }

// Title はノードのタイトルを返す。
func (n *Node) Title() string { return n.title }

// Summary は AI が生成した要約を返す。未生成時は空文字列。
func (n *Node) Summary() string { return n.summary }

// Memo はユーザーが記述した自由メモを返す。
func (n *Node) Memo() string { return n.memo }

// Messages は会話ログのコピーを返す。返り値を変更しても Node の内部状態には
// 影響しない（破壊的変更防止）。
func (n *Node) Messages() []Message {
	out := make([]Message, len(n.messages))
	copy(out, n.messages)
	return out
}

// ParentID は親ノードの ID を返す。ルートノードの場合は 0 (nilParentID)。
func (n *Node) ParentID() NodeID { return n.parentID }

// ChildrenIDs は直接の子ノードの ID 一覧のコピーを返す。返り値を変更しても
// Node の内部状態には影響しない。
func (n *Node) ChildrenIDs() []NodeID {
	out := make([]NodeID, len(n.childrenIDs))
	copy(out, n.childrenIDs)
	return out
}

// CreatedAt はノードの作成時刻 (UTC) を返す。
func (n *Node) CreatedAt() time.Time { return n.createdAt }

// IsRoot はノードがルートノードかを返す（ParentID == 0）。
func (n *Node) IsRoot() bool { return n.parentID == nilParentID }

// Rename はノードのタイトルを変更する。
// newTitle が空または空白のみの場合は ErrInvalidTitle を返し、title を変更しない。
// 保存される文字列は trim されず、入力をそのまま保持する。
func (n *Node) Rename(newTitle string) error {
	if strings.TrimSpace(newTitle) == "" {
		return ErrInvalidTitle
	}
	n.title = newTitle
	return nil
}

// SetMemo はユーザーメモを上書きする。空文字列も許容（クリア用途）。
// バリデーションは行わない。
func (n *Node) SetMemo(text string) { n.memo = text }

// SetSummary は AI が生成した要約を上書きする。空文字列も許容。
// バリデーションは行わない。
func (n *Node) SetSummary(text string) { n.summary = text }

// AppendMessage は会話ターンを末尾に追加する。
// role が不正な場合は ErrInvalidRole を返し、messages を変更しない。
// バリデーションは NewMessage に委譲する。
func (n *Node) AppendMessage(role Role, content string) error {
	msg, err := NewMessage(role, content)
	if err != nil {
		return err
	}
	n.messages = append(n.messages, msg)
	return nil
}

// appendChild は childrenIDs の末尾に id を追加する package-private メソッド。
// Session のツリー構築操作 (Dive / Branch) からのみ呼び出される。
func (n *Node) appendChild(id NodeID) {
	n.childrenIDs = append(n.childrenIDs, id)
}

// removeChild は childrenIDs から id を取り除く package-private メソッド。
// 一致する id がない場合は何もしない。Session の削除操作からのみ呼び出される。
func (n *Node) removeChild(id NodeID) {
	for i, c := range n.childrenIDs {
		if c == id {
			n.childrenIDs = append(n.childrenIDs[:i], n.childrenIDs[i+1:]...)
			return
		}
	}
}

// setParent は parentID を更新する package-private メソッド。
// Session の繰り上げ削除操作からのみ呼び出される。
func (n *Node) setParent(id NodeID) {
	n.parentID = id
}
