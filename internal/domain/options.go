package domain

import "time"

// Clock は現在時刻を返す関数型。テスト時に固定値を返す関数を注入することで、
// CreatedAt 等の時刻依存ロジックを決定的に検証できる。
type Clock func() time.Time

// IDGenerator は新しい NodeID を生成する関数型。テスト時に連番ジェネレータを
// 注入することで、ID を予測可能にできる。
type IDGenerator func() NodeID

// Option は Session 生成時の挙動を変更する関数型（Functional Options パターン）。
// 内部用設定 sessionConfig を受け取って書き換える。
type Option func(*sessionConfig)

// sessionConfig は Session が内部で保持する設定。パッケージ外には公開しない。
type sessionConfig struct {
	clock Clock
	idGen IDGenerator
}

// defaultConfig は本番デフォルトの設定を返す。
//   - clock: time.Now().UTC()
//   - idGen: 1 から始まる単調増加カウンタ（呼び出しごとに +1）
//
// 各呼び出しは独立したカウンタを持つため、複数 Session を独立に動かせる。
func defaultConfig() sessionConfig {
	var counter NodeID
	return sessionConfig{
		clock: func() time.Time { return time.Now().UTC() },
		idGen: func() NodeID {
			counter++
			return counter
		},
	}
}

// WithClock は Session の Clock を差し替える Option を返す。
func WithClock(c Clock) Option {
	return func(cfg *sessionConfig) {
		cfg.clock = c
	}
}

// WithIDGenerator は Session の IDGenerator を差し替える Option を返す。
func WithIDGenerator(g IDGenerator) Option {
	return func(cfg *sessionConfig) {
		cfg.idGen = g
	}
}
