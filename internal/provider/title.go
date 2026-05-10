package provider

import (
	"regexp"
	"strings"
	"unicode/utf8"
)

// titleMaxRunes はセッションタイトルとして許容する最大文字数 (rune)。
const titleMaxRunes = 32

// titleInstruction は GenerateTitle=true 時に system prompt 末尾へ追記する指示。
const titleInstruction = "また、応答の末尾だけに [TITLE: <セッションタイトル>] という形式でセッションタイトルを 1 行で記載してください (32 文字以内、改行禁止)。"

// titleTagRe は本文末尾の `[TITLE: ...]` を抽出する正規表現。
//
//   - 末尾アンカー (`$`) で「最後の行」を要求
//   - `(?m)` を付けないことで `$` は文字列末尾のみにマッチ
//   - キャプチャグループは括弧内テキスト
//   - `.` は改行非マッチがデフォルト → 改行を含むタイトルは弾かれる
var titleTagRe = regexp.MustCompile(`\n\[TITLE:([^\]\n]*)\]\s*$`)

// AppendTitleInstruction は systemPrompt の末尾に [titleInstruction] を追記する。
// 元のプロンプトが空でも安全に動作する。
func AppendTitleInstruction(systemPrompt string) string {
	if systemPrompt == "" {
		return titleInstruction
	}
	return systemPrompt + "\n\n" + titleInstruction
}

// ExtractTitle は応答本文から `[TITLE: ...]` 行を取り出す。
//
// この関数はエラーを返さない (タイトル抽出失敗は致命傷扱いしない仕様):
//   - タグなし / 改行混入 (regex マッチ失敗): (元の本文, "")
//   - 空タイトル: (タグ除去済み本文, "")
//     ※ `[TITLE: ]` は明らかにモデル由来の不要な artifact なので本文から除去
//   - タイトル 32 rune 超: (元の本文, "")
//     ※ モデルの破綻を debug できるよう、本文に残してユーザに見せる
//   - 正常: (タグ除去済み本文, タイトル)
func ExtractTitle(reply string) (cleanedReply, title string) {
	loc := titleTagRe.FindStringSubmatchIndex(reply)
	if loc == nil {
		return reply, ""
	}
	raw := reply[loc[2]:loc[3]]
	t := strings.TrimSpace(raw)
	if utf8.RuneCountInString(t) > titleMaxRunes {
		return reply, ""
	}
	cleaned := reply[:loc[0]]
	return cleaned, t
}
