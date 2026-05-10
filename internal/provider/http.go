package provider

import (
	"net/http"
	"time"
)

// HTTPDoer は本パッケージが利用する HTTP クライアントの最小インターフェース。
// `*http.Client` がそのまま満たすため、本番ではそれを、テストでは
// `httptest.NewServer` のクライアントや手書きスタブを注入できる。
type HTTPDoer interface {
	Do(*http.Request) (*http.Response, error)
}

// NewHTTPClient は本パッケージのプロバイダー実装が共有するデフォルト
// HTTP クライアントを生成する。
//
// 設計判断:
//   - Timeout 60 秒: Chat 系は最長これを上回らない想定 (上位は ctx で短縮可)
//   - CheckRedirect で常に [http.ErrUseLastResponse] を返し、リダイレクト
//     を追跡しない。認証ヘッダや API キーが意図しないホストに送られる
//     リスクを排除するため
func NewHTTPClient() *http.Client {
	return &http.Client{
		Timeout: 60 * time.Second,
		CheckRedirect: func(_ *http.Request, _ []*http.Request) error {
			return http.ErrUseLastResponse
		},
	}
}
