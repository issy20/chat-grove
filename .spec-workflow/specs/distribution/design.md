# Design Document — distribution

## Overview

本 spec は Veer を「配布可能な製品」にする最終段。新規 Go パッケージ
`internal/update` を加えてアップデートチェック / キャッシュ / 通知判定を集約し、
`internal/cli` 側で起動バナーと `veer update` コマンドを統合する。バイナリの
ビルド / リリースは Makefile + GitHub Actions で再現可能にし、Homebrew / npm
の配布チャネル雛形を `packaging/` に置く。

設計の核は次の 4 点:

1. **アップデートチェックは隔離された純粋関数 + 副作用境界**: HTTP / FS /
   Clock / 環境変数取得をすべて Functional Options で注入し、`httptest` +
   `memfs` で完全ヘッドレステスト可能にする。
2. **CLI への侵襲を最小化**: 既存の `cli.NewRootCmd` に `WithUpdateChecker`
   と `WithBuildInfo` を追加するだけ。各サブコマンドは変更しない。バナーは
   `cobra.PersistentPreRun` で全コマンド共通に挿入。
3. **ldflags はトップレベル main で受ける**: `cmd/veer/main.go` の package
   変数 `version` / `commit` / `buildDate` を ldflags で更新し、cli に明示注入。
4. **配布の自動化はオプショナル**: Makefile と GitHub Actions ワークフロー /
   Homebrew / npm の雛形を本リポジトリに同梱するだけ。実際のリリース運用は
   ユーザの判断 (本 spec ではテンプレを動作確認できる粒度まで)。

## Code Reuse Analysis

### 既存コンポーネントの活用

- **`internal/cli`**: 起動時バナー → `cobra.PersistentPreRun` で挿入。
  `veer update` サブコマンドは既存の出力ヘルパ (`printOK`/`printErr`/`printRaw`)
  と `Option` パターン (新規 `WithUpdateChecker`/`WithBuildInfo`) で統合。
- **`internal/cli.newVersionCmd`**: 既存の `version --verbose` を拡張して
  `commit` / `buildDate` を併記。`versionString` は `WithBuildInfo` で受けた
  情報を表示する。
- **`internal/persistence/fs`**: `update-check.json` の読み書きは `persistencefs.FS`
  抽象 (既存) を通じて memfs 差し替え可能にする。`persistence.FileRepository` は
  使わない (セッションとは別ディレクトリ)。
- **`internal/provider.HTTPDoer`** (= `interface { Do(*http.Request) (*http.Response, error) }`):
  既存の `provider` パッケージで定義済みの最小 HTTP インターフェースを再利用
  (循環依存を避けるため `internal/update` 内に同名 interface を再定義する)。

### 統合ポイント

- **`cmd/veer/main.go`**: ldflags 用の package 変数を追加し、`update.NewChecker`
  を構築 → `cli.WithUpdateChecker` + `cli.WithBuildInfo` で注入。HTTPDoer は
  `provider.NewHTTPClient` (既存) を流用。
- **`internal/cli/cli.go`**: `Option` に `updateChecker` と `buildInfo` を追加。
  `cobra.PersistentPreRun` を root に設定してバナー出力。
