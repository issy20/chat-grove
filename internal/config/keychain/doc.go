// Package keychain は OS キーチェーン (macOS Keychain / Linux SecretService /
// Windows Credential Manager) を抽象化する [Keychain] インターフェースと、
// 本番用 ([NewOS]) およびテスト用 ([NewMem]) の実装を提供する。
//
// config パッケージから利用され、API キーの安全な保存と取得を担う。
package keychain
