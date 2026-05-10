package config

import "context"

// Verify は provider に保存された API キーが有効かどうかを [Verifier] に問い合わせる。
//
// 流れ:
//  1. provider 引数を [validateProviderArg] で検証
//  2. m.verifier == nil なら [ErrVerifierNotConfigured]
//  3. [Manager.GetAPIKey] で保存済みキーを取得 (未設定なら [*KeyNotSetError])
//  4. m.verifier.Verify(ctx, provider, key) の戻り値をそのまま伝播
//
// ネットワーク I/O は Verifier 実装に任され、Manager 自身は I/O を行わない。
func (m *Manager) Verify(ctx context.Context, provider string) error {
	if err := validateProviderArg(provider); err != nil {
		return err
	}
	if m.verifier == nil {
		return ErrVerifierNotConfigured
	}
	key, err := m.GetAPIKey(provider)
	if err != nil {
		return err
	}
	return m.verifier.Verify(ctx, provider, key)
}
