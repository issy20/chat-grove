# chat-grove

AI と対話しながら「ひとつのテーマ」を体系的に深掘りする CLI ツール。
lazygit 風のフルスクリーン TUI で、会話の遷移をリアルタイムに知識ツリーとして
記録し、学習ノートとして Markdown でエクスポートできます。

> _Screenshot / asciinema placeholder — まだ収録していません_

## 主な機能

- AI プロバイダー BYOK 方式 (Anthropic Claude / OpenAI / Google Gemini /
  Ollama 等の OpenAI 互換エンドポイント)
- API キーは OS キーチェーンに保存 (フォールバックで `~/.config/chat-grove/config.json`)
- ツリー操作 (`/dive` / `/branch` / `/up` / `/goto` / `/delete` 等) で
  知識を構造的に育てる
- ノード離脱時にバックグラウンドで自動要約 (`summary.auto` で OFF 可)
- 1 ターン目に AI がセッションタイトルを自動命名
- Markdown エクスポート (`chatgrove export <id>`)

## インストール

### Homebrew

```bash
brew install issy20/tap/chat-grove
```

### npm

```bash
npm install -g chat-grove
```

### GitHub Releases (バイナリ直配布)

[Releases ページ](https://github.com/issy20/chat-grove/releases) からプラットフォームに
合ったバイナリをダウンロードして PATH の通った場所に配置してください。

対応プラットフォーム: macOS (arm64 / amd64), Linux (amd64), Windows (amd64)

## 旧 `veer` からのアップグレード

旧プロダクト名 `veer` を使っていた場合、初回起動時に以下を **自動で一度だけ** 移行します
（手動操作は不要です）。

- **データディレクトリ**: `~/.config/veer/` → `~/.config/chat-grove/`
  （`config.json`・保存済みセッション・アップデートチェックのキャッシュを含む）
- **OS キーチェーン**: サービス名 `veer` → `chat-grove`（保存済み API キー）

移行が実行されると、その旨を stderr に通知します。移行は新しい `~/.config/chat-grove/` が
まだ存在しない初回起動時のみ走り、以降は何もしません。失敗してもアプリの起動は継続します。

> **注意**: `CHATGROVE_HOME` で保存先を任意のパスに指定している場合、旧 `veer` の保存先を
> 機械的に特定できないためディレクトリ移行はスキップされます（必要に応じて手動で移動してください）。
> また旧環境変数 `VEER_HOME` / `VEER_NO_UPDATE_CHECK` は `CHATGROVE_HOME` /
> `CHATGROVE_NO_UPDATE_CHECK` に置き換わっています。

## セットアップ

```bash
# プロバイダーを選択
chatgrove config set provider claude

# API キーを設定 (OS キーチェーンに保存)
chatgrove config set apikey.claude sk-ant-xxxxxxxxxxxx

# API キーが有効か検証
chatgrove config verify apikey.claude
```

設定内容の確認:

```bash
chatgrove config get
```

## クイックスタート

```bash
# 新規セッションを TUI で開始
chatgrove new

# 既存セッションの一覧
chatgrove sessions

# 既存セッションを再開 (引数なしで最新)
chatgrove open
chatgrove open 2026-05-13_abc12345

# Markdown エクスポート
chatgrove export 2026-05-13_abc12345 > notes.md
```

## バージョン情報

```bash
chatgrove version            # 例: 1.2.3
chatgrove version --verbose  # version / commit / built / Go / OS/Arch
chatgrove update             # 新バージョンの確認と更新案内
```

## アップデート通知

起動時に GitHub Releases をバックグラウンドで非同期確認し (24h キャッシュ)、
新版があれば次回起動時に 1 行バナーを stderr に表示します。

無効化: `export CHATGROVE_NO_UPDATE_CHECK=1`

## 開発者向け

```bash
make build         # bin/chatgrove を生成
make test          # go test -race -cover ./...
make release VERSION=1.2.3  # dist/ に 4 OS/ARCH のバイナリを生成
make checksums     # dist/SHA256SUMS を生成
```

詳細な仕様は [`SPECIFICATION.md`](./SPECIFICATION.md) を参照。

## ライセンス

MIT
