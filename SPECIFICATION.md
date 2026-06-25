# chat-grove CLI — 仕様書

## 概要
AIとの会話を通じて、一つのテーマを体系的に調査・学習するためのCLIツール。
会話の遷移をリアルタイムにツリー構造で記録し、学習ノートとしてエクスポートできる。
lazygit風のフルスクリーンTUIを持つ。
ログインなし・APIキーはユーザーが自前で用意するBYOK（Bring Your Own Key）方式。

---

## 実装言語・スタック

**Go**で実装する。

### TUIライブラリ（Charm製エコシステム）

| ライブラリ | 役割 |
|---|---|
| **Bubble Tea** | TUIフレームワーク本体（Elm Architecture） |
| **Lip Gloss** | スタイリング（色・ボーダー・レイアウト） |
| **Bubbles** | テキスト入力・リスト・スピナーなどのコンポーネント集 |

---

## 対応AIプロバイダー

### ネイティブ対応（専用実装）
- Anthropic (Claude)
- OpenAI (ChatGPT)
- Google (Gemini)

### OpenAI互換エンドポイント（汎用実装）
- Ollama（ローカルLLM）
- Groq
- その他OpenAI互換エンドポイント全般
- カスタムエンドポイント（ユーザーが任意に指定）

※後から拡張しやすいインターフェース設計にすること

### 内部実装

```go
type Provider interface {
    Chat(messages []Message, system string) (string, error)
    Name() string
}

// OpenAI互換は1つの実装で全て対応
type OpenAICompatProvider struct {
    endpoint string
    apiKey   string
    model    string
}

// ネイティブ実装が必要なもの
type AnthropicProvider struct { ... }
type GeminiProvider struct { ... }
```

---

## APIキー管理

### 基本方針
- ユーザーが `chatgrove config set` コマンドで設定
- **OSキーチェーンを優先**して保存
- キーチェーンが利用できない環境では `~/.config/chat-grove/config.json` にフォールバック
- サーバーには一切送信しない（BYOK）
- リクエスト時にGoのHTTPクライアントから各プロバイダーへ直接送信
- CORS制限なし（CLIはブラウザを介さないため）

### OSキーチェーンの仕組み

| OS | 実装 | 保護の仕組み | パスワード要否 |
|---|---|---|---|
| macOS | Keychain | AES-256暗号化・Secure Enclaveで鍵を管理 | 初回のみダイアログ、以降は自動 |
| Linux | SecretService API（GNOME Keyring / KWallet） | GUIセッションが必要 | 環境依存・ヘッドレスはフォールバック |
| Windows | Windows Credential Manager | DPAPIで暗号化 | 不要（ログイン済みで自動） |

### フォールバック設計

```
chatgrove config set apikey.claude sk-ant-xxx

  1. OSキーチェーンへの保存を試みる
  2. 失敗した場合（ヘッドレス環境・SSHなど）
     → ~/.config/chat-grove/config.json にフォールバック（パーミッション: 600）
     → ユーザーに警告を表示
```

```bash
✓ APIキーをキーチェーンに保存しました

# ヘッドレス環境の場合
⚠ キーチェーンが利用できません
  ~/.config/chat-grove/config.json に保存します（パーミッション: 600）
```

### APIキーの操作コマンド

```bash
# 設定・変更（上書き保存）
chatgrove config set apikey.claude sk-ant-xxx-new

# 削除
chatgrove config unset apikey.claude

# 確認（マスク表示）
chatgrove config get
  provider: claude
  apikey.claude:  sk-ant-...xxxx
  apikey.openai:  未設定
  apikey.gemini:  AIza...xxxx

# 検証（実際にAPIを叩いて有効か確認）
chatgrove config verify apikey.claude
  ✓ Claude APIキーは有効です
  ✗ OpenAI APIキーが無効です（401 Unauthorized）
```

### キーが無効な場合の挙動

```bash
✗ APIキーが無効です
  chatgrove config set apikey.claude <新しいキー> で更新してください
```

### Goの実装

`zalando/go-keyring` ライブラリで3OS対応。

```go
import "github.com/zalando/go-keyring"

keyring.Set("chat-grove", "claude", "sk-ant-xxx")   // 保存・上書き
keyring.Get("chat-grove", "claude")                  // 取得
keyring.Delete("chat-grove", "claude")               // 削除
```

