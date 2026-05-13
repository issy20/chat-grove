# Veer

AI と対話しながら「ひとつのテーマ」を体系的に深掘りする CLI ツール。
lazygit 風のフルスクリーン TUI で、会話の遷移をリアルタイムに知識ツリーとして
記録し、学習ノートとして Markdown でエクスポートできます。

> _Screenshot / asciinema placeholder — まだ収録していません_

## 主な機能

- AI プロバイダー BYOK 方式 (Anthropic Claude / OpenAI / Google Gemini /
  Ollama 等の OpenAI 互換エンドポイント)
- API キーは OS キーチェーンに保存 (フォールバックで `~/.config/veer/config.json`)
- ツリー操作 (`/dive` / `/branch` / `/up` / `/goto` / `/delete` 等) で
  知識を構造的に育てる
- ノード離脱時にバックグラウンドで自動要約 (`summary.auto` で OFF 可)
- 1 ターン目に AI がセッションタイトルを自動命名
- Markdown エクスポート (`veer export <id>`)

## インストール

### Homebrew

```bash
brew install issy20/tap/veer
```

### npm

```bash
npm install -g veer
```

### GitHub Releases (バイナリ直配布)

[Releases ページ](https://github.com/issy20/veer/releases) からプラットフォームに
合ったバイナリをダウンロードして PATH の通った場所に配置してください。

対応プラットフォーム: macOS (arm64 / amd64), Linux (amd64), Windows (amd64)

## セットアップ

```bash
# プロバイダーを選択
veer config set provider claude

# API キーを設定 (OS キーチェーンに保存)
veer config set apikey.claude sk-ant-xxxxxxxxxxxx

# API キーが有効か検証
veer config verify apikey.claude
```

設定内容の確認:

```bash
veer config get
```

## クイックスタート

```bash
# 新規セッションを TUI で開始
veer new

# 既存セッションの一覧
veer sessions

# 既存セッションを再開 (引数なしで最新)
veer open
veer open 2026-05-13_abc12345

# Markdown エクスポート
veer export 2026-05-13_abc12345 > notes.md
```

## バージョン情報

```bash
veer version            # 例: 1.2.3
veer version --verbose  # version / commit / built / Go / OS/Arch
veer update             # 新バージョンの確認と更新案内
```

## アップデート通知

起動時に GitHub Releases をバックグラウンドで非同期確認し (24h キャッシュ)、
新版があれば次回起動時に 1 行バナーを stderr に表示します。

無効化: `export VEER_NO_UPDATE_CHECK=1`

## 開発者向け

```bash
make build         # bin/veer を生成
make test          # go test -race -cover ./...
make release VERSION=1.2.3  # dist/ に 4 OS/ARCH のバイナリを生成
make checksums     # dist/SHA256SUMS を生成
```

詳細な仕様は [`SPECIFICATION.md`](./SPECIFICATION.md) を参照。

## ライセンス

MIT
