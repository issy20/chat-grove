package update

import (
	"context"
	"net/http"
	"os"
	"path/filepath"
	"sync"
	"time"

	persistencefs "github.com/issy20/chat-grove/internal/persistence/fs"
)

// defaultReleaseURL は GitHub Releases API の本番エンドポイント。
const defaultReleaseURL = "https://api.github.com/repos/issy20/chat-grove/releases/latest"

// Option は [NewChecker] の挙動を変更する Functional Option。
type Option func(*config)

// config は Checker の内部依存セット。
//
// 必須フィールド (httpDoer / fs) はデフォルトで本番値が入り、テストは
// Option で memfs / httptest 由来の依存に差し替える。
type config struct {
	httpDoer    HTTPDoer
	fs          persistencefs.FS
	cacheDir    string // "" のとき XDG / OS 既定を解決
	clock       func() time.Time
	env         func(string) string
	timeoutBG   time.Duration
	timeoutSync time.Duration
	ttl         time.Duration
	releaseURL  string
}

// defaultConfig は本番デフォルトを返す。
//
//   - httpDoer: http.DefaultClient
//   - fs: persistencefs.NewOS() (本番 OS 経由)
//   - clock: time.Now().UTC()
//   - env: os.Getenv
//   - timeoutBG: 1s, timeoutSync: 5s, ttl: 24h
//   - releaseURL: 本番 GitHub URL
func defaultConfig() config {
	return config{
		httpDoer:    http.DefaultClient,
		fs:          persistencefs.NewOS(),
		cacheDir:    "",
		clock:       func() time.Time { return time.Now().UTC() },
		env:         os.Getenv,
		timeoutBG:   1 * time.Second,
		timeoutSync: 5 * time.Second,
		ttl:         24 * time.Hour,
		releaseURL:  defaultReleaseURL,
	}
}

// WithHTTPDoer は HTTP クライアントを差し替える。
func WithHTTPDoer(d HTTPDoer) Option { return func(c *config) { c.httpDoer = d } }

// WithFS はファイルシステム抽象を差し替える (テストで memfs 注入用)。
func WithFS(fs persistencefs.FS) Option { return func(c *config) { c.fs = fs } }

// WithCacheDir はキャッシュディレクトリを上書きする (デフォルトは OS 既定)。
func WithCacheDir(dir string) Option { return func(c *config) { c.cacheDir = dir } }

// WithClock は時刻ソースを差し替える。
func WithClock(f func() time.Time) Option { return func(c *config) { c.clock = f } }

// WithEnv は環境変数取得関数を差し替える。
func WithEnv(f func(string) string) Option { return func(c *config) { c.env = f } }

// WithReleaseURL は GitHub Releases API URL を差し替える (テストで httptest 注入用)。
func WithReleaseURL(url string) Option { return func(c *config) { c.releaseURL = url } }

// WithTimeoutBackground はバックグラウンドチェックのタイムアウトを変更する (デフォルト 1s)。
func WithTimeoutBackground(d time.Duration) Option { return func(c *config) { c.timeoutBG = d } }

// WithTimeoutSync は同期チェックのタイムアウトを変更する (デフォルト 5s)。
func WithTimeoutSync(d time.Duration) Option { return func(c *config) { c.timeoutSync = d } }

// WithTTL はキャッシュ TTL を変更する (デフォルト 24h)。
func WithTTL(d time.Duration) Option { return func(c *config) { c.ttl = d } }

// Checker はアップデートチェックの公開 API。
//
// 構築は [NewChecker] のみ。スレッドセーフ (HTTP / FS のレースは個別実装の責務)。
type Checker struct {
	cfg  config
	bgWG sync.WaitGroup // テスト同期用 (本番では使わない)
}

// Result は [Checker.CheckSync] が返す最新バージョン情報。
type Result struct {
	Latest    string
	CheckedAt time.Time
}

// NewChecker は Functional Options から Checker を構築する。
//
// 必須依存 (httpDoer / fs) はデフォルトで本番値が入るため、Option を 1 つも
// 渡さなくても構築可能。本番では少なくとも [WithHTTPDoer] と (任意で)
// [WithReleaseURL] を渡す想定。
func NewChecker(opts ...Option) *Checker {
	c := defaultConfig()
	for _, opt := range opts {
		opt(&c)
	}
	return &Checker{cfg: c}
}

