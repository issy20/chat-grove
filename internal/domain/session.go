package domain

import "strconv"

// Session は知識ツリーの集約ルート。全ノードを所有し、ID 一意性・親子双方向
// 整合性・現在ノード位置を管理する。すべての公開操作はこの集約を経由して
// 行う。
type Session struct {
	title     string
	rootID    NodeID
	currentID NodeID
	nodes     map[NodeID]*Node
	cfg       sessionConfig
}

// NewSession は新しいセッションを生成する。ルートノードを1つ自動生成し、
// 現在ノードをルートに設定する。Title は rootTitle で初期化され、ルート
// ノードのタイトルと常に同期する。
//
// rootTitle が空または空白のみの場合は ErrInvalidTitle を返す。
// Functional Options で Clock / IDGenerator を差し替え可能。
func NewSession(rootTitle string, opts ...Option) (*Session, error) {
	cfg := defaultConfig()
	for _, opt := range opts {
		opt(&cfg)
	}

	rootID := cfg.idGen()
	root, err := newNode(rootID, nilParentID, rootTitle, cfg.clock())
	if err != nil {
		return nil, err
	}

	return &Session{
		title:     rootTitle,
		rootID:    rootID,
		currentID: rootID,
		nodes:     map[NodeID]*Node{rootID: root},
		cfg:       cfg,
	}, nil
}

// Title はセッションのタイトル（ルートノードのタイトルと同期）を返す。
func (s *Session) Title() string { return s.title }

// SetTitle はセッションのタイトルとルートノードのタイトルを同時に更新する。
// 空または空白のみの場合は ErrInvalidTitle を返し、両者を変更しない（アトミック）。
func (s *Session) SetTitle(newTitle string) error {
	root := s.nodes[s.rootID]
	if err := root.Rename(newTitle); err != nil {
		return err
	}
	s.title = newTitle
	return nil
}

// Root はルートノードを返す。
func (s *Session) Root() *Node { return s.nodes[s.rootID] }

// CurrentNode は現在位置のノードを返す。
func (s *Session) CurrentNode() *Node { return s.nodes[s.currentID] }

// Dive は現在ノードを親とする新しい子ノードを生成し、現在ノードを子に更新する。
// title が空または空白のみの場合は ErrInvalidTitle を返し、ツリー・現在ノードを
// 変更しない（アトミック）。
func (s *Session) Dive(title string) (*Node, error) {
	return s.addNode(s.currentID, title)
}

// Branch は現在ノードと同じ親を持つ兄弟ノードを生成し、現在ノードを兄弟に
// 更新する。ルート上で呼び出すと ErrRootForbidden を返し、ツリー・現在ノードを
// 変更しない（ルートに兄弟は作れない）。
//
// title が空または空白のみの場合は ErrInvalidTitle を返す。
func (s *Session) Branch(title string) (*Node, error) {
	current := s.nodes[s.currentID]
	if current.IsRoot() {
		return nil, ErrRootForbidden
	}
	return s.addNode(current.ParentID(), title)
}

// Up は現在ノードを親に移動する。ルート上で呼び出すと ErrAlreadyAtRoot を
// 返し、現在ノードを変更しない。
func (s *Session) Up() error {
	current := s.nodes[s.currentID]
	if current.IsRoot() {
		return ErrAlreadyAtRoot
	}
	s.currentID = current.ParentID()
	return nil
}

// GoToRoot は現在ノードをルートに移動する。すでにルートに居る場合も冪等に動作する
// （エラーなし）。
func (s *Session) GoToRoot() {
	s.currentID = s.rootID
}

// GoToID は ID 厳密一致で現在ノードを移動する。タイトル検索は一切行わない。
// 未発見時は &NotFoundError{} を返し、現在ノードを変更しない。
func (s *Session) GoToID(id NodeID) error {
	if _, err := s.FindByID(id); err != nil {
		return err
	}
	s.currentID = id
	return nil
}

// GoToTitle はタイトル完全一致で現在ノードを移動する。
//   - 一致1件: 移動成功
//   - 一致0件: &NotFoundError{Query: title, Suggestions: 候補3件以内}
//   - 一致2件以上: &AmbiguousError{Title: title, CandidateIDs: マッチした全ID}
//
// 大文字小文字・前後空白は区別する（部分一致なし）。失敗時は現在ノードを
// 変更しない。
func (s *Session) GoToTitle(title string) error {
	matches := s.FindByTitle(title)
	switch len(matches) {
	case 1:
		s.currentID = matches[0].ID()
		return nil
	case 0:
		return &NotFoundError{Query: title, Suggestions: s.titleSuggestions(3)}
	default:
		ids := make([]NodeID, len(matches))
		for i, n := range matches {
			ids[i] = n.ID()
		}
		return &AmbiguousError{Title: title, CandidateIDs: ids}
	}
}

