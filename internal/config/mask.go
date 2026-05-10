package config

import "strings"

// maskAPIKey は API キーを表示用にマスクする。
//   - 10 文字未満: 全体を '*' で置き換える
//   - 10 文字以上: 先頭6文字 + "..." + 末尾4文字
//
// pure 関数: 副作用なく、同じ入力には常に同じ出力を返す。
func maskAPIKey(key string) string {
	if len(key) < 10 {
		return strings.Repeat("*", len(key))
	}
	return key[:6] + "..." + key[len(key)-4:]
}