// cachePath は cacheDir + "update-check.json" を返す。
// cacheDir が空ならデフォルト位置 (~/.config/chat-grove) を解決して使う。
// 解決失敗時は空文字を返し、呼び出し側は noop で抜ける設計。
func (c *Checker) cachePath() string {
	dir := c.cfg.cacheDir
	if dir == "" {
		home, err := os.UserHomeDir()
		if err != nil {
			return ""
		}
		dir = filepath.Join(home, ".config", "chat-grove")
	}
	return filepath.Join(dir, cacheFileName)
}

// CheckInBackground は起動時に呼ぶ非ブロッキングなアップデートチェック。
//
// 即 return ケース:
//   - env("CHATGROVE_NO_UPDATE_CHECK") == "1"
//   - isDev(current) (= 開発ビルド)
//   - キャッシュが TTL 内
//   - cacheDir 解決失敗
//
// それ以外は goroutine を起動して GitHub API を叩き、結果をキャッシュに
// 書き込む。エラーはすべて呑み込み、panic は recover する。本番では戻りを
// 待たない (fire-and-forget)。
func (c *Checker) CheckInBackground(current string) {
	if c.cfg.env("CHATGROVE_NO_UPDATE_CHECK") == "1" {
		return
	}
	if IsDev(current) {
		return
	}
	path := c.cachePath()
	if path == "" {
		return
	}
	if cached, err := readCache(c.cfg.fs, path); err == nil {
		if c.cfg.clock().Sub(cached.CheckedAt) < c.cfg.ttl {
			return
		}
	}

	c.bgWG.Add(1)
	go func() {
		defer c.bgWG.Done()
		defer func() { _ = recover() }() // 想定外 panic を呑む

		ctx, cancel := context.WithTimeout(context.Background(), c.cfg.timeoutBG)
		defer cancel()

		latest, err := fetchLatest(ctx, c.cfg.httpDoer, c.cfg.releaseURL)
		if err != nil {
			return
		}
		// 親ディレクトリは無くても無視 (作成失敗もエラー扱いしない)
		_ = c.cfg.fs.MkdirAll(filepath.Dir(path), 0o700)
		_ = writeCache(c.cfg.fs, path, cachedResult{
			Latest:    latest,
			CheckedAt: c.cfg.clock(),
		})
	}()
}

// waitBackground はテスト用ヘルパ。本番では呼ばない (fire-and-forget が正)。
func (c *Checker) waitBackground() { c.bgWG.Wait() }

// BannerMessage はキャッシュを読んで「current より新しいバージョンが
// あれば」バナー文字列を返す。表示する必要がない場合は "" を返す。
//
// "" を返す条件:
//   - env("CHATGROVE_NO_UPDATE_CHECK") == "1"
//   - isDev(current)
//   - キャッシュ読み込み失敗 (不存在 / 破損)
//   - compareSemver(current, cached.Latest) >= 0 (current の方が新しい or 同じ)
func (c *Checker) BannerMessage(current string) string {
	if c.cfg.env("CHATGROVE_NO_UPDATE_CHECK") == "1" {
		return ""
	}
	if IsDev(current) {
		return ""
	}
	path := c.cachePath()
	if path == "" {
		return ""
	}
	cached, err := readCache(c.cfg.fs, path)
	if err != nil {
		return ""
	}
	if CompareSemver(current, cached.Latest) >= 0 {
		return ""
	}
	return "⚠ chat-grove " + cached.Latest + " が利用可能です (chatgrove update で詳細)"
}

// CheckSync は `chatgrove update` から呼ばれる同期チェック。
//
//   - ctx に timeoutSync (デフォルト 5s) を上乗せして fetchLatest を呼ぶ
//   - 成功時はキャッシュも更新
//   - 失敗時は error を返す (caller が表示)
func (c *Checker) CheckSync(ctx context.Context) (Result, error) {
	ctx, cancel := context.WithTimeout(ctx, c.cfg.timeoutSync)
	defer cancel()

	latest, err := fetchLatest(ctx, c.cfg.httpDoer, c.cfg.releaseURL)
	if err != nil {
		return Result{}, err
	}
	now := c.cfg.clock()
	path := c.cachePath()
	if path != "" {
		_ = c.cfg.fs.MkdirAll(filepath.Dir(path), 0o700)
		_ = writeCache(c.cfg.fs, path, cachedResult{Latest: latest, CheckedAt: now})
	}
	return Result{Latest: latest, CheckedAt: now}, nil
}
