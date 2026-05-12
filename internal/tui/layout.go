package tui

import "errors"

const (
	minTerminalWidth  = 80
	minTerminalHeight = 24
	// 左カラムの幅比率 (パーセント)。右カラムは 100 - leftRatio。
	leftRatio = 38
	// 左カラムの上下分割比率 (tree:memo, chat:input)。tree/chat の取り分。
	topRatio = 70
)

// errTooSmall は端末サイズが minTerminalWidth x minTerminalHeight 未満の場合に
// computeLayout が返す sentinel エラー。
var errTooSmall = errors.New("tui: terminal is too small")

// rect はペインの矩形領域。
type rect struct {
	X, Y, Width, Height int
}

// paneSizes は computeLayout の戻り値。各ペインの矩形を保持する。
type paneSizes struct {
	Tree  rect
	Memo  rect
	Chat  rect
	Input rect
}

// computeLayout は端末幅・高さから各ペインの矩形を計算する pure 関数。
//
// レイアウト:
//
//	+------------------------------------------------------+
//	| Title bar (Y=0, H=1)                                  |
//	+----------- left col ----------+------ right col ------+
//	| Tree   (Y=1, H=innerH*70%)    | Chat   (...)          |
//	+-------------------------------+-----------------------+
//	| Memo   (Y=1+treeH, H=残り)    | Input  (...)          |
//	+------------------------------------------------------+
//	| Status bar (Y=height-1, H=1)                          |
//	+------------------------------------------------------+
//
// 端末が minTerminalWidth x minTerminalHeight 未満なら errTooSmall を返す。
func computeLayout(width, height int) (paneSizes, error) {
	if width < minTerminalWidth || height < minTerminalHeight {
		return paneSizes{}, errTooSmall
	}
	leftW := width * leftRatio / 100
	rightW := width - leftW
	innerH := height - 2 // 上下のタイトル/ステータスバー
	treeH := innerH * topRatio / 100
	memoH := innerH - treeH
	chatH := innerH * topRatio / 100
	inputH := innerH - chatH
	return paneSizes{
		Tree:  rect{X: 0, Y: 1, Width: leftW, Height: treeH},
		Memo:  rect{X: 0, Y: 1 + treeH, Width: leftW, Height: memoH},
		Chat:  rect{X: leftW, Y: 1, Width: rightW, Height: chatH},
		Input: rect{X: leftW, Y: 1 + chatH, Width: rightW, Height: inputH},
	}, nil
}
