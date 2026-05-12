package tui

import "strings"

// cmdKind は parseInput が返すコマンドの種類。
type cmdKind int

const (
	// cmdNone は `/` で始まらない通常のチャット入力。Arg に本文が入る。
	cmdNone cmdKind = iota
	cmdDive
	cmdBranch
	cmdUp
	cmdRoot
	cmdGoto
	cmdSummarize
	cmdMemo
	cmdRename
	cmdDelete
	cmdDeleteRecursive
	cmdReparent
	// cmdUnknown は `/` で始まるが認識できないコマンド。Arg に / を除いた文字列。
	cmdUnknown
)

// parsedCmd は parseInput の戻り値。
type parsedCmd struct {
	Kind cmdKind
	Arg  string
}

// parseInput は入力欄の文字列を構造化コマンドに変換する pure 関数。
//
// 振る舞い:
//   - 前後の空白を trim
//   - `/` で始まらなければ `cmdNone` (Arg は trim 後の本文)
//   - 認識される `/` コマンドは対応する cmdKind と Arg を返す
//   - 引数の有無検証は呼び出し側に委ねる (空 Arg は許容)
//   - `/delete --recursive` は cmdDeleteRecursive、`/delete foo` は cmdDelete (引数無視)
//   - `/foo` のように知らないコマンドは cmdUnknown (Arg は / 除去後の本体)
func parseInput(s string) parsedCmd {
	s = strings.TrimSpace(s)
	if !strings.HasPrefix(s, "/") {
		return parsedCmd{Kind: cmdNone, Arg: s}
	}
	body := strings.TrimSpace(s[1:])
	if body == "" {
		return parsedCmd{Kind: cmdUnknown, Arg: ""}
	}
	head, rest := splitFirstWord(body)
	switch head {
	case "dive":
		return parsedCmd{Kind: cmdDive, Arg: rest}
	case "branch":
		return parsedCmd{Kind: cmdBranch, Arg: rest}
	case "up":
		return parsedCmd{Kind: cmdUp, Arg: ""}
	case "root":
		return parsedCmd{Kind: cmdRoot, Arg: ""}
	case "goto":
		return parsedCmd{Kind: cmdGoto, Arg: rest}
	case "summarize":
		return parsedCmd{Kind: cmdSummarize, Arg: ""}
	case "memo":
		return parsedCmd{Kind: cmdMemo, Arg: ""}
	case "rename":
		return parsedCmd{Kind: cmdRename, Arg: rest}
	case "delete":
		if rest == "--recursive" {
			return parsedCmd{Kind: cmdDeleteRecursive, Arg: ""}
		}
		return parsedCmd{Kind: cmdDelete, Arg: ""}
	case "reparent":
		return parsedCmd{Kind: cmdReparent, Arg: rest}
	default:
		return parsedCmd{Kind: cmdUnknown, Arg: head}
	}
}

// splitFirstWord は先頭の単語と残りを返す。残りの前後空白も trim。
func splitFirstWord(s string) (head, rest string) {
	idx := strings.IndexAny(s, " \t")
	if idx < 0 {
		return s, ""
	}
	return s[:idx], strings.TrimSpace(s[idx+1:])
}
