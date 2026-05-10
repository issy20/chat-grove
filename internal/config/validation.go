package config

// validateProviderName は provider 名がホワイトリスト (a-z, A-Z, 0-9, '-', '_')
// に準拠した安全な文字列かを検証する。
//
// 空文字 / "." / ".." も明示的に拒否し、パストラバーサルや空キーが
// キーチェーン項目名 / config.json のキーとして使われるのを防ぐ。
func validateProviderName(name string) error {
	if name == "" || name == "." || name == ".." {
		return &InvalidProviderError{Name: name}
	}
	for _, r := range name {
		switch {
		case r >= 'a' && r <= 'z':
		case r >= 'A' && r <= 'Z':
		case r >= '0' && r <= '9':
		case r == '-' || r == '_':
		default:
			return &InvalidProviderError{Name: name}
		}
	}
	return nil
}
