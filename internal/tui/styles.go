package tui

import "github.com/charmbracelet/lipgloss"

// 色定義 (Lip Gloss adaptive colors を利用すれば light/dark で適切な値が選ばれる)
var (
	colorBorderBlurred = lipgloss.AdaptiveColor{Light: "#888888", Dark: "#444444"}
	colorBorderFocused = lipgloss.AdaptiveColor{Light: "#005577", Dark: "#88CCEE"}
	colorTitleBar     = lipgloss.AdaptiveColor{Light: "#000000", Dark: "#FFFFFF"}
	colorTitleBg      = lipgloss.AdaptiveColor{Light: "#DDDDDD", Dark: "#222222"}
	colorStatusBar    = lipgloss.AdaptiveColor{Light: "#000000", Dark: "#CCCCCC"}
	colorStatusBg     = lipgloss.AdaptiveColor{Light: "#EEEEEE", Dark: "#111111"}
	colorFlashWarn    = lipgloss.AdaptiveColor{Light: "#A06000", Dark: "#FFAA55"}
	colorFlashError   = lipgloss.AdaptiveColor{Light: "#AA0000", Dark: "#FF5577"}
	colorCursorRow    = lipgloss.AdaptiveColor{Light: "#0066CC", Dark: "#88CCEE"}
	colorCurrentRow   = lipgloss.AdaptiveColor{Light: "#008833", Dark: "#88EEAA"}
)

// styles は View が利用する Lip Gloss スタイル群。
var styles = struct {
	BorderBlurred lipgloss.Style
	BorderFocused lipgloss.Style
	TitleBar      lipgloss.Style
	StatusBar     lipgloss.Style
	FlashWarn     lipgloss.Style
	FlashError    lipgloss.Style
	CursorRow     lipgloss.Style
	CurrentRow    lipgloss.Style
}{
	BorderBlurred: lipgloss.NewStyle().
		Border(lipgloss.RoundedBorder()).
		BorderForeground(colorBorderBlurred),
	BorderFocused: lipgloss.NewStyle().
		Border(lipgloss.RoundedBorder()).
		BorderForeground(colorBorderFocused).
		Bold(true),
	TitleBar: lipgloss.NewStyle().
		Foreground(colorTitleBar).
		Background(colorTitleBg).
		Padding(0, 1).
		Bold(true),
	StatusBar: lipgloss.NewStyle().
		Foreground(colorStatusBar).
		Background(colorStatusBg).
		Padding(0, 1),
	FlashWarn: lipgloss.NewStyle().
		Foreground(colorFlashWarn).
		Bold(true),
	FlashError: lipgloss.NewStyle().
		Foreground(colorFlashError).
		Bold(true),
	CursorRow: lipgloss.NewStyle().
		Foreground(colorCursorRow).
		Bold(true),
	CurrentRow: lipgloss.NewStyle().
		Foreground(colorCurrentRow),
}
