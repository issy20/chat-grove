# Requirements Document — distribution

## Introduction

Veer を **配布・運用可能なバイナリ製品** として完成させるための最後の spec。
コア機能 (domain / persistence / config / provider / cli / tui) はすでに揃っている
ので、本 spec はそれらを「ユーザの手元に届け、最新版を使い続けてもらう」ための
仕組みに集中する。

`SPECIFICATION.md` の以下のセクションを実現する:

- 「アップデート通知」(起動時 GitHub API 非同期確認 + 24h キャッシュ +
  オフライン無視 + `VEER_NO_UPDATE_CHECK=1` 無効化)
- 「コマンド設計」の `veer update` (新バージョンの案内)
- 「配布方法」(GitHub Releases バイナリ + Homebrew + npm + クロスコンパイル)
- `veer version --verbose` のビルド情報 (現状は GOOS / GOARCH のみ。本 spec で
  version / commit / buildDate / built-by を ldflags で注入)

**スコープ外** (本 spec では扱わない):

- 実際の GitHub Release 発行 (本 spec はビルドパイプライン / Formula 雛形までを
  整え、リリース運用はユーザに委ねる)
- Homebrew tap リポジトリ自体の管理 (Formula ファイルの雛形のみ生成)
- 自己更新 (バイナリが自分自身を上書きインストール) — 案内表示にとどめる
- 署名 / Notarization (将来課題)
- パッケージ管理: APT / DNF / Chocolatey / Scoop など (将来課題)

設計上の重要ポイント:

- **アップデートチェックは非同期で安全**: 1 秒タイムアウト、エラーは無視、
  キャッシュは 24h、`VEER_NO_UPDATE_CHECK=1` で完全無効化
- **veer update は案内のみ**: 自己更新はせず、配布方法に応じたコマンドを表示
- **ldflags でビルドメタを注入**: version / commit / buildDate を main 経由で
  cli.WithVersion / WithBuildInfo に渡す
- **ビルドは Makefile + GitHub Actions**: ローカルでも CI でも同じ手順で
  クロスコンパイル可能
- **テストはネットワーク不要**: GitHub API は `httptest` でモックし、
  キャッシュは memfs に書き出す

## Alignment with Product Vision

`SPECIFICATION.md` の利用シナリオを完結させる:

```
$ brew install veer            # 配布チャネル経由でインストール
$ veer version --verbose
  veer 1.0.0
  commit: abc1234
  built: 2026-05-15 (Go go1.25.0, darwin/arm64)

$ veer new                     # 通常通り TUI 起動
⚠ Veer 1.1.0 が利用可能です   # 起動時バナー (新版検出時)

$ veer update
新しいバージョン: 1.1.0
更新方法:
  brew upgrade veer
  または https://github.com/issy20/veer/releases/tag/v1.1.0 をダウンロード
```

## Requirements

### Requirement 1: アップデートチェック (バックグラウンド)

**User Story:** Veer ユーザとして、起動時にバックグラウンドで GitHub
Releases を確認し、新バージョンが出ていたら次回起動時に通知してほしい。
ネットワーク不通や API 障害でツール本体が遅延・停止することは絶対に避けたい。

#### Acceptance Criteria

1. WHEN ユーザが `veer` を起動する AND 前回チェックから 24 時間以上経過 THEN
   system SHALL バックグラウンド goroutine で GitHub Releases の latest を
   取得し、結果を `~/.config/veer/update-check.json` にキャッシュする
2. WHEN GitHub API リクエストが 1 秒以内に応答しない THEN system SHALL
   タイムアウトとして扱い、エラーを表示せずキャッシュ更新もスキップする
3. WHEN HTTP エラー / JSON パース失敗 / ネットワーク不通 THEN system SHALL
   エラーをログ出力せず、内部的に呑み込む (ユーザ操作をブロックしない)
4. WHEN 環境変数 `VEER_NO_UPDATE_CHECK=1` が設定されている THEN system SHALL
   アップデートチェック自体を一切実行しない (HTTP も発行しない)
5. WHEN キャッシュファイルが破損 THEN system SHALL キャッシュを無視して新規
   チェックを試みる (ユーザに通知しない)
6. WHEN 前回チェックから 24 時間未満 THEN system SHALL HTTP リクエストを
   発行せず、キャッシュ済みの値だけを使う
7. WHEN ビルドバージョンが `dev` (ldflags 未注入) THEN system SHALL チェックを
   スキップする (開発ビルドはアップデート不要)

### Requirement 2: 起動時通知バナー

**User Story:** 新版を見逃したくないので、`veer` の各サブコマンド起動時に
1 行だけ控えめな通知を出してほしい。スクリプト用途で煩わしいなら抑制できると
良い。

#### Acceptance Criteria