### config.jsonの構造

```json
{
  "provider": "claude",
  "providers": {
    "groq": {
      "type": "openai-compat",
      "endpoint": "https://api.groq.com/openai/v1",
      "model": "llama-3.3-70b-versatile"
    },
    "ollama": {
      "type": "openai-compat",
      "endpoint": "http://localhost:11434/v1",
      "model": "llama3.2",
      "apiKey": "ollama"
    },
    "custom": {
      "type": "openai-compat",
      "endpoint": "https://your-endpoint.com/v1",
      "model": "your-model"
    }
  },
  "session": {
    "maxSessions": 100,
    "autoDeleteAfterDays": 30
  },
  "update": {
    "notify": true,
    "interval": "24h"
  },
  "summary": {
    "auto": true
  }
}
```

※ APIキーは通常config.jsonには含めず、キーチェーンから取得する。
フォールバック時のみ config.json 内の `apiKeys` フィールドに保存される。

### キーチェーンが守れないケース

| ケース | 理由 |
|---|---|
| ログイン済みの状態でPCを離れる | 同一ユーザー権限のプロセスは読める |
| マルウェアが同一ユーザー権限で動いている | OSの許可範囲内のため防げない |
| ヘッドレス環境（Docker・CI） | キーチェーンデーモン自体が起動していない |
| rootによるアクセス | OS管理者は原理的に回避できる |

---

## コンセプト：知識ツリーの構築

一つのテーマを起点に、ユーザーが明示的に「掘り下げ」「横展開」を指示しながら知識ツリーをリアルタイムに育てていく。AIとの会話を体系的な調査・学習に活用することが目的。

```
● 機械学習                     ← ルートノード（セッション名と同じ）
  ├─ ● 教師あり学習
  │    ├─ ● 線形回帰
  │    └─ ● 決定木
  ├─ ● 教師なし学習
  │    └─ ● クラスタリング
  └─ ● 強化学習
```

---

## セッションの開始

```bash
$ chatgrove new
→ TUI起動、チャット欄にフォーカス
  タイトルは「無題」で仮作成

you> 機械学習について体系的に学びたい

→ AIが返答しながら同時にセッション名・ルートノード名を生成
→ タイトルバーが「無題」→「機械学習」に自動更新
→ そのまま会話継続（追加操作なし）
```

### 1ターン目のAPIレスポンス形式

```json
{
  "reply": "機械学習とは...",
  "sessionTitle": "機械学習"
}
```

2ターン目以降は通常の `{ "reply": "..." }` のみ。

---

## ノードの情報構造

```json
{
  "id": 1,
  "title": "教師あり学習",
  "createdAt": "2026-04-14T10:00:00Z",
  "summary": "データにラベルを付与し、入出力の対応関係をモデルに学習させる手法。分類・回帰が代表的なタスク。",
  "memo": "線形回帰と決定木を優先的に深掘りする",
  "messages": [
    { "role": "user", "content": "教師あり学習とは？" },
    { "role": "assistant", "content": "データにラベルをつけて..." }
  ],
  "parentId": 0,
  "children": [2, 3]
}
```

| フィールド | 内容 | 生成者 |
|---|---|---|
| `title` | ノードのタイトル | ユーザーが命名 |
| `summary` | 要約（100〜200字） | AIが自動生成 |
| `memo` | 自由記述メモ | ユーザー |
| `messages` | 会話ログ全件 | 自動保存 |

---

## 要約（summary）の生成タイミング

### デフォルト動作（自動生成ON）
ノードを離れるとき（`/dive` `/branch` `/up` `/goto`）にバックグラウンドで生成。

```
/dive 線形回帰
  → 現在ノードの要約をバックグラウンドで生成・保存
  → 「線形回帰」ノードに移動
```

### 手動生成
```bash
you> /summarize   # 現在のノードの要約を即時生成・更新
```

### 設定でOFFにする
```bash
chatgrove config set summary.auto false
# → /summarize のみで生成（コスト重視の場合）
```

---

## AIへ送る情報の設計（コスト最適化）

会話ログはすべてローカルに保存するが、APIに送る情報は必要最小限に絞る。