// titleSuggestions は最大 max 件のノードタイトルを返す（NotFoundError.Suggestions
// 用）。現状の実装は単純に nodes マップから先頭 max 件を抽出する。将来的に
// Levenshtein 距離などで「近いタイトル」を返すよう差し替え可能。
func (s *Session) titleSuggestions(max int) []string {
	out := make([]string, 0, max)
	for _, n := range s.nodes {
		if len(out) >= max {
			break
		}
		out = append(out, n.Title())
	}
	return out
}

// Walk はルートから深さ優先（pre-order）で全ノードに visit を適用する。
// visit が non-nil なエラーを返したら即座にエラーを伝播し、以降の visit は
// 呼び出さない。
//
// 内部実装は明示的なスタック（slice）でループ処理し、再帰スタックを使わない。
func (s *Session) Walk(visit func(n *Node) error) error {
	stack := []NodeID{s.rootID}
	for len(stack) > 0 {
		// pop
		top := stack[len(stack)-1]
		stack = stack[:len(stack)-1]

		n := s.nodes[top]
		if err := visit(n); err != nil {
			return err
		}

		// 子を逆順で push し、最左の子が次に pop されるようにする
		children := n.childrenIDs
		for i := len(children) - 1; i >= 0; i-- {
			stack = append(stack, children[i])
		}
	}
	return nil
}

// Children は対象ノードの直接の子ノード一覧を childrenIDs の順序通り返す。
// 対象が存在しない場合は &NotFoundError{} を返す。葉ノードに対しては空スライス
// （nil ではない）を返し、エラーは出さない。
func (s *Session) Children(id NodeID) ([]*Node, error) {
	n, err := s.FindByID(id)
	if err != nil {
		return nil, err
	}
	out := make([]*Node, 0, len(n.childrenIDs))
	for _, childID := range n.childrenIDs {
		out = append(out, s.nodes[childID])
	}
	return out, nil
}

// Path はルートから対象ノードまでの祖先列をルート順で返す（ルートを含み、
// 対象ノードを末尾とする）。対象が存在しない場合は &NotFoundError{} を返す。
//
// 内部実装はループ（再帰なし）で親ポインタを辿り、最後に reverse する。
func (s *Session) Path(id NodeID) ([]*Node, error) {
	n, err := s.FindByID(id)
	if err != nil {
		return nil, err
	}
	reversed := []*Node{n}
	for !n.IsRoot() {
		n = s.nodes[n.ParentID()]
		reversed = append(reversed, n)
	}
	// reverse in place
	for i, j := 0, len(reversed)-1; i < j; i, j = i+1, j-1 {
		reversed[i], reversed[j] = reversed[j], reversed[i]
	}
	return reversed, nil
}

// DeleteRecursive は対象ノードとその全子孫を削除する。
//   - 対象がルート: ErrRootForbidden を返し、ツリー不変
//   - 対象が未発見: &NotFoundError{} を返す
//   - currentID が削除サブツリー内なら、サブツリーの親（削除されない最も近い祖先）
//     に移動する
//
// 子孫収集はループ（BFS）で行い再帰スタックを使わない。事前に削除対象 ID 集合を
// 確定してから一括削除するため、状態変更フェーズではエラーを返さない。
func (s *Session) DeleteRecursive(id NodeID) error {
	target, err := s.FindByID(id)
	if err != nil {
		return err
	}
	if target.IsRoot() {
		return ErrRootForbidden
	}

	// BFS で削除対象 ID 集合を収集
	toDelete := map[NodeID]bool{target.ID(): true}
	queue := []NodeID{target.ID()}
	for len(queue) > 0 {
		current := queue[0]
		queue = queue[1:]
		for _, childID := range s.nodes[current].ChildrenIDs() {
			if !toDelete[childID] {
				toDelete[childID] = true
				queue = append(queue, childID)
			}
		}
	}

	// 状態変更フェーズ
	parent := s.nodes[target.ParentID()]
	parent.removeChild(target.ID())
	for delID := range toDelete {
		delete(s.nodes, delID)
	}
	if toDelete[s.currentID] {
		s.currentID = parent.ID()
	}
	return nil
}

