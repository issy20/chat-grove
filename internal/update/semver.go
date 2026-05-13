package update

import (
	"strconv"
	"strings"
)

// CompareSemver は "1.2.3" 形式の SemVer 文字列を比較する純粋関数。
//
// 戻り値:
//   - a < b → 負の値
//   - a == b → 0
//   - a > b → 正の値
//
// 仕様:
//   - "v" プレフィックスは無視 (= "v1.2.3" と "1.2.3" は等価)
//   - "1.2" は "1.2.0" として扱う (省略部は 0)
//   - パース失敗 (非数値 / 空) は 0 を返す (= 等価扱い、呼び出し側で isDev 等
//     で除外する想定)
//
// pre-release / build metadata はサポートしない (将来課題)。
func CompareSemver(a, b string) int {
	pa, okA := parseSemver(a)
	pb, okB := parseSemver(b)
	if !okA || !okB {
		return 0
	}
	for i := 0; i < 3; i++ {
		if pa[i] < pb[i] {
			return -1
		}
		if pa[i] > pb[i] {
			return 1
		}
	}
	return 0
}

// parseSemver は "1.2.3" を [3]int に分解する。"v" プレフィックスは剥がす。
// 省略部 (1.2 → 1.2.0) は 0 で埋める。失敗時は (zero, false)。
func parseSemver(s string) (parsed [3]int, ok bool) {
	s = strings.TrimPrefix(s, "v")
	if s == "" {
		return parsed, false
	}
	parts := strings.Split(s, ".")
	if len(parts) > 3 {
		return parsed, false
	}
	for i, p := range parts {
		n, err := strconv.Atoi(p)
		if err != nil {
			return parsed, false
		}
		parsed[i] = n
	}
	return parsed, true
}

// IsDev は開発ビルドのバージョン文字列かを判定する。
//
// 真:
//   - "" / "dev" (case-insensitive)
//   - SemVer としてパースできない文字列
//
// 偽:
//   - "1.2.3" / "v1.0.0" のような正規 SemVer
func IsDev(v string) bool {
	if v == "" {
		return true
	}
	if strings.EqualFold(v, "dev") {
		return true
	}
	_, ok := parseSemver(v)
	return !ok
}