```
system prompt（毎回送る）:
  - ツリー構造（全ノードのタイトルのみ）
  - 各ノードの要約（summaryが存在する場合）
  - 現在のノードのコンテキスト（タイトル・メモ）

messages（毎回送る）:
  - 現在のノードの会話ログ全件
  - 今回のユーザーメッセージ

※ 他ノードの会話ログは送らない
```

---

## ノード操作

### テキストコマンド

| コマンド | 動作 |
|---|---|
| `/dive <タイトル>` | 現在のノードを親として子ノードを作成・移動 |
| `/branch <タイトル>` | 同じ階層に兄弟ノードを作成・移動 |
| `/up` | 親ノードに戻る |
| `/root` | ルートノードに戻る |
| `/goto <タイトル or ID>` | 指定ノードにジャンプ |
| `/summarize` | 現在のノードの要約を手動生成 |
| `/memo` | メモ編集モードを開く |
| `/rename <新タイトル>` | 現在のノードのタイトルを変更 |
| `/delete` | 現在のノードを削除（子ノードは親に繰り上げ） |
| `/delete --recursive` | 現在のノードと子ノードを再帰的に全削除 |

### `/goto` の挙動

```bash
you> /goto 存在しないノード
  ✗ 「存在しないノード」は見つかりませんでした
    候補: 線形回帰・決定木・クラスタリング
```

- 存在しないノード名を指定した場合は候補をサジェストして終了
- 新規作成はしない（`/dive` と役割を分ける）

### TUIキーバインド（ツリーペインにフォーカス時）

| キー | 動作 |
|---|---|
| `j / k` | ノード上下移動 |
| `Enter` | 選択ノードにジャンプ |
| `d` | 選択ノードの子として `/dive` |
| `b` | 選択ノードの兄弟として `/branch` |
| `u` | 親ノードに戻る |
| `e` | ノードタイトル編集 |
| `m` | メモ編集 |
| `r` | 親ノード変更 |
| `x` | ノード削除（子を親に繰り上げ・確認あり） |
| `X` | ノード削除（子も再帰的に全削除・確認あり） |

---

## ノード削除の挙動

### デフォルト（`/delete` または `x`）
子ノードを親ノードに繰り上げてから削除。

```
削除前:                    削除後:
● 機械学習                 ● 機械学習
  └─ ● 教師あり学習  ×      ├─ ● 線形回帰   ← 繰り上がる
       ├─ ● 線形回帰         └─ ● 決定木     ← 繰り上がる
       └─ ● 決定木
```

```bash
「教師あり学習」を削除しますか？
子ノード 2件（線形回帰・決定木）は親ノードに繰り上がります。[y/N]
```

### 再帰的全削除（`/delete --recursive` または `X`）

```bash
「教師あり学習」を削除しますか？
子ノード 2件（線形回帰・決定木）も削除されます。
この操作は取り消せません。[y/N]
```

### ルートノードの削除禁止

```bash
✗ ルートノードは削除できません
  セッションごと削除する場合は chatgrove sessions rm <id>
```

---

## TUIレイアウト

```
┌─────────────────────────────────────────────────────┐
│  chat-grove — 機械学習 · claude-sonnet                    │
├─────────────────────┬───────────────────────────────┤
│  knowledge tree ◉  │  chat                         │
│                     │                               │
│  ● 機械学習         │  you  教師あり学習とは？      │
│    ├─●教師あり学習  │                               │
│    │   ├─●線形回帰  │  ai   データにラベルを付与し  │
│    │   └─●決定木    │       入出力の対応関係を...   │
│    ├─●教師なし学習  │                               │
│    └─●強化学習      │  you  具体的な用途は？        │
│                     │                               │
│                     │  ai   スパムメール検出や...   │
│                     ├───────────────────────────────┤
│  memo:              │  input                        │
│  線形回帰を優先的に │                               │
│  深掘りする         │  > _                          │
│                     │                               │
│                     │  node: 教師あり学習  turn: 4  │
├─────────────────────┴───────────────────────────────┤
│  tab: フォーカス切替 · /dive /branch /up · ?: ヘルプ│
└─────────────────────────────────────────────────────┘
```

### ペイン構成

