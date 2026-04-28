package domain

// NodeID はセッション内でノードを一意に識別する整数 ID。
//
// 0 は「親なし」を示す sentinel として予約されており、ルートノードの ParentID
// として使われる。1 以上の値が有効なノード ID として採番される。
type NodeID int

// nilParentID はルートノードの親を示す sentinel 値。
const nilParentID NodeID = 0
