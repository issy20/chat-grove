package cli

import (
	"fmt"
	"strings"
)

// keyTarget は config の dotted key が指す対象種別。
type keyTarget int

const (
	targetUnknown keyTarget = iota
	targetProvider
	targetAPIKey         // "apikey.<provider>"
	targetModel          // "model.<provider>"
	targetCustomEndpoint // "custom.endpoint"
	targetCustomModel    // "custom.model"
	targetSummaryAuto    // "summary.auto"
)

// parsedKey は parseDottedKey が返す構造化結果。
type parsedKey struct {
	target   keyTarget
	provider string // apikey / model のときのみ
}

// parseDottedKey は config コマンドの dotted key を解析する。
//
// 受理:
//   - "provider"           → targetProvider
//   - "summary.auto"       → targetSummaryAuto
//   - "custom.endpoint"    → targetCustomEndpoint
//   - "custom.model"       → targetCustomModel
//   - "apikey.<provider>"  → targetAPIKey, provider=後半
//   - "model.<provider>"   → targetModel, provider=後半
//
// 拒否: 上記以外のすべて (3 段ドット / 大文字 / 不明 prefix / 空文字 等)。
//
// provider 名の文字種は本関数では検証しない (validateProviderName が
// config.Manager 側で別途呼ばれる)。
func parseDottedKey(s string) (parsedKey, error) {
	switch s {
	case "":
		return parsedKey{}, fmt.Errorf("invalid key: empty string")
	case "provider":
		return parsedKey{target: targetProvider}, nil
	case "summary.auto":
		return parsedKey{target: targetSummaryAuto}, nil
	case "custom.endpoint":
		return parsedKey{target: targetCustomEndpoint}, nil
	case "custom.model":
		return parsedKey{target: targetCustomModel}, nil
	}

	parts := strings.Split(s, ".")
	if len(parts) != 2 {
		return parsedKey{}, fmt.Errorf("invalid key syntax: %q", s)
	}
	prefix, suffix := parts[0], parts[1]
	if suffix == "" {
		return parsedKey{}, fmt.Errorf("invalid key (provider name missing): %q", s)
	}
	switch prefix {
	case "apikey":
		return parsedKey{target: targetAPIKey, provider: suffix}, nil
	case "model":
		return parsedKey{target: targetModel, provider: suffix}, nil
	default:
		return parsedKey{}, fmt.Errorf("unknown key prefix: %q", s)
	}
}