1. WHEN `update-check.json` に `latest > current` の情報がキャッシュされている
   AND コマンドが `veer new` / `veer open` / `veer config get` / `veer sessions`
   等の通常実行 THEN system SHALL stderr に 1 行
   `⚠ Veer <latest> が利用可能です (veer update で詳細)` を表示する
2. WHEN コマンドが `veer version` / `veer --version` / `veer --help` / `veer update`
   そのもの THEN system SHALL バナーを表示しない (二重表示防止)
3. WHEN stderr が TTY でない (パイプ / リダイレクト) AND `--quiet` 系の意図が
   汲める THEN system SHALL バナーを抑制する (本 spec の判定基準は「stderr が
   非 TTY」)
4. WHEN `VEER_NO_UPDATE_CHECK=1` THEN system SHALL バナーも表示しない

### Requirement 3: `veer update` コマンド

**User Story:** ユーザが `veer update` を実行したら、現在のバージョンと最新
バージョン、そして配布方法に応じた更新コマンドが見たい。

#### Acceptance Criteria

1. WHEN `veer update` を実行する AND 既にキャッシュがあり latest > current THEN
   system SHALL 以下のフォーマットで出力する:
   ```
   現在: <current>
   最新: <latest>
   更新:
     brew upgrade veer                              # Homebrew
     npm install -g veer                            # npm
     https://github.com/<owner>/<repo>/releases/tag/v<latest>   # バイナリ直配布
   ```
2. WHEN キャッシュがない THEN system SHALL 同期で GitHub API を 1 回取得する
   (タイムアウト 5 秒、エラー時は「アップデート情報を取得できませんでした」)
3. WHEN current == latest THEN system SHALL `✓ Veer は最新です (<current>)` を
   出力して終了コード 0
4. WHEN current が dev (開発ビルド) THEN system SHALL
   `開発ビルドを使用中です。リリース版を試すには ... ` を案内
5. WHEN GitHub API がエラー THEN system SHALL stderr に簡潔な日本語メッセージ
   を出し、終了コード 1 (キャッシュにも書かない)

### Requirement 4: バージョンメタの ldflags 注入

**User Story:** `veer version --verbose` で commit hash と build date が
分かると、bug 報告のときに「どのバージョンを使っているか」が一意に特定できて
助かる。

#### Acceptance Criteria

1. WHEN ビルド時に ldflags で以下が注入されている THEN system SHALL `veer
   version --verbose` でそれらを表示する:
   - `main.version`     → セマンティックバージョン (例 `1.2.3`)
   - `main.commit`      → 短い git hash (例 `abc1234`)
   - `main.buildDate`   → ISO8601 UTC 日付 (例 `2026-05-15`)
2. WHEN ldflags 未注入 (= 開発ビルド) THEN system SHALL `version=dev` /
   `commit=unknown` / `buildDate=unknown` で出力する
3. WHEN `veer version` (verbose なし) THEN system SHALL バージョン文字列のみ
   1 行で出力する (現状仕様維持)
4. WHEN main から cli に注入する API THEN system SHALL `cli.WithBuildInfo`
   (新規) または既存の `cli.WithVersion` を拡張して受け取る

### Requirement 5: ビルドパイプライン (Makefile + クロスコンパイル)

**User Story:** リリース担当者として、ローカルでもワンコマンドで全 OS/ARCH の
バイナリを再現可能にビルドしたい。Makefile が標準。

#### Acceptance Criteria

1. WHEN リリース担当者が `make build` を実行する THEN system SHALL カレント
   OS/ARCH 向けに `bin/veer` を生成する (ldflags でバージョン情報を注入)
2. WHEN `make release VERSION=1.2.3` を実行する THEN system SHALL 以下 4 種の
   バイナリを `dist/` に生成する:
   - `veer-1.2.3-darwin-arm64`
   - `veer-1.2.3-darwin-amd64`
   - `veer-1.2.3-linux-amd64`
   - `veer-1.2.3-windows-amd64.exe`
3. WHEN `make release` を実行する AND バージョン文字列が空 THEN system SHALL
   git tag から推定し、tag が無ければエラー終了
4. WHEN `make test` を実行する THEN system SHALL `go test -race -cover ./...` を
   呼ぶ
5. WHEN `make clean` を実行する THEN system SHALL `bin/` `dist/` を削除する
6. WHEN `make checksums` を実行する THEN system SHALL `dist/SHA256SUMS` に
   各バイナリの sha256 を出力する

### Requirement 6: GitHub Actions ワークフロー (リリース用)

**User Story:** メインブランチに `v*` タグを push したら、GitHub Releases に
バイナリが自動でアップロードされてほしい。

#### Acceptance Criteria