- **Makefile / .github / packaging/**: 新規追加 (本リポジトリ直下)。

## Architecture

### モジュラ設計原則

- **Single File Responsibility**: 1 ファイル 1 担当
- **依存方向**: `internal/update` は `domain` / `persistence` / `provider` /
  `config` / `cli` に依存しない (標準ライブラリと自パッケージ内 fs 抽象のみ)。
  `cli` が `update` を import するのは OK
- **テスト境界**: HTTP / FS / Clock / Env はすべて Functional Options 注入

```
                ┌────────────────┐
                │ cmd/veer/main  │
                │  -ldflags-     │
                │ version/commit │
                │ /buildDate     │
                └────┬───────────┘
                     │
        ┌────────────┼────────────┐
        ▼            ▼            ▼
  ┌─────────┐  ┌──────────┐  ┌─────────┐
  │  cli    │←─│  update  │  │ existing│
  │+banner  │  │ Checker  │  │ packages│
  │+update  │  │ (cache+  │  │ (cfg /  │
  │ cmd     │  │  GitHub) │  │  repo / │
  └─────────┘  └──────────┘  │ tui)    │
                              └─────────┘
```

### パッケージ配置

```
internal/update/
├── doc.go                  // パッケージ概要
├── checker.go              // Checker + Options + NewChecker
├── github.go               // GitHub Releases JSON 取得 + パース
├── cache.go                // ~/.config/veer/update-check.json 読み書き
├── semver.go               // セマンティックバージョン比較 (純粋関数)
├── messages.go             // 配布チャネル別の更新コマンド生成
├── *_test.go               // 各々

internal/cli/
├── banner.go               // 起動バナー + 抑制判定 (新規)
├── update_cmd.go           // veer update サブコマンド (新規)
├── cli.go                  // Option 追加 (修正)
├── version.go              // BuildInfo 表示拡張 (修正)
└── ...                     // 既存

cmd/veer/
└── main.go                 // ldflags 受け + update wiring (修正)

Makefile                    // build / release / test / clean / checksums
.github/workflows/release.yml
packaging/
├── homebrew/veer.rb        // Formula 雛形
└── npm/
    ├── package.json        // npm パッケージ雛形
    └── install.js          // postinstall ダウンロードスクリプト
README.md                   // インストール手順 + クイックスタート
```

## Components and Interfaces

### Component 1: update.Checker

- **Purpose**: アップデートチェックの公開 API。バックグラウンドチェック /
  キャッシュ読み込み / バナー判定 / 同期チェック (update cmd 用) を提供。
- **Interfaces** (`checker.go`):

  ```go
  package update

  type Option func(*config)
  type config struct {
      httpDoer    HTTPDoer
      fs          persistencefs.FS
      cacheDir    string
      clock       func() time.Time
      env         func(string) string
      timeoutBG   time.Duration       // バックグラウンドチェック (1s)
      timeoutSync time.Duration       // veer update 同期 (5s)
      ttl         time.Duration       // 24h
      releaseURL  string              // https://api.github.com/repos/.../latest
  }

  type Checker struct{ cfg config }

  func NewChecker(opts ...Option) *Checker

  // Functional Options
  func WithHTTPDoer(d HTTPDoer) Option
  func WithFS(fs persistencefs.FS) Option
  func WithCacheDir(dir string) Option
  func WithClock(f func() time.Time) Option
  func WithEnv(f func(string) string) Option
  func WithReleaseURL(url string) Option
  func WithTimeoutBackground(d time.Duration) Option
  func WithTimeoutSync(d time.Duration) Option
  func WithTTL(d time.Duration) Option
  ```

- **動作**:
  - すべての副作用 (HTTP / FS / 時刻 / env) は注入された依存経由
  - `cacheDir` 未指定なら OS 既定 (`~/.config/veer`)
  - `WithEnv(os.Getenv)` がデフォルト

### Component 2: バックグラウンドチェック API

- **Interfaces** (`checker.go`):

  ```go
  // CheckInBackground は起動時に呼ぶエントリ。
  //
  //   - VEER_NO_UPDATE_CHECK=1 or current=="dev" → 即 return
  //   - キャッシュが 24h 以内 → 即 return
  //   - それ以外 → goroutine で GitHub API を叩き、キャッシュ更新
  //
  // current は現在のセマンティックバージョン文字列。呼び出し側は本関数を
  // ブロックされても問題ない (即 return 設計のため不要だが goroutine 起動の
  // ご祝儀程度のオーバーヘッドのみ)。
  func (c *Checker) CheckInBackground(current string)
  ```

- **設計**: 戻り値なし。goroutine は完了を待たない。エラーは内部で呑む。

### Component 3: バナー判定 + 同期チェック

- **Interfaces** (`checker.go`):

  ```go
  // BannerMessage はキャッシュを読んで「current より新しいバージョンが
  // あれば」バナー文字列を返す。なければ "" を返す。エラー時も ""。
  //
  // 戻り値が "" でなければ cli 側は stderr に出力する。
  func (c *Checker) BannerMessage(current string) string

  // CheckSync は `veer update` 用の同期チェック。
  //
  //   - timeout=5s で GitHub API を 1 回呼ぶ
  //   - 成功すればキャッシュも更新
  //   - 失敗時はエラーを返す (caller が表示)
  func (c *Checker) CheckSync(ctx context.Context) (Result, error)

  // Result は最新バージョン情報のスナップショット。
  type Result struct {
      Latest    string   // "1.2.3" (v プレフィックスなし)
      CheckedAt time.Time
  }
  ```

### Component 4: HTTPDoer + GitHub API クライアント

- **Interfaces** (`github.go`):

  ```go
  type HTTPDoer interface {
      Do(*http.Request) (*http.Response, error)
  }

  // fetchLatest は GET <releaseURL> を呼び、tag_name を返す。
  // ステータス非 2xx / JSON パース失敗はエラー。
  func fetchLatest(ctx context.Context, doer HTTPDoer, url string) (string, error)
  ```

- **GitHub API レスポンス例** (使うフィールドだけ):

  ```json
  { "tag_name": "v1.2.3", "html_url": "https://..." }
  ```

  `tag_name` の `v` プレフィックスは剥がして返す。

### Component 5: キャッシュ I/O

- **Interfaces** (`cache.go`):

  ```go
  type cachedResult struct {
      Latest    string    `json:"latest"`
      CheckedAt time.Time `json:"checked_at"`
  }

  func readCache(fs persistencefs.FS, path string) (cachedResult, error)
  func writeCache(fs persistencefs.FS, path string, r cachedResult) error
  ```

- **動作**: パーミッション 0600 でアトミック書き込み (`persistence/fs` の
  AtomicWriteFile があれば再利用、なければ tmpfile + rename パターンを
  pkg ローカルで実装)。

### Component 6: セマンティックバージョン比較

- **Interfaces** (`semver.go`):

  ```go
  // compareSemver は "1.2.3" 形式の文字列を比較し、a<b なら <0、a==b なら 0、
  // a>b なら >0 を返す。"v" プレフィックス / 不正フォーマットはエラー扱い (= 0 を返す)。
  func compareSemver(a, b string) int

  // isDev は "dev" / "" / 不正なバージョン文字列を開発ビルドとみなす。
  func isDev(v string) bool
  ```

- **シンプル実装**: `strings.Split(".")` + `strconv.Atoi`。SemVer pre-release
  (`-beta.1`) は本 spec ではサポートしない (将来課題)。

### Component 7: 配布チャネル別メッセージ

- **Interfaces** (`messages.go`):

  ```go
  // BuildUpdateMessage は veer update コマンドの本文を整形する。
  //
  //   - current / latest を表示
  //   - brew / npm / GitHub Releases の URL を列挙
  func BuildUpdateMessage(current, latest, owner, repo string) string
  ```

- **シンプル実装**: 固定フォーマット文字列。

### Component 8: cli の Option 拡張

- **Interfaces** (`internal/cli/cli.go`):

  ```go
  type BuildInfo struct {
      Version   string  // "1.2.3" or "dev"
      Commit    string  // "abc1234" or "unknown"
      BuildDate string  // "2026-05-15" or "unknown"
  }

  // 既存の WithVersion は維持。新規:
  func WithBuildInfo(b BuildInfo) Option
  func WithUpdateChecker(c *update.Checker) Option

  // internal config に追加
  type config struct {
      // ... existing
      buildInfo     BuildInfo
      updateChecker *update.Checker
  }
  ```

### Component 9: 起動バナー

- **Interfaces** (`internal/cli/banner.go`):

  ```go
  // attachBanner は cobra root に PersistentPreRun を仕込む。
  //
  //   - サブコマンドが version / update / --help 系 → 抑制
  //   - VEER_NO_UPDATE_CHECK → 抑制
  //   - stderr が非 TTY → 抑制
  //   - 上記以外 + checker.BannerMessage != "" → stderr に 1 行出力
  func attachBanner(root *cobra.Command, c *config, isTTY func(io.Writer) bool)
  ```

- **TTY 判定**: 本 spec では `golang.org/x/term.IsTerminal` 等の追加依存は避け、
  `*os.File` 経由で `Stat()` を呼んで `ModeCharDevice` を確認する独自実装。

### Component 10: veer update コマンド

- **Interfaces** (`internal/cli/update_cmd.go`):

  ```go
  func newUpdateCmd(c *config) *cobra.Command
  ```

- **動作**:
  1. `checker == nil` → エラー (本番でも防衛的に)
  2. `c.buildInfo.Version == "dev"` → 「開発ビルドを使用中」メッセージ
  3. `CheckSync` で latest 取得
  4. `BuildUpdateMessage` で出力整形

### Component 11: ldflags 注入

- **Interfaces** (`cmd/veer/main.go`):

  ```go
  // ldflags で書き換え:
  //   go build -ldflags "-X main.version=1.2.3 -X main.commit=abc1234 -X main.buildDate=2026-05-15"
  var (
      version   string // empty → "dev"
      commit    string // empty → "unknown"
      buildDate string // empty → "unknown"
  )
  ```

- **wiring**:

  ```go
  buildInfo := cli.BuildInfo{
      Version:   coalesce(version, "dev"),
      Commit:    coalesce(commit, "unknown"),
      BuildDate: coalesce(buildDate, "unknown"),
  }
  checker := update.NewChecker(
      update.WithHTTPDoer(httpDoer),
      update.WithReleaseURL("https://api.github.com/repos/issy20/veer/releases/latest"),
  )
  checker.CheckInBackground(buildInfo.Version)

  cmd := cli.NewRootCmd(
      cli.WithConfigManager(cfgMgr),
      cli.WithRepository(repo),
      cli.WithTUIRunner(tuiRunner),
      cli.WithBuildInfo(buildInfo),
      cli.WithUpdateChecker(checker),
      cli.WithVersion(buildInfo.Version),
  )
  ```

### Component 12: Makefile

- **Interfaces** (`Makefile`):

  ```makefile
  VERSION ?= $(shell git describe --tags --always --dirty 2>/dev/null || echo dev)
  COMMIT  := $(shell git rev-parse --short HEAD 2>/dev/null || echo unknown)
  DATE    := $(shell date -u +%Y-%m-%d)
  LDFLAGS := -X main.version=$(VERSION) -X main.commit=$(COMMIT) -X main.buildDate=$(DATE)

  build:
      go build -ldflags "$(LDFLAGS)" -o bin/veer ./cmd/veer

  test:
      go test -race -cover ./...

  release: clean
      @for target in darwin/arm64 darwin/amd64 linux/amd64 windows/amd64; do \
          os=$${target%/*}; arch=$${target#*/}; \
          ext=$$(if [ "$$os" = "windows" ]; then echo ".exe"; fi); \
          GOOS=$$os GOARCH=$$arch go build -ldflags "$(LDFLAGS)" \
              -o dist/veer-$(VERSION)-$$os-$$arch$$ext ./cmd/veer; \
      done

  checksums:
      cd dist && shasum -a 256 * > SHA256SUMS

  clean:
      rm -rf bin dist
  ```

### Component 13: GitHub Actions ワークフロー

- **Interfaces** (`.github/workflows/release.yml`):

  ```yaml
  name: release
  on:
    push:
      tags: ['v*']
  jobs:
    release:
      runs-on: ubuntu-latest
      permissions: { contents: write }
      steps:
        - uses: actions/checkout@v4
        - uses: actions/setup-go@v5
          with: { go-version: '1.25' }
        - run: make test
        - run: make release VERSION=${{ github.ref_name }}
        - run: make checksums
        - uses: softprops/action-gh-release@v2
          with:
            files: |
              dist/*
              dist/SHA256SUMS
  ```

### Component 14: Homebrew Formula 雛形

- **Interfaces** (`packaging/homebrew/veer.rb`):

  ```ruby
  class Veer < Formula
    desc "AI-powered knowledge tree CLI"
    homepage "https://github.com/issy20/veer"
    version "0.0.0"  # make release で置換
    license "MIT"

    if OS.mac? && Hardware::CPU.arm?
      url "https://github.com/issy20/veer/releases/download/v#{version}/veer-#{version}-darwin-arm64"
      sha256 "TBD"
    elsif OS.mac? && Hardware::CPU.intel?
      url "..."
      sha256 "TBD"
    end

    def install
      bin.install Dir["veer-*"].first => "veer"
    end

    test do
      assert_match "veer #{version}", shell_output("#{bin}/veer version")
    end
  end
  ```

### Component 15: npm パッケージ雛形

- **Interfaces** (`packaging/npm/package.json` + `install.js`):

  ```json
  {
    "name": "veer",
    "version": "0.0.0",
    "description": "AI-powered knowledge tree CLI",
    "bin": { "veer": "bin/veer" },
    "scripts": { "postinstall": "node install.js" },
    "os": ["darwin", "linux", "win32"],
    "cpu": ["x64", "arm64"]
  }
  ```

  ```javascript
  // install.js — process.platform / process.arch から
  // GitHub Releases の URL を組み立てて bin/veer に配置
  ```

### Component 16: README.md

- **Interfaces** (`README.md`):

  ```markdown
  # Veer

  AI と対話しながら知識ツリーを育てる CLI ツール

  ## インストール
    - Homebrew: `brew install issy20/tap/veer`
    - npm: `npm install -g veer`
    - バイナリ: GitHub Releases

  ## セットアップ
    ```
    veer config set provider claude
    veer config set apikey.claude sk-ant-xxx
    veer config verify apikey.claude
    ```

  ## クイックスタート
    ```
    veer new
    ```

  ## ライセンス
    MIT
  ```

## Data Models

### cachedResult (JSON)

```json
{
  "latest": "1.2.3",
  "checked_at": "2026-05-13T10:00:00Z"
}
```

### BuildInfo (Go)

```go
type BuildInfo struct {
    Version   string // "1.2.3" or "dev"
    Commit    string // "abc1234" or "unknown"
    BuildDate string // "2026-05-15" or "unknown"
}
```

### GitHub API response (抜粋)

```json
{
  "tag_name": "v1.2.3",
  "html_url": "https://github.com/issy20/veer/releases/tag/v1.2.3"
}
```

## Error Handling

### Error Scenarios

1. **ネットワーク不通 / API タイムアウト (バックグラウンド)**
   - **Handling**: `CheckInBackground` は goroutine 内で error を呑む。
     キャッシュは更新しない。
   - **User Impact**: 何も起こらない (CLI は通常通り動作)。

2. **HTTP 5xx / JSON パース失敗**
   - **Handling**: 同上。エラーログも出さない (バックグラウンドは無音)。
   - **User Impact**: 同上。

3. **キャッシュファイル破損**
   - **Handling**: `readCache` がエラーを返したらキャッシュ無視。次回バックグラウンド
     チェックで上書きされる。
   - **User Impact**: バナーが一時的に消える可能性 (許容範囲)。

4. **`VEER_NO_UPDATE_CHECK=1`**
   - **Handling**: `CheckInBackground` も `BannerMessage` も即 noop で抜ける。
   - **User Impact**: 通知が完全に出ない (意図通り)。

5. **`veer update` の同期チェック失敗**
   - **Handling**: `CheckSync` がエラーを返す → cli は stderr に
     「アップデート情報を取得できませんでした: `<err>`」を出して終了コード 1。
   - **User Impact**: エラーメッセージを見るが CLI 本体は健全。

6. **開発ビルド (`version == "dev"`)**
   - **Handling**: バックグラウンドチェックも `veer update` もスキップし、
     「開発ビルドを使用中」とだけ伝える。
   - **User Impact**: 通知ノイズなし。

7. **stderr が非 TTY (パイプ / リダイレクト)**
   - **Handling**: バナー抑制。`veer update` 等の明示コマンドは抑制しない。
   - **User Impact**: `veer sessions | grep ...` 等で notify ノイズが入らない。

## Testing Strategy

### Unit Testing

- **`internal/update`**:
  - `compareSemver`: table-driven (基本比較 / "v" 付き / 不正値)
  - `fetchLatest`: `httptest` で 200 / 500 / 不正 JSON / タイムアウト
  - `readCache` / `writeCache`: memfs に書いて再読み込み、破損 JSON で error
  - `CheckInBackground`: env で `VEER_NO_UPDATE_CHECK=1` / 開発ビルド / TTL 内 /
    TTL 外 を網羅 (HTTP モック)
  - `BannerMessage`: キャッシュなし / current < latest / current == latest /
    current > latest / 破損
  - `CheckSync`: 成功 / タイムアウト / 5xx
  - `BuildUpdateMessage`: フォーマット確認

- **`internal/cli`**:
  - `attachBanner`: bytes.Buffer を stderr に注入、TTY 判定 stub、
    各サブコマンドで適切に抑制 / 表示されるか
  - `newUpdateCmd`: stub Checker で各分岐を確認
  - `WithBuildInfo` 注入後の `version --verbose` 出力

### Integration Testing

- `internal/update/integration_test.go`:
  - 実 HTTPサーバ (httptest) を立てて Checker のフルフロー
    (CheckInBackground → BannerMessage → CheckSync → キャッシュ確認)

### End-to-End Testing

- `internal/cli/update_e2e_test.go`:
  - cmd.SetArgs(["update"]) + bytes.Buffer 出力で本物の Checker (httptest 経由) を
    使って案内出力を検証

### Build / Release Testing

- Makefile の構文確認: `make -n release` (dry-run)
- GitHub Actions ワークフローはリポジトリにマージ後の実行で検証 (本 spec の
  範囲外、CI 上で実証する)

### カバレッジ目標

- `internal/update`: 90%+
- `internal/cli` 追加分: 85%+
- 全体: 既存維持 (cli 91% / domain 99% / 等)