| ペイン | 位置 | 内容 |
|---|---|---|
| **knowledge tree** | 左上 | ノードツリー表示 |
| **memo** | 左下 | 現在のノードのメモ |
| **chat** | 右上 | 会話ログ |
| **input** | 右下 | メッセージ入力欄・ステータス |
| **status bar** | 最下部 | キーバインドガイド |

---

## コマンド設計

```bash
# セッション（TUI起動）
chatgrove new                         # 新規セッション開始
chatgrove open                        # 最後のセッションを再開
chatgrove open <id>                   # IDを指定して再開

# セッション管理
chatgrove sessions                    # セッション一覧
chatgrove sessions rm <id>            # 指定セッションを削除
chatgrove sessions rm --all           # 全セッションを削除

# エクスポート
chatgrove export <id>                 # Markdownでエクスポート（要約＋メモ＋会話ログ全件）
chatgrove export <id> --no-log        # 要約＋メモのみ

# 設定
chatgrove config set provider claude
chatgrove config set apikey.claude sk-ant-xxx
chatgrove config set apikey.groq gsk_xxxxxxxxxx
chatgrove config set model.groq llama-3.3-70b-versatile
chatgrove config set provider custom
chatgrove config set custom.endpoint http://localhost:11434/v1
chatgrove config set custom.model llama3.2
chatgrove config unset apikey.claude
chatgrove config get
chatgrove config verify apikey.claude
chatgrove config set summary.auto false

# バージョン
chatgrove version
chatgrove update
```

---

## エクスポート（Markdown）

```markdown
# 機械学習

## 教師あり学習
> データにラベルを付与し、入出力の対応関係をモデルに学習させる手法。

**メモ**: 線形回帰と決定木を優先的に深掘りする

### 会話ログ
**you**: 教師あり学習とは？
**ai**: データにラベルをつけて...

---

### 線形回帰
> 連続値を予測する最もシンプルな手法。

**you**: 線形回帰とは？
**ai**: 説明変数と目的変数の線形な関係を...
```

- `chatgrove export <id>` → 要約＋メモ＋会話ログ全件
- `chatgrove export <id> --no-log` → 要約＋メモのみ
- JSON出力は不要。生のセッションファイルを直接参照することで代替。

---

## チャットログの保存

### 保存場所

```
~/.config/chat-grove/
  config.json
  sessions/
    2026-04-14_abc123/
      session.json       ← セッションのメタデータ
      nodes/
        node_0.json      ← ルートノード
        node_1.json
        node_2.json
  update-check.json
```

- Windows の場合は `%APPDATA%\chat-grove\` に対応
- ターンごとにファイルへ追記（プロセスが突然終了しても消えない）

### ストレージ管理

| 設定 | デフォルト値 |
|---|---|
| 最大セッション数 | 100 |
| 自動削除 | 30日後 |

---

## アップデート通知

- 起動時にバックグラウンドでGitHub APIを非同期確認
- 結果を `~/.config/chat-grove/update-check.json` にキャッシュ
- 新バージョンがあれば次回起動時に表示

| 設定 | 値 |
|---|---|
| チェック間隔 | 24時間に1回 |
| タイムアウト | 1秒（超えたらスキップ） |
| オフライン時 | エラーを出さず無視 |
| 無効化 | `CHATGROVE_NO_UPDATE_CHECK=1` |

### 配布方法別の案内メッセージ

| 配布方法 | 案内メッセージ |
|---|---|
| バイナリ直配布 | GitHub ReleasesのURL |
| Homebrew | `brew upgrade chat-grove` |
| npm | `npm install -g chat-grove` |

---

## 配布方法

- バイナリ直配布（GitHub Releases）
- Homebrew（`brew install chat-grove`）
- npm（バイナリをpostinstallでダウンロードする方式）
- GitHub ActionsでCIビルド・クロスコンパイル

```bash
GOOS=darwin  GOARCH=arm64 go build -o chatgrove-darwin-arm64
GOOS=darwin  GOARCH=amd64 go build -o chatgrove-darwin-x64
GOOS=linux   GOARCH=amd64 go build -o chatgrove-linux-x64
GOOS=windows GOARCH=amd64 go build -o chatgrove-win-x64.exe
```

---

## 今後の拡張候補（未確定）

- Webアプリとのセッション同期
- ノードのタグ付け・検索
- セッション間でのノード共有・再利用