1. WHEN メインブランチに `v*` 形式のタグが push される THEN system SHALL
   `.github/workflows/release.yml` がトリガーされ、`make release` →
   `make checksums` → GitHub Release 作成 → バイナリ + SHA256SUMS をアップロード
   する
2. WHEN テストが失敗 THEN system SHALL リリースを中止する (`make test` を先に実行)
3. WHEN release.yml の Go バージョン THEN system SHALL `go.mod` の最低バージョンに
   合わせる (`1.25` 以上)
4. WHEN ワークフロー成功 THEN system SHALL Release body に変更ログ (タグ間の
   git log のシンプルな箇条書き) を含める

### Requirement 7: Homebrew Formula 雛形

**User Story:** Mac ユーザは `brew install` で導入したい。tap リポジトリの
管理は別途だが、Formula ファイルだけは本リポジトリで管理したい。

#### Acceptance Criteria

1. WHEN リリース時 THEN system SHALL `packaging/homebrew/veer.rb` (テンプレ) を
   更新して `version` / sha256 を反映する
2. WHEN Formula は `make release` で生成された darwin-arm64 / darwin-amd64 を
   参照する THEN system SHALL `bottle :unneeded` のような bytecode 配布ではなく、
   ダウンロード URL をハードコードする (シンプル実装)
3. WHEN Formula はテストブロックを含む THEN system SHALL `assert_match "veer
   #{version}", shell_output("#{bin}/veer version")` を含む

### Requirement 8: npm パッケージ雛形

**User Story:** Node エコシステムのユーザは `npm i -g veer` でインストール
したい。postinstall でプラットフォームに合わせたバイナリをダウンロードする
方式が業界標準。

#### Acceptance Criteria

1. WHEN リリース時 THEN system SHALL `packaging/npm/package.json` をテンプレと
   して用意し、`version` を make スクリプトが更新する
2. WHEN `npm install` 時 THEN system SHALL `packaging/npm/install.js` が
   `process.platform` / `process.arch` に応じた GitHub Releases バイナリを
   ダウンロードして `node_modules/.bin/veer` にリンクする
3. WHEN ダウンロード失敗 THEN system SHALL postinstall は exit code 0 で終了
   (npm install 自体は成功させる) + 警告メッセージ
4. WHEN サポート対象は darwin-arm64 / darwin-amd64 / linux-amd64 / windows-amd64

### Requirement 9: README とインストール手順

**User Story:** ユーザが GitHub リポジトリにアクセスしたとき、何が・どう
インストールできるかが README で 30 秒で分かるとうれしい。

#### Acceptance Criteria

1. WHEN README.md が存在する THEN system SHALL 以下のセクションを含む:
   - 1 段落の概要
   - スクリーンショット / asciinema 用プレースホルダ
   - インストール方法 (Homebrew / npm / バイナリダウンロード)
   - 初期セットアップ (`veer config set provider claude` 等)
   - クイックスタート (`veer new`)
   - ライセンス
2. WHEN リポジトリのトップに `README.md` が無い THEN system SHALL 本 spec で
   新規作成する

## Non-Functional Requirements

### Code Architecture and Modularity

- **Single Responsibility**: アップデートチェック (`internal/update`) は GitHub
  API + キャッシュ + 通知判定のみを担当。CLI 統合 (banner / update_cmd) は
  `internal/cli` 側に置く
- **Modular Design**: HTTP / FS / Clock はすべて Functional Options で注入
- **Dependency Management**: `internal/update` は標準ライブラリと
  `persistence/fs` (memfs 注入用) のみに依存。cli は update を import するが
  update から cli への逆依存ゼロ

### Performance

- 起動時アップデートチェック: バックグラウンド goroutine で 1 秒以内に完了。
  メインの CLI 起動には絶対に影響しない (即時 nil cmd で続行)
- `veer update` 同期チェック: 5 秒以内に応答

### Security

- GitHub API トークンは使わない (匿名アクセスのみ)。レートリミット (60 req/h)
  はキャッシュで回避
- ダウンロード URL の検証は本 spec ではしない (将来課題)
- 起動時バナーで API キーやセッション ID を絶対に出さない

### Reliability

- ネットワーク失敗 / API 障害 / オフラインで veer 本体が動かなくなることがない
- キャッシュ破損で動作不能にならない (破損時は無視)
- ビルド情報は ldflags 注入が無くても fall-back する

### Testability

- カバレッジ目標: `internal/update` 90%+, cli 統合追加分 85%+
- httptest + memfs で実 OS / 実 HTTP リソース不要
- ビルドスクリプトの dry-run テスト (`make -n release`) で構文確認

### Compatibility

- Go 1.25 以上
- ターゲット OS/ARCH: darwin-arm64, darwin-amd64, linux-amd64, windows-amd64
- GitHub Actions: `ubuntu-latest` ランナーで全 OS バイナリをクロスビルド (CGO 不使用)
