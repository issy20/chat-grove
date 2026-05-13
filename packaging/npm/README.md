# veer (npm)

`veer` の npm パッケージ。`npm install -g veer` でグローバルインストールすると、
postinstall がプラットフォームに合った GitHub Releases バイナリをダウンロードして
`node_modules/.bin/veer` に配置する。

## サポート対象

| platform | arch | バイナリ |
|---|---|---|
| darwin   | arm64 | `veer-<version>-darwin-arm64` |
| darwin   | x64   | `veer-<version>-darwin-amd64` |
| linux    | x64   | `veer-<version>-linux-amd64` |
| win32    | x64   | `veer-<version>-windows-amd64.exe` |

未サポートのプラットフォームではダウンロードをスキップし、`npm install` 自体は
成功させる (バイナリ未配置警告のみ)。手動で
[GitHub Releases](https://github.com/issy20/veer/releases) からダウンロードしてください。

## リリースフロー

このディレクトリは雛形で、実リリース時は `make` スクリプトが `version` を
書き換えてから `npm publish` する。
