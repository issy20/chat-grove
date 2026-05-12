package tui

import "github.com/charmbracelet/bubbles/key"

// keymap は TUI 全体のキーバインド集約。
// View のヘルプ表示も同じ keymap を参照することで DRY を保つ。
type keymap struct {
	// グローバル
	Quit key.Binding
	Help key.Binding
	Tab  key.Binding

	// ツリーペイン
	TreeJ          key.Binding
	TreeK          key.Binding
	TreeEnter      key.Binding
	TreeD          key.Binding
	TreeB          key.Binding
	TreeU          key.Binding
	TreeE          key.Binding
	TreeM          key.Binding
	TreeR          key.Binding
	TreeX          key.Binding
	TreeXRecursive key.Binding

	// 入力欄 (チャット / dive / branch / rename / reparent)
	InputSubmit key.Binding
	InputCancel key.Binding

	// メモ編集
	MemoSave   key.Binding
	MemoCancel key.Binding

	// 確認ダイアログ
	ConfirmYes key.Binding
	ConfirmNo  key.Binding
}

// defaultKeymap はデフォルトのキーバインドを返す。
func defaultKeymap() keymap {
	return keymap{
		Quit:           key.NewBinding(key.WithKeys("ctrl+c"), key.WithHelp("ctrl+c", "終了")),
		Help:           key.NewBinding(key.WithKeys("?"), key.WithHelp("?", "ヘルプ")),
		Tab:            key.NewBinding(key.WithKeys("tab"), key.WithHelp("tab", "フォーカス切替")),
		TreeJ:          key.NewBinding(key.WithKeys("j", "down"), key.WithHelp("j/↓", "下へ")),
		TreeK:          key.NewBinding(key.WithKeys("k", "up"), key.WithHelp("k/↑", "上へ")),
		TreeEnter:      key.NewBinding(key.WithKeys("enter"), key.WithHelp("enter", "選択ノードへ移動")),
		TreeD:          key.NewBinding(key.WithKeys("d"), key.WithHelp("d", "子ノードを作成")),
		TreeB:          key.NewBinding(key.WithKeys("b"), key.WithHelp("b", "兄弟ノードを作成")),
		TreeU:          key.NewBinding(key.WithKeys("u"), key.WithHelp("u", "親ノードに戻る")),
		TreeE:          key.NewBinding(key.WithKeys("e"), key.WithHelp("e", "タイトル編集")),
		TreeM:          key.NewBinding(key.WithKeys("m"), key.WithHelp("m", "メモ編集")),
		TreeR:          key.NewBinding(key.WithKeys("r"), key.WithHelp("r", "親ノード変更")),
		TreeX:          key.NewBinding(key.WithKeys("x"), key.WithHelp("x", "ノード削除 (繰り上げ)")),
		TreeXRecursive: key.NewBinding(key.WithKeys("X"), key.WithHelp("X", "ノード削除 (再帰)")),
		InputSubmit:    key.NewBinding(key.WithKeys("enter"), key.WithHelp("enter", "送信")),
		InputCancel:    key.NewBinding(key.WithKeys("esc"), key.WithHelp("esc", "中止")),
		MemoSave:       key.NewBinding(key.WithKeys("ctrl+s"), key.WithHelp("ctrl+s", "メモを保存")),
		MemoCancel:     key.NewBinding(key.WithKeys("esc"), key.WithHelp("esc", "メモ編集を破棄")),
		ConfirmYes:     key.NewBinding(key.WithKeys("y", "Y"), key.WithHelp("y", "はい")),
		ConfirmNo:      key.NewBinding(key.WithKeys("n", "N", "esc"), key.WithHelp("n", "いいえ")),
	}
}
