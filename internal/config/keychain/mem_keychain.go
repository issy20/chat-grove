package keychain

import "sync"

// memKeychain は in-memory な [Keychain] 実装。テスト時に注入することで
// 実 OS キーチェーンを使わずに検証できる。スレッドセーフ。
type memKeychain struct {
	mu    sync.RWMutex
	store map[string]string
}

// NewMem は空の in-memory Keychain を生成する。
func NewMem() Keychain {
	return &memKeychain{store: make(map[string]string)}
}

func (m *memKeychain) Get(provider string) (string, error) {
	m.mu.RLock()
	defer m.mu.RUnlock()
	v, ok := m.store[provider]
	if !ok {
		return "", ErrNotInKeychain
	}
	return v, nil
}

func (m *memKeychain) Set(provider, key string) error {
	m.mu.Lock()
	defer m.mu.Unlock()
	m.store[provider] = key
	return nil
}

func (m *memKeychain) Delete(provider string) error {
	m.mu.Lock()
	defer m.mu.Unlock()
	delete(m.store, provider)
	return nil
}
