package tui

// focusPane はどのペインがキーボード入力を受けているかを表す。
type focusPane int

const (
	focusInput focusPane = iota // 入力欄 (デフォルト)
	focusTree                   // ツリーペイン
	focusChat                   // チャットペイン (スクロールのみ)
	focusMemo                   // メモペイン (静的表示)
)

// inputMode は入力欄の現在のモード。
//
// Update はこの値で振り分けて、入力やキーの解釈を変える。
type inputMode int

const (
	modeNormal                 inputMode = iota // チャット送信 / `/` コマンド受付
	modeDive                                    // tree d → 子ノードタイトル入力
	modeBranch                                  // tree b → 兄弟ノードタイトル入力
	modeRename                                  // tree e → タイトル編集
	modeReparent                                // tree r → 新親 ID/title 入力
	modeMemoEdit                                // /memo or tree m → memoArea 編集
	modeDeleteConfirm                           // y/N で削除確認 (繰り上げ)
	modeDeleteRecursiveConfirm                  // y/N で削除確認 (再帰)
	modeHelp                                    // ? でヘルプオーバーレイ
)

// flashLevel は flash メッセージの重要度。
type flashLevel int

const (
	flashNone flashLevel = iota
	flashWarn
	flashError
)
