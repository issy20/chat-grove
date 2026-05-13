package update

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"strings"
)

// HTTPDoer は本パッケージが必要とする最小 HTTP インターフェース。
// `*http.Client` がそのまま満たす。テストでは `httptest.NewServer().Client()`。
type HTTPDoer interface {
	Do(*http.Request) (*http.Response, error)
}

// githubRelease は GitHub Releases API レスポンスの抜粋型。
// 本パッケージで利用するフィールドのみ宣言する。
type githubRelease struct {
	TagName string `json:"tag_name"`
}

// fetchLatest は GitHub Releases API から latest の tag_name を取得し、
// 先頭の "v" を剥がして返す。
//
// 失敗ケース:
//   - HTTP リクエスト構築失敗
//   - HTTPDoer.Do() のエラー (ネットワーク不通 / ctx キャンセル)
//   - status 非 2xx
//   - JSON パース失敗
//   - tag_name が空
func fetchLatest(ctx context.Context, doer HTTPDoer, url string) (string, error) {
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, url, nil)
	if err != nil {
		return "", fmt.Errorf("update: build request: %w", err)
	}
	req.Header.Set("Accept", "application/vnd.github+json")

	resp, err := doer.Do(req)
	if err != nil {
		return "", fmt.Errorf("update: do request: %w", err)
	}
	defer func() { _ = resp.Body.Close() }()

	if resp.StatusCode < 200 || resp.StatusCode >= 300 {
		// 最大 1KB だけボディを読んでメッセージに含める (デバッグ用)
		body, _ := io.ReadAll(io.LimitReader(resp.Body, 1024))
		return "", fmt.Errorf("update: unexpected status %d: %s", resp.StatusCode, string(body))
	}

	var release githubRelease
	if err := json.NewDecoder(resp.Body).Decode(&release); err != nil {
		return "", fmt.Errorf("update: decode response: %w", err)
	}
	if release.TagName == "" {
		return "", errors.New("update: empty tag_name in response")
	}
	return strings.TrimPrefix(release.TagName, "v"), nil
}