// Delete は対象ノードを削除し、子があれば親に繰り上げる。
//   - 対象がルート: ErrRootForbidden を返し、ツリー不変
//   - 対象が未発見: &NotFoundError{} を返す
//   - 対象が子なし: 親の childrenIDs から除外、対象を nodes から削除
//   - 対象が子あり: 子の parentID を「対象の親」に書き換え、親の childrenIDs から
//     対象を除外しつつ末尾に子IDを追加、対象を nodes から削除
//
// currentID が対象ID なら親に移動する。事前バリデーション → 状態変更の2段構成。
func (s *Session) Delete(id NodeID) error {
	target, err := s.FindByID(id)
	if err != nil {
		return err
	}
	if target.IsRoot() {
		return ErrRootForbidden
	}

	parent := s.nodes[target.ParentID()]
	childrenToPromote := target.ChildrenIDs()

	// 状態変更フェーズ（ここから先はエラーを返さない）
	parent.removeChild(target.ID())
	for _, childID := range childrenToPromote {
		s.nodes[childID].setParent(parent.ID())
		parent.appendChild(childID)
	}
	delete(s.nodes, target.ID())

	if s.currentID == target.ID() {
		s.currentID = parent.ID()
	}
	return nil
}

// Reparent は target ノードの親を newParent に変更する。
//
// 失敗ケース (Session を変更しない):
//   - target または newParent が未発見: NotFoundError
//   - target がルート: ErrRootForbidden
//   - target == newParent: ErrInvalidReparent (自分自身は親にできない)
//   - newParent が target の子孫: ErrInvalidReparent (サイクル発生)
//
// 成功時: 旧親の childrenIDs から target を除外し、newParent の childrenIDs
// 末尾に target を追加。target.parentID を newParent に更新。
func (s *Session) Reparent(target, newParent NodeID) error {
	t, err := s.FindByID(target)
	if err != nil {
		return err
	}
	np, err := s.FindByID(newParent)
	if err != nil {
		return err
	}
	if t.IsRoot() {
		return ErrRootForbidden
	}
	if target == newParent {
		return ErrInvalidReparent
	}
	if t.ParentID() == newParent {
		// 既に新親の子: no-op
		return nil
	}
	// newParent が target の子孫だと循環
	if s.isDescendant(target, newParent) {
		return ErrInvalidReparent
	}

	oldParent := s.nodes[t.ParentID()]
	oldParent.removeChild(target)
	np.appendChild(target)
	t.setParent(newParent)
	return nil
}

// isDescendant は candidate が ancestor の子孫 (含・自身) かを判定する。
func (s *Session) isDescendant(ancestor, candidate NodeID) bool {
	if ancestor == candidate {
		return true
	}
	queue := []NodeID{ancestor}
	for len(queue) > 0 {
		head := queue[0]
		queue = queue[1:]
		n, ok := s.nodes[head]
		if !ok {
			continue
		}
		for _, c := range n.ChildrenIDs() {
			if c == candidate {
				return true
			}
			queue = append(queue, c)
		}
	}
	return false
}

// addNode は parentID を親として title の新しいノードを生成し、現在ノードを
// 新ノードに更新する。Dive / Branch から共通利用される内部ヘルパー。
//
// 呼び出し側は parentID が s.nodes に存在することを保証する責務がある
// （Dive は currentID、Branch は currentID の親 ID を渡す。いずれも双方向
// 整合性により常に存在する）。事前バリデーション（newNode 段階）で失敗した
// 場合は Session 状態を変更しない（アトミック）。
func (s *Session) addNode(parentID NodeID, title string) (*Node, error) {
	parent := s.nodes[parentID]
	id := s.cfg.idGen()
	child, err := newNode(id, parent.ID(), title, s.cfg.clock())
	if err != nil {
		return nil, err
	}

	s.nodes[id] = child
	parent.appendChild(id)
	s.currentID = id
	return child, nil
}

// FindByID は ID 厳密一致でノードを返す。未発見時は &NotFoundError{} を返す
// （errors.Is で ErrNotFound 判定可能）。
func (s *Session) FindByID(id NodeID) (*Node, error) {
	n, ok := s.nodes[id]
	if !ok {
		return nil, &NotFoundError{Query: idQuery(id)}
	}
	return n, nil
}

// FindByTitle はタイトルが完全一致するノードのリストを返す。一致なしは空スライス
// （nil ではない）を返し、エラーは返さない。複数一致もそのまま返す。
func (s *Session) FindByTitle(title string) []*Node {
	out := make([]*Node, 0)
	for _, n := range s.nodes {
		if n.title == title {
			out = append(out, n)
		}
	}
	return out
}

// idQuery は NotFoundError.Query 用の "id=N" 形式の文字列を生成する。
func idQuery(id NodeID) string {
	return "id=" + strconv.Itoa(int(id))
}
